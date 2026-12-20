package compiler

import (
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

// Named-stock probes emit an internal #[cfg(test)] crate, not a reusable
// library. Starting with the real selected test and every package initializer
// lets us omit inert declarations without pretending unselected production
// code is translated. This is restricted to a statically resolved graph.
func (c *Compiler) retainClosedStockTestGraph(p *Package) {
	decls := map[types.Object]ast.Decl{}
	names := map[ast.Decl][]string{}
	kept := map[ast.Decl]bool{}
	var queue []ast.Decl
	add := func(decl ast.Decl) {
		if decl != nil && !kept[decl] {
			kept[decl] = true
			queue = append(queue, decl)
		}
	}
	selectedRoots := 0
	for _, file := range p.Files {
		for _, row := range c.testFileRoots(p, file) {
			if row.Kind != "unit" {
				c.bad(row.decl.Pos(), closedPackageInitFeature, "closed stock test requires exactly one original named unit")
			}
			selectedRoots++
			add(row.decl)
		}
		for _, decl := range file.Decls {
			switch x := decl.(type) {
			case *ast.FuncDecl:
				fn := p.Info.Defs[x.Name].(*types.Func)
				if x.Recv == nil && fn.Name() == "init" {
					c.bad(x.Pos(), closedPackageInitFeature, "explicit init functions are not yet modeled")
				}
				decls[fn] = decl
				names[decl] = append(names[decl], fn.FullName())
			case *ast.GenDecl:
				if x.Tok == token.TYPE {
					for _, spec := range x.Specs {
						id := spec.(*ast.TypeSpec).Name
						decls[p.Info.Defs[id]] = decl
						names[decl] = append(names[decl], id.Name)
					}
				} else if x.Tok != token.IMPORT {
					// Preserve all var/const initialization, including effects
					// in declarations unused by the selected original root.
					add(decl)
				}
			}
		}
	}
	if selectedRoots != 1 {
		fail(closedPackageInitFeature, "closed stock test requires exactly one original named unit")
	}
	directFunctions := map[*ast.Ident]bool{}
	retainedIntErrorMethods := map[*ast.FuncDecl]bool{}
	for i := 0; i < len(queue); i++ {
		owner, _ := queue[i].(*ast.FuncDecl)
		ast.Inspect(queue[i], func(node ast.Node) bool {
			switch x := node.(type) {
			case *ast.ReturnStmt:
				if owner == nil {
					return true
				}
				fn, _ := p.Info.Defs[owner.Name].(*types.Func)
				if fn == nil {
					return true
				}
				results := fn.Type().(*types.Signature).Results()
				if len(x.Results) == results.Len() {
					for i, value := range x.Results {
						if !goError(results.At(i).Type()) {
							continue
						}
						if method := c.closedStockIntErrorMethod(p, p.Info.TypeOf(value), decls); method != nil {
							retainedIntErrorMethods[method] = true
							add(method)
						}
					}
				}
			case *ast.TypeAssertExpr, *ast.TypeSwitchStmt:
				c.bad(x.Pos(), closedPackageInitFeature, "dynamic type dispatch is outside the closed stock test graph")
			case *ast.CallExpr:
				if p.Info.Types[x.Fun].IsType() {
					return true
				}
				var target types.Object
				var identifier *ast.Ident
				switch callee := ast.Unparen(x.Fun).(type) {
				case *ast.Ident:
					identifier = callee
					target = p.Info.ObjectOf(callee)
				case *ast.SelectorExpr:
					identifier = callee.Sel
					target = p.Info.ObjectOf(callee.Sel)
					if sel := p.Info.Selections[callee]; sel != nil {
						if _, dynamic := sel.Recv().Underlying().(*types.Interface); dynamic {
							c.bad(callee.Pos(), closedPackageInitFeature, "interface method dispatch is outside the closed stock test graph")
						}
					}
				}
				switch fn := target.(type) {
				case *types.Builtin:
				case *types.Func:
					directFunctions[identifier] = true
					switch {
					case fn.Pkg() == p.Type:
						if decls[fn] == nil {
							c.bad(x.Pos(), closedPackageInitFeature, "missing compiled local function in the closed stock test graph")
						}
						sig := fn.Type().(*types.Signature)
						if closedStockAnyPacket(sig) != nil {
							if x.Ellipsis.IsValid() {
								c.bad(x.Pos(), closedPackageInitFeature, "opaque variadic packet forwarding is outside the closed stock test graph")
							}
							for j := sig.Params().Len() - 1; j < len(x.Args); j++ {
								c.closedStockDiagnosticValue(p, x.Args[j])
							}
						}
					case fn.Pkg() != nil && fn.Pkg().Path() == "slices" && fn.Name() == "Grow":
						// The typed import and pinned heap/source checks below
						// still restrict this to the ordinary []byte case.
					case isASCIITrimRightTarget(c.standardImportedFunc(p, x)):
						// Direct stock scalar bytes; the emitter checks the ASCII cutset.
					case c.closedStockReplaceAllCall(p, x):
						// Direct stock string ReplaceAll is Replace with limit -1.
					case retainedIntErrorMethods[owner] && fn.Pkg() != nil && fn.Pkg().Path() == "strconv" &&
						fn.Pkg().Scope().Lookup("FormatInt") == fn:
						// The exact retained Error body passed totalErrorText:
						// its only eligible calls are direct decimal FormatInt.
					case c.closedStockPlainTestError(p, owner, x):
						// The existing plain, non-fatal diagnostic lowers this
						// without interface dispatch or generic formatting.
					case fn.Pkg() != nil && fn.Pkg().Path() == "testing" &&
						(fn.Name() == "Helper" || fn.Name() == "Errorf" || fn.Name() == "Fatal" || fn.Name() == "Fatalf"):
						// Test diagnostics may otherwise dispatch a missing
						// local String/Error/Format method through an opaque
						// testing call. Only plain values or our checked
						// local scalar packet may reach that boundary.
						if x.Ellipsis.IsValid() {
							c.checkClosedStockPacketForward(p, owner, x)
						} else {
							for _, arg := range x.Args {
								c.closedStockDiagnosticValue(p, arg)
							}
						}
					default:
						c.bad(x.Pos(), closedPackageInitFeature, "opaque call is outside the modeled closed stock test operations")
					}
				default:
					c.bad(x.Pos(), closedPackageInitFeature, "indirect calls are outside the closed stock test graph")
				}
			case *ast.FuncLit:
				c.bad(x.Pos(), closedPackageInitFeature, "function literals are outside the closed stock test graph")
			case *ast.Ident:
				if _, function := p.Info.Uses[x].(*types.Func); function && !directFunctions[x] {
					c.bad(x.Pos(), closedPackageInitFeature, "function values and method escapes are outside the closed stock test graph")
				}
				add(decls[p.Info.ObjectOf(x)])
			}
			return true
		})
	}

	type omission struct {
		Go    string   `json:"go"`
		Line  int      `json:"line"`
		Kind  string   `json:"kind"`
		Names []string `json:"names"`
	}
	production := []omission{}
	testHelpers := []omission{}
	for _, file := range p.Files {
		retained := file.Decls[:0]
		for _, decl := range file.Decls {
			if len(names[decl]) != 0 && !kept[decl] {
				loc := c.fs.PositionFor(decl.Pos(), false)
				rel, err := filepath.Rel(c.root, loc.Filename)
				if err != nil || !in(c.root, loc.Filename) {
					c.bad(decl.Pos(), closedPackageInitFeature, "stock graph declaration is outside the original source")
				}
				kind := "type"
				if _, function := decl.(*ast.FuncDecl); function {
					kind = "func"
				}
				row := omission{filepath.ToSlash(rel), loc.Line, kind, names[decl]}
				if strings.HasSuffix(row.Go, "_test.go") {
					testHelpers = append(testHelpers, row)
				} else {
					production = append(production, row)
				}
				dropTestRootFacts(p.Info, decl)
			} else {
				retained = append(retained, decl)
			}
		}
		file.Decls = retained
	}
	order := func(rows []omission) {
		sort.Slice(rows, func(i, j int) bool {
			return rows[i].Go < rows[j].Go || rows[i].Go == rows[j].Go && rows[i].Line < rows[j].Line
		})
	}
	order(production)
	order(testHelpers)
	receipt, err := json.MarshalIndent(struct {
		Scope      string     `json:"scope"`
		Production []omission `json:"omitted_production_declarations"`
		Helpers    []omission `json:"omitted_test_helper_declarations"`
	}{"original named stock unit plus all package initializers; no full package or Rust library ABI claim", production, testHelpers}, "", "  ")
	if err != nil {
		fail(closedPackageInitFeature, err.Error())
	}
	c.files["go2rust-closed-stock-test-graph.json"] = append(receipt, '\n')
}

func closedStockAnyPacket(sig *types.Signature) *types.Var {
	if sig == nil || !sig.Variadic() {
		return nil
	}
	last := sig.Params().At(sig.Params().Len() - 1)
	if slice, _ := last.Type().(*types.Slice); slice != nil &&
		types.Identical(slice.Elem(), types.Universe.Lookup("any").Type()) {
		return last
	}
	return nil
}

func (c *Compiler) closedStockDiagnosticValue(p *Package, arg ast.Expr) {
	t := p.Info.TypeOf(arg)
	if t != nil {
		if _, plain := types.Unalias(t).(*types.Basic); plain {
			return
		}
		if types.Identical(t, types.NewSlice(types.Typ[types.Byte])) {
			return
		}
	}
	c.bad(arg.Pos(), closedPackageInitFeature, "opaque test diagnostics require plain values in the closed stock test graph")
}

func (c *Compiler) checkClosedStockPacketForward(p *Package, owner *ast.FuncDecl, call *ast.CallExpr) {
	if owner == nil {
		c.bad(call.Pos(), closedPackageInitFeature, "test packet must come from a checked local helper")
	}
	sig := p.Info.Defs[owner.Name].(*types.Func).Type().(*types.Signature)
	if vals := closedStockAnyPacket(sig); vals != nil && sig.Recv() == nil && sig.Params().Len() == 3 &&
		standardTestT(sig.Params().At(0).Type()) {
		plan := c.planTestPacket(p, owner, sig, sig.Params().At(0))
		if plan.diagnostics[call] {
			return
		}
	}
	c.bad(call.Pos(), closedPackageInitFeature, "test packet must come from a checked local helper")
}

// Only a plain builtin string on the owning stock testing.T uses the
// non-fatal direct diagnostic. Do not allow arbitrary Testing.Error args.
func (c *Compiler) closedStockPlainTestError(p *Package, owner *ast.FuncDecl, call *ast.CallExpr) bool {
	if owner == nil || c.pkgs["testing"] != nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !stockTestingCommonMethod(p.Info.Selections[sel], "Error") {
		return false
	}
	arg, _ := types.Unalias(p.Info.TypeOf(call.Args[0])).(*types.Basic)
	if arg == nil || arg.Kind() != types.String && arg.Kind() != types.UntypedString {
		return false
	}
	recv, ok := ast.Unparen(sel.X).(*ast.Ident)
	fn, declared := p.Info.Defs[owner.Name].(*types.Func)
	if !ok || !declared {
		return false
	}
	params := fn.Type().(*types.Signature).Params()
	for i := 0; i < params.Len(); i++ {
		if v := params.At(i); p.Info.Uses[recv] == v && standardTestT(v.Type()) {
			return true
		}
	}
	return false
}

// An explicit return can introduce a builtin error interface value
// without a method call in the AST. Keep the exact renderer needed by
// the existing tagged-error ABI, but no opaque or effectful method.
func (c *Compiler) closedStockIntErrorMethod(p *Package, t types.Type, decls map[types.Object]ast.Decl) *ast.FuncDecl {
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || !types.Identical(n.Underlying(), types.Typ[types.Int64]) {
		return nil
	}
	iface := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	if !types.Implements(n, iface) {
		return nil
	}
	sel := types.NewMethodSet(n).Lookup(nil, "Error")
	if sel == nil || len(sel.Index()) != 1 {
		return nil
	}
	fn, _ := sel.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	recv := fn.Type().(*types.Signature).Recv()
	d, _ := decls[fn].(*ast.FuncDecl)
	if recv == nil || !types.Identical(recv.Type(), n) ||
		d == nil || d.Body == nil || len(d.Body.List) != 1 {
		return nil
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 || !totalErrorText(c, p, r.Results[0], recv) {
		return nil
	}
	return d
}
