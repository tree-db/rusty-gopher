package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A local anonymous test table can combine one []byte slot with a stable Go
// error value. Unlike package fixtures it remains a runtime literal: computed
// keys are evaluated once, at the original statement and in source order.
func mixedLocalByteErrorShape(t types.Type) (*types.Struct, *types.Var) {
	s, ok := t.(*types.Slice)
	if !ok {
		return nil, nil
	}
	r, ok := s.Elem().(*types.Struct)
	if !ok || r.NumFields() < 2 || r.NumFields() > 8 {
		return nil, nil
	}
	var b, err *types.Var
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		switch {
		case f.Embedded(), f.Name() == "_", r.Tag(i) != "":
			return nil, nil
		case exactFixtureBytes(f.Type()) && b == nil:
			b = f
		case goError(f.Type()) && err == nil:
			err = f
		case testPrintScalar(f.Type()) != nil && !goFloat32(f.Type()) && !goFloat64(f.Type()):
		default:
			return nil, nil
		}
	}
	if b == nil || err == nil {
		return nil, nil
	}
	return r, b
}

func mixedFixtureParents(root ast.Node) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	return parents
}

const mixedLocalByteBuiltinGraph = "local mixed byte/error test rows"

func fixtureBuiltin(p *Package, call *ast.CallExpr, name string) bool {
	id, ok := call.Fun.(*ast.Ident)
	return ok && p.Info.ObjectOf(id) == types.Universe.Lookup(name)
}

func groupedFixtureLenCap(p *Package, call *ast.CallExpr, x ast.Expr) string {
	if len(call.Args) != 1 || call.Args[0] != x {
		return ""
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || call.Fun == id {
		return ""
	}
	b, _ := p.Info.Uses[id].(*types.Builtin)
	if b != nil && (b == types.Universe.Lookup("len") || b == types.Universe.Lookup("cap")) {
		return b.Name()
	}
	return ""
}

// Allowed local row accesses include direct synchronous subtest callbacks, not
// arbitrary escapes, captures, deferred operands or asynchronously run work.
func (e Emitter) mixedFixtureBodyUse(n ast.Node, parents map[ast.Node]ast.Node) bool {
	inCallback := false
	for a := parents[n]; a != nil; a = parents[a] {
		switch x := a.(type) {
		case *ast.GoStmt, *ast.DeferStmt:
			return false
		case *ast.FuncLit:
			if inCallback || e.c.pkgs["testing"] != nil || e.subtestCallbackSignature(x) == nil {
				return false
			}
			callback := outerRuneRowExpr(x, parents)
			call, ok := parents[callback].(*ast.CallExpr)
			if !ok || len(call.Args) != 2 || call.Args[1] != callback {
				return false
			}
			method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return false
			}
			s := e.p.Info.Selections[method]
			if s == nil || s.Kind() != types.MethodVal || s.Obj().Name() != "Run" ||
				s.Obj().Pkg() == nil || s.Obj().Pkg().Path() != "testing" || !standardTestT(s.Recv()) {
				return false
			}
			inCallback = true
		}
	}
	return true
}

