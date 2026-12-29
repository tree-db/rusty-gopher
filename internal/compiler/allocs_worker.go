package compiler

import (
	"bytes"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
)

type allocationWorkerPlan struct {
	imports   map[*ast.ImportSpec]bool
	queries   map[*ast.CallExpr]bool
	observers map[*ast.FuncDecl]*allocationWorkerObserver
}

type allocationWorkerObserver struct {
	entry  *ast.DeferStmt
	body   *ast.BlockStmt
	assert *ast.TypeAssertExpr
	panics map[*ast.CallExpr]bool
}

func pinnedAllocationWorkerSDK(c *Compiler, runtime GoPackage) bool {
	return c.heapProfileName == heapMode && c.pkgs["runtime"] == nil && runtime.Standard && runtime.Goroot &&
		runtime.Dir == filepath.Join(c.heapGoRoot, "src", "runtime") &&
		pinnedNativeStockMathFiles(runtime.Dir, map[string]nativeStockMathSourcePin{
			"debug.go": {8438, "01d5f04213a154af89bee99c8acfafa16ff116b83765126ad970c55f4df1d222"},
		})
}

func runtimeWorkerImport(file *ast.File, p *Package) (*ast.ImportSpec, *types.PkgName) {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != "runtime" {
			continue
		}
		if spec.Name == nil {
			binding, _ := p.Info.Implicits[spec].(*types.PkgName)
			return spec, binding
		}
		if spec.Name.Name != "." && spec.Name.Name != "_" {
			binding, _ := p.Info.Defs[spec.Name].(*types.PkgName)
			return spec, binding
		}
	}
	return nil, nil
}

func checkedAllocationWorker(c *Compiler, p *Package, call *ast.CallExpr) bool {
	fn := c.standardImportedFunc(p, call)
	if fn == nil || fn.Pkg().Path() != "runtime" || fn != fn.Pkg().Scope().Lookup("GOMAXPROCS") {
		return false
	}
	sig := fn.Type().(*types.Signature)
	return !sig.Variadic() && sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		sig.Params().At(0).Type() == types.Typ[types.Int] && sig.Results().At(0).Type() == types.Typ[types.Int]
}

func allocationWorkerZero(p *Package, call *ast.CallExpr) bool {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return false
	}
	v := p.Info.Types[ast.Unparen(call.Args[0])].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

func (plan *allocationWorkerPlan) recordQuery(e Emitter, call *ast.CallExpr, covered map[*ast.Ident]bool) {
	if !allocationWorkerZero(e.p, call) {
		e.reject(call, "runtime.GOMAXPROCS requires a constant zero argument in the serial test model")
	}
	plan.queries[call] = true
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	covered[ast.Unparen(sel.X).(*ast.Ident)] = true
}

func (plan *allocationWorkerPlan) planFile(c *Compiler, p *Package, file *ast.File, spec *ast.ImportSpec, binding *types.PkgName, calls map[*ast.CallExpr]*allocationTestCall) {
	e := Emitter{c: c, p: p}
	covered := make(map[*ast.Ident]bool)
	for _, root := range c.testFileRoots(p, file) {
		if root.Kind != "unit" || root.decl.Body == nil || !goTestSyntax(root.decl, "T") || !testingParam(p, root.decl, "T") {
			continue
		}
		recovery := planAllocationWorkerObserver(e, root.decl, calls)
		var visit func(ast.Node) bool
		visit = func(node ast.Node) bool {
			switch x := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if checkedAllocationWorker(c, p, x) {
					plan.recordQuery(e, x, covered)
				}
				if call := calls[x]; call != nil && call.refusal == "" {
					ast.Inspect(call.callback.Body, visit)
				}
			}
			return true
		}
		ast.Inspect(root.decl.Body, visit)
		if recovery != nil {
			ast.Inspect(recovery.body, visit)
			plan.observers[root.decl] = recovery
		}
	}
	if len(covered) == 0 {
		return
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && p.Info.Uses[id] == binding && !covered[id] {
			e.reject(id, "runtime import requires direct selected serial GOMAXPROCS(0) queries")
		}
		return true
	})
	plan.imports[spec] = true
}

// Check the retained graph, including test siblings that never use the
// adapter. They must not introduce parallel Go work into the serial model.
func (plan *allocationWorkerPlan) checkSerialGraph(c *Compiler, testPackages []*Package) {
	checked := make(map[*Package]bool)
	var first ast.Node
	var owner *Package
	check := func(p *Package) {
		if p == nil || checked[p] {
			return
		}
		checked[p] = true
		for _, f := range p.Files {
			ast.Inspect(f, func(node ast.Node) bool {
				parallel := false
				switch x := node.(type) {
				case *ast.GoStmt:
					parallel = true
				case *ast.SelectorExpr:
					fn, _ := p.Info.ObjectOf(x.Sel).(*types.Func)
					if fn != nil && fn.Pkg() != nil {
						path := fn.Pkg().Path()
						parallel = path == "testing" && fn.Name() == "Parallel" ||
							path == "time" && fn.Name() == "AfterFunc"
					}
				}
				if parallel && (first == nil || node.Pos() < first.Pos()) {
					first, owner = node, p
				}
				return true
			})
		}
	}
	for _, p := range testPackages {
		check(p)
	}
	for _, p := range c.pkgs {
		check(p)
	}
	if first != nil {
		Emitter{c: c, p: owner}.reject(first, "runtime.GOMAXPROCS serial tests cannot run parallel test work")
	}
}

func (c *Compiler) workerAllocationTests() *allocationWorkerPlan {
	if c.allocationTests == nil {
		return nil
	}
	return c.allocationTests.worker
}

func (c *Compiler) allocationTestRuntime() []byte {
	if c.workerAllocationTests() != nil {
		return allocsPerRunRuntime
	}
	core, _, _ := bytes.Cut(allocsPerRunRuntime, []byte("\n// Serial processor settings."))
	return core
}

func allocationWorkerReport(e Emitter, call *ast.CallExpr, handle *types.Var, argOK func(ast.Expr) bool) bool {
	if call == nil || len(call.Args) == 0 || call.Ellipsis.IsValid() {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !e.recoverRef(sel.X, handle) {
		return false
	}
	fn, _ := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "testing" ||
		(fn.Name() != "Logf" && fn.Name() != "Errorf") {
		return false
	}
	format := e.p.Info.Types[ast.Unparen(call.Args[0])].Value
	if format == nil || format.Kind() != constant.String {
		return false
	}
	for _, arg := range call.Args[1:] {
		if !argOK(arg) {
			return false
		}
	}
	return true
}

// The leading direct observer reads only the checked string payload and
// fresh worker observations. Its test handle and each operand retain their
// checked bindings. Other defers continue through the existing lowering.
func planAllocationWorkerObserver(e Emitter, root *ast.FuncDecl, calls map[*ast.CallExpr]*allocationTestCall) *allocationWorkerObserver {
	entry, body, bound := e.directPlainStringRecoverProbe(root)
	if body == nil || len(body.List) < 3 {
		return nil
	}
	p := e.p
	fn, _ := p.Info.Defs[root.Name].(*types.Func)
	handle := fn.Type().(*types.Signature).Params().At(0)
	name, value := workerObserverDefinition(body.List[0])
	asserted, ok := value.(*ast.TypeAssertExpr)
	if !ok || !e.recoverRef(asserted.X, bound) || !types.Identical(p.Info.TypeOf(asserted), types.Typ[types.String]) {
		return nil
	}
	payload, _ := p.Info.Defs[name].(*types.Var)
	if payload == nil {
		return nil
	}
	workers := make(map[types.Object]bool)
	for _, stmt := range body.List[1 : len(body.List)-1] {
		name, value := workerObserverDefinition(stmt)
		call, ok := value.(*ast.CallExpr)
		binding, _ := p.Info.Defs[name].(*types.Var)
		if !ok || binding == nil || !checkedAllocationWorker(e.c, p, call) {
			return nil
		}
		workers[binding] = true
	}
	stmt, ok := body.List[len(body.List)-1].(*ast.ExprStmt)
	if !ok {
		return nil
	}
	show, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	var sawPayload, sawWorker bool
	if !allocationWorkerReport(e, show, handle, func(x ast.Expr) bool {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			binding := p.Info.ObjectOf(id)
			if binding == payload {
				sawPayload = true
				return true
			}
			if workers[binding] {
				sawWorker = true
				return true
			}
		}
		return p.Info.Types[ast.Unparen(x)].Value != nil
	}) || !sawPayload || !sawWorker {
		return nil
	}
	proof := allocationWorkerRootProof{e: e, handle: handle, calls: calls, panics: make(map[*ast.CallExpr]bool)}
	if !proof.block(root.Body.List[1:]) || len(proof.panics) == 0 {
		return nil
	}
	return &allocationWorkerObserver{entry: entry, body: body, assert: asserted, panics: proof.panics}
}