func (e Emitter) mixedFixtureRowsStayLocal(f *ast.FuncDecl, parents map[ast.Node]ast.Node, table, bytesField *types.Var) bool {
	info := e.p.Info
	// An ordinary copied scalar, including the error interface itself,
	// preserves its existing value and stable identity. The byte header needs
	// a stronger proof: no address, store, reslice escape or unknown caller.
	proof := fixtureByteProof{c: e.c, valueReads: true, seen: map[fixtureByteFormal]uint8{}}
	rows := map[*types.Var]bool{}
	ok := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		id, isID := n.(*ast.Ident)
		if !isID || info.Uses[id] != table {
			return true
		}
		x := outerRuneRowExpr(id, parents)
		r, isRange := parents[x].(*ast.RangeStmt)
		if !isRange || r.X != x || r.Tok != token.DEFINE {
			ok = false
			return false
		}
		for at := parents[r]; at != nil; at = parents[at] {
			if _, nested := at.(*ast.FuncLit); nested {
				ok = false
				return false
			}
		}
		v, idOK := r.Value.(*ast.Ident)
		if !idOK || v.Name == "_" {
			ok = false
			return false
		}
		row, _ := info.Defs[v].(*types.Var)
		if row == nil {
			ok = false
			return false
		}
		rows[row] = true
		return true
	})
	if !ok || len(rows) == 0 {
		return false
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		id, isID := n.(*ast.Ident)
		v, _ := info.Uses[id].(*types.Var)
		if !isID || !rows[v] {
			return true
		}
		x := outerRuneRowExpr(id, parents)
		sel, field := parents[x].(*ast.SelectorExpr)
		if !field || sel.X != x || !e.mixedFixtureBodyUse(sel, parents) {
			ok = false
			return false
		}
		selection := info.Selections[sel]
		if selection == nil || selection.Kind() != types.FieldVal || selection.Indirect() || len(selection.Index()) != 1 {
			ok = false
			return false
		}
		x = outerRuneRowExpr(sel, parents)
		p := parents[x]
		if selection.Obj() == bytesField {
			call, isCall := p.(*ast.CallExpr)
			if isCall {
				// Refuse an unsupported grouped builtin at its actual use,
				// not as a misleading failure of the enclosing table shape.
				if b := groupedFixtureLenCap(e.p, call, x); b != "" {
					e.reject(call, "parenthesized builtin is not lowered with "+mixedLocalByteBuiltinGraph+": "+b)
				}
			}
			ok = isCall && (pinnedBytePredicate(e.c, e.p, x, call) || proof.arguments(e.p, x, call, 0) ||
				(!call.Ellipsis.IsValid() && len(call.Args) == 1 && call.Args[0] == x &&
					(fixtureBuiltin(e.p, call, "len") || fixtureBuiltin(e.p, call, "cap"))))
			return ok
		}
		if goError(selection.Obj().Type()) {
			if call, isCall := p.(*ast.CallExpr); isCall && !call.Ellipsis.IsValid() && len(call.Args) == 2 {
				f := e.c.standardImportedFunc(e.p, call)
				if f != nil && f.Pkg().Path() == "errors" && f.Name() == "Is" && call.Args[1] == x {
					return true
				}
			}
		}
		// Copying/reassigning an error via a local declaration is not
		// needed here. Do not change the shared readonly-fixture order
		// mode as a side effect of merely considering an unmatched row.
		if goError(selection.Obj().Type()) {
			if _, assign := p.(*ast.AssignStmt); assign {
				ok = false
				return false
			}
		}
		ok = e.runeRowRead(x, p)
		return ok
	})
	return ok
}

// Match one selected local literal by typed variable/declaration identity,
// not by the fixture's field names, package, or test name.
func (c *Compiler) collectMixedLocalByteErrorRows() {
	if c.heapClasses == "" || !c.bytesLexCompareOrder {
		return
	}
	// A global normally has no unnamed alias outside typed references.
	// Refuse linker aliases explicitly before copying any static bytes.
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:linkname ") || strings.HasPrefix(comment.Text, "//go:linkname\t") {
						return
					}
				}
			}
		}
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p, test: true}
		for _, file := range p.Files {
			meta := c.fs.File(file.Pos())
			if meta == nil || !strings.HasSuffix(meta.Name(), "_test.go") {
				continue
			}
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Body == nil || !looksLikeGoTest(f.Name.Name, "Test") ||
					!testingParam(p, f, "T") || !goTestSyntax(f, "T") {
					continue
				}
				var parents map[ast.Node]ast.Node
				ast.Inspect(f.Body, func(n ast.Node) bool {
					a, ok := n.(*ast.AssignStmt)
					if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
						return true
					}
					id, ok := a.Lhs[0].(*ast.Ident)
					lit, literal := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
					if !ok || id.Name == "_" || !literal || len(lit.Elts) == 0 || len(lit.Elts) > 32 {
						return true
					}
					binding, _ := p.Info.Defs[id].(*types.Var)
					if binding == nil || !types.Identical(binding.Type(), p.Info.TypeOf(lit)) {
						return true
					}
					row, bytesField := mixedLocalByteErrorShape(binding.Type())
					if row == nil {
						return true
					}
					if parents == nil {
						parents = mixedFixtureParents(f.Body)
					}
					for at := parents[a]; at != nil; at = parents[at] {
						if _, nested := at.(*ast.FuncLit); nested {
							return true
						}
					}
					views := e.mixedFixtureLiteralViews(lit, row, bytesField)
					if views == nil || !e.mixedFixtureRowsStayLocal(f, parents, binding, bytesField) {
						return true
					}
					if c.testErrorRows == nil {
						c.testErrorRows = map[*types.Struct]bool{}
					}
					c.testErrorRows[row] = true
					c.mixedLocalByteOrder = true
					e.noteMixedTestFreshByteAppends(lit, bytesField)
					if c.immutableTestByteViews == nil {
						c.immutableTestByteViews = map[*ast.SliceExpr]bool{}
					}
					for view := range views {
						c.immutableTestByteViews[view] = true
					}
					return true
				})
			}
		}
	}
}