func workerObserverDefinition(stmt ast.Stmt) (*ast.Ident, ast.Expr) {
	def, ok := stmt.(*ast.AssignStmt)
	if !ok || def.Tok != token.DEFINE || len(def.Lhs) != 1 || len(def.Rhs) != 1 {
		return nil, nil
	}
	name, _ := def.Lhs[0].(*ast.Ident)
	return name, ast.Unparen(def.Rhs[0])
}

type allocationWorkerRootProof struct {
	e      Emitter
	handle *types.Var
	calls  map[*ast.CallExpr]*allocationTestCall
	panics map[*ast.CallExpr]bool
}

// Certify the origin of every recoverable Go panic on the ordinary test
// body. A Rust panic or a Go panic outside the proved callback must not be
// presented to the observer as a builtin string.
func (q allocationWorkerRootProof) block(list []ast.Stmt) bool {
	for _, stmt := range list {
		switch s := stmt.(type) {
		case *ast.BlockStmt:
			if !q.block(s.List) {
				return false
			}
		case *ast.IfStmt:
			var init, other []ast.Stmt
			if s.Init != nil {
				init = []ast.Stmt{s.Init}
			}
			if s.Else != nil {
				other = []ast.Stmt{s.Else}
			}
			if !q.block(init) || !q.expr(s.Cond) || !q.block(s.Body.List) || !q.block(other) {
				return false
			}
		case *ast.AssignStmt:
			if len(s.Lhs) != 1 || len(s.Rhs) != 1 || !q.expr(s.Rhs[0]) {
				return false
			}
			id, ok := s.Lhs[0].(*ast.Ident)
			if !ok || !(s.Tok == token.DEFINE && q.local(id) || s.Tok == token.ASSIGN && id.Name == "_") {
				return false
			}
		case *ast.ExprStmt:
			call, _ := ast.Unparen(s.X).(*ast.CallExpr)
			if !allocationWorkerReport(q.e, call, q.handle, q.expr) && !q.expr(s.X) {
				return false
			}
		case *ast.ReturnStmt:
			if len(s.Results) != 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (q allocationWorkerRootProof) local(id *ast.Ident) bool {
	p := q.e.p
	v, ok := p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return false
	}
	switch v.Type() {
	case types.Typ[types.Bool], types.Typ[types.Int], types.Typ[types.Int64], types.Typ[types.Float64], types.Typ[types.String]:
		return true
	}
	return false
}

func (q allocationWorkerRootProof) expr(expr ast.Expr) bool {
	p := q.e.p
	expr = ast.Unparen(expr)
	if p.Info.Types[expr].Value != nil {
		return true
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return q.local(x)
	case *ast.UnaryExpr:
		return x.Op == token.NOT && q.expr(x.X)
	case *ast.BinaryExpr:
		switch x.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return q.expr(x.X) && q.expr(x.Y)
		}
	case *ast.CallExpr:
		if checkedAllocationWorker(q.e.c, p, x) {
			return allocationWorkerZero(p, x)
		}
		if call := q.calls[x]; call != nil && call.refusal == "" && len(call.stores) == 0 && len(call.sites) == 0 {
			runs := p.Info.Types[ast.Unparen(x.Args[0])].Value
			if runs == nil || runs.Kind() != constant.Int || constant.Sign(runs) <= 0 {
				return false
			}
			valid := true
			ast.Inspect(call.callback.Body, func(node ast.Node) bool {
				pn, ok := node.(*ast.CallExpr)
				if ok && q.e.recoverBuiltin(pn, "panic", 1) {
					if !types.Identical(types.Default(p.Info.TypeOf(pn.Args[0])), types.Typ[types.String]) {
						valid = false
					} else {
						q.panics[pn] = true
					}
				}
				return valid
			})
			return valid
		}
	}
	return false
}
