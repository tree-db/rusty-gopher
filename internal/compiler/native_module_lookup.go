package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A private loader takes one shallow paths header, optionally prepends one
// resolved metadata entry, then probes both names for each path in order.
// FileInfo never escapes either Stat initializer. Stat errors are discarded
// here (including permission/ENOTDIR), unlike the default .jq startup load.
type nativeModuleLookupSource struct {
	path *nativeModulePathSource
	decl *ast.FuncDecl
	fn *types.Func
	code, json *ast.CallExpr
	resolve, missing *ast.CallExpr
	index *ast.IndexExpr
	assert *ast.TypeAssertExpr
	prepend *ast.CallExpr
	join [2]*ast.CallExpr
	base *ast.CallExpr
	probe [2]nativeModuleLookupProbe
	stock map[*ast.CallExpr]*types.Func
}

type nativeModuleLookupProbe struct {
	guard *ast.IfStmt
	call *ast.CallExpr
	ret *ast.ReturnStmt
	exactPath *types.Var
}

type nativeModuleLookupEdge struct {
	call *ast.CallExpr
	path, err *types.Var
}

func nativeModuleLookupParams(s *types.Signature, tail int) bool {
	if s == nil || s.Variadic() || s.Params().Len() != tail+1 ||
		!nativeModulePathAnyString(s.Params().At(0).Type()) {
		return false
	}
	if tail == 2 && !nativeModulePathAnyString(s.Params().At(1).Type()) {
		return false
	}
	t, _ := s.Params().At(tail).Type().(*types.Map)
	return t != nil && nativeModulePathAnyString(t.Key()) &&
		types.Identical(t.Elem(), types.Universe.Lookup("any").Type())
}

func nativeModuleLookupCaller(p *Package, d *ast.FuncDecl, owner *types.Named,
	fn *types.Func, ext string,
) *nativeModuleLookupEdge {
	if d == nil || d.Body == nil || len(d.Body.List) < 2 {
		return nil
	}
	sig, recv := nativeInputOwner(p, d)
	if !nativeModuleLookupParams(sig, 1) || recv == nil || !types.Identical(recv.Type(), types.NewPointer(owner)) ||
		sig.Results().Len() != 2 || !nativeCLIProcessError(sig.Results().At(1).Type()) {
		return nil
	}
	a := nativeCLIProcessShort(d.Body.List[0], 2)
	if a == nil {
		return nil
	}
	n := nativeCLIProcessMethod(p, a.Rhs[0], recv, fn, 3)
	x, er := nativeInputDef(p, a.Lhs[0]), nativeInputDef(p, a.Lhs[1])
	if n == nil || n.Ellipsis.IsValid() || x == nil || er == nil ||
		nativeInputUse(p, n.Args[0]) != sig.Params().At(0) ||
		!nativeEnvironStringConstant(p, n.Args[1], ext) || nativeInputUse(p, n.Args[2]) != sig.Params().At(1) ||
		!nativeModulePathAnyString(x.Type()) || !nativeCLIProcessError(er.Type()) {
		return nil
	}
	guard := nativeModuleInitGuard(p, d.Body.List[1], er)
	if guard == nil || len(guard.Body.List) != 1 || nativeModuleInitReturn(p, guard.Body.List[0], true, er) == nil {
		return nil
	}
	return &nativeModuleLookupEdge{n, x, er}
}

func (q *nativeModuleLookupSource) external(x ast.Expr, pkg, name string, n int) *ast.CallExpr {
	c, fn := nativeModulePathCall(q.path.pkg, x, pkg, name, n)
	if c != nil {
		q.stock[c] = fn
	}
	return c
}

func (q *nativeModuleLookupSource) metadata(s ast.Stmt, paths, meta *types.Var) bool {
	p := q.path.pkg
	outer, _ := s.(*ast.IfStmt)
	if outer == nil || outer.Else != nil || len(outer.Body.List) != 1 {
		return false
	}
	a := nativeCLIProcessShort(outer.Init, 2)
	if a == nil {
		return false
	}
	x, ok := nativeInputDef(p, a.Lhs[0]), nativeInputDef(p, a.Lhs[1])
	if x == nil || ok == nil || !nativeModulePathAnyString(x.Type()) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) || nativeInputUse(p, outer.Cond) != ok {
		return false
	}
	q.assert, _ = ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	if q.assert == nil || q.assert.Type == nil || !nativeModulePathAnyString(p.Info.TypeOf(q.assert.Type)) {
		return false
	}
	q.index, _ = ast.Unparen(q.assert.X).(*ast.IndexExpr)
	if q.index == nil || nativeInputUse(p, q.index.X) != meta ||
		!nativeEnvironStringConstant(p, q.index.Index, "search") {
		return false
	}
	inner, _ := outer.Body.List[0].(*ast.IfStmt)
	if inner == nil || inner.Else != nil || len(inner.Body.List) != 1 ||
		!nativeModulePathNonEmpty(p, inner.Cond, x) {
		return false
	}
	q.resolve, _ = ast.Unparen(nativeModulePathStore(p, inner.Init, x)).(*ast.CallExpr)
	resolver, _ := p.Info.Defs[q.path.resolver.Name].(*types.Func)
	if resolver == nil || q.resolve == nil || q.resolve.Ellipsis.IsValid() || len(q.resolve.Args) != 2 ||
		nativeCLIPositionalIdentFunc(p.Info, q.resolve.Fun) != resolver ||
		nativeInputUse(p, q.resolve.Args[0]) != x || !nativeEnvironStringConstant(p, q.resolve.Args[1], "") {
		return false
	}
	q.prepend, _ = ast.Unparen(nativeModulePathStore(p, inner.Body.List[0], paths)).(*ast.CallExpr)
	if q.prepend == nil || !q.prepend.Ellipsis.IsValid() || len(q.prepend.Args) != 2 ||
		!nativeCLIProcessBuiltin(p, q.prepend.Fun, "append") || nativeInputUse(p, q.prepend.Args[1]) != paths {
		return false
	}
	front, _ := ast.Unparen(q.prepend.Args[0]).(*ast.CompositeLit)
	return front != nil && front.Type != nil && len(front.Elts) == 1 &&
		types.Identical(p.Info.TypeOf(front), paths.Type()) && nativeInputUse(p, front.Elts[0]) == x
}

func (q *nativeModuleLookupSource) loop(r *ast.RangeStmt, paths, name, ext *types.Var) bool {
	p := q.path.pkg
	if r == nil || r.Tok != token.DEFINE || r.Body == nil || len(r.Body.List) != 4 ||
		nativeInputUse(p, r.X) != paths || nativeInputIdent(r.Key) == nil || nativeInputIdent(r.Key).Name != "_" {
		return false
	}
	base := nativeInputDef(p, r.Value)
	a := nativeCLIProcessShort(r.Body.List[0], 1)
	if base == nil || !nativeModulePathAnyString(base.Type()) || a == nil {
		return false
	}
	x := nativeInputDef(p, a.Lhs[0])
	if x == nil || !nativeModulePathAnyString(x.Type()) {
		return false
	}
	q.join[0] = q.external(a.Rhs[0], "path/filepath", "Join", 2)
	q.join[1] = q.external(nativeModulePathStore(p, r.Body.List[2], x), "path/filepath", "Join", 3)
	if q.join[0] == nil || q.join[1] == nil || nativeInputUse(p, q.join[0].Args[0]) != base ||
		nativeInputUse(p, q.join[1].Args[0]) != base || nativeInputUse(p, q.join[1].Args[1]) != name {
		return false
	}
	first, second := terminalBinary(q.join[0].Args[1], token.ADD), terminalBinary(q.join[1].Args[2], token.ADD)
	if first == nil || second == nil || nativeInputUse(p, first.X) != name ||
		nativeInputUse(p, first.Y) != ext || nativeInputUse(p, second.Y) != ext {
		return false
	}
	q.base = q.external(second.X, "path/filepath", "Base", 1)
	if q.base == nil || nativeInputUse(p, q.base.Args[0]) != name {
		return false
	}
	for i := range q.probe {
		guard, _ := r.Body.List[1+2*i].(*ast.IfStmt)
		if guard == nil || guard.Else != nil || len(guard.Body.List) != 1 {
			return false
		}
		init := nativeCLIProcessShort(guard.Init, 2)
		if init == nil || nativeInputIdent(init.Lhs[0]) == nil || nativeInputIdent(init.Lhs[0]).Name != "_" {
			return false
		}
		er := nativeInputDef(p, init.Lhs[1])
		call := q.external(init.Rhs[0], "os", "Stat", 1)
		t := terminalBinary(guard.Cond, token.EQL)
		if er == nil || !nativeCLIProcessError(er.Type()) || call == nil || nativeInputUse(p, call.Args[0]) != x ||
			t == nil || nativeInputUse(p, t.X) != er || !nativeCLIProcessBuiltin(p, t.Y, "nil") {
			return false
		}
		ret := nativeModuleInitReturn(p, guard.Body.List[0], false, er)
		if ret == nil || nativeInputUse(p, ret.Results[0]) != x {
			return false
		}
		q.probe[i] = nativeModuleLookupProbe{guard, call, ret, x}
	}
	return true
}

func prepareNativeModuleLookup(path *nativeModulePathSource, d, code, json *ast.FuncDecl) *nativeModuleLookupSource {
	if path == nil || path.pkg == nil || path.pkg.Info == nil || path.loader == nil ||
		path.resolver == nil || d == nil || code == nil || json == nil || code == json ||
		d == code || d == json || d.Body == nil || len(d.Body.List) != 4 {
		return nil
	}
	p := path.pkg
	holder, _ := path.loader.Underlying().(*types.Struct)
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	sig, recv := nativeInputOwner(p, d)
	if fn == nil || fn.Pkg() != p.Type || holder == nil || holder.NumFields() != 1 ||
		!nativeModuleLookupParams(sig, 2) || recv == nil || !types.Identical(recv.Type(), types.NewPointer(path.loader)) ||
		sig.Results().Len() != 2 || !nativeModulePathAnyString(sig.Results().At(0).Type()) ||
		!nativeCLIProcessError(sig.Results().At(1).Type()) {
		return nil
	}
	codeEdge := nativeModuleLookupCaller(p, code, path.loader, fn, ".jq")
	jsonEdge := nativeModuleLookupCaller(p, json, path.loader, fn, ".json")
	if codeEdge == nil || jsonEdge == nil || codeEdge.call == jsonEdge.call {
		return nil
	}
	// This function is private to the loaded package, and its only typed
	// values are these calls (no method values, interface or other relay).
	if fn.Exported() || len(fn.Name()) == 0 {
		return nil
	}
	a, _ := ast.Unparen(codeEdge.call.Fun).(*ast.SelectorExpr)
	b, _ := ast.Unparen(jsonEdge.call.Fun).(*ast.SelectorExpr)
	if a == nil || b == nil {
		return nil
	}
	seen := 0
	for id, use := range p.Info.Uses {
		if use == fn {
			if id != a.Sel && id != b.Sel {
				return nil
			}
			seen++
		}
	}
	if seen != 2 {
		return nil
	}
	// A same-package interface dispatch with this private method name
	// must not become an invisible third entry to the proved flow.
	for n, sel := range p.Info.Selections {
		m, _ := sel.Obj().(*types.Func)
		if m != nil && m.Name() == fn.Name() && m.Pkg() == fn.Pkg() && n != a && n != b {
			return nil
		}
	}
	body := d.Body.List
	header := nativeCLIProcessShort(body[0], 1)
	if header == nil || !nativeCLIProcessField(p, header.Rhs[0], recv, holder.Field(0)) {
		return nil
	}
	paths := nativeInputDef(p, header.Lhs[0])
	if paths == nil || !types.Identical(paths.Type(), types.NewSlice(types.Typ[types.String])) {
		return nil
	}
	q := &nativeModuleLookupSource{path: path, decl: d, fn: fn, code: codeEdge.call, json: jsonEdge.call,
		stock: map[*ast.CallExpr]*types.Func{}}
	name, ext, meta := sig.Params().At(0), sig.Params().At(1), sig.Params().At(2)
	r, _ := body[2].(*ast.RangeStmt)
	if !q.metadata(body[1], paths, meta) || !q.loop(r, paths, name, ext) {
		return nil
	}
	ret, _ := body[3].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 || !nativeEnvironStringConstant(p, ret.Results[0], "") {
		return nil
	}
	q.missing = q.external(ret.Results[1], "fmt", "Errorf", 2)
	if q.missing == nil || !nativeEnvironStringConstant(p, q.missing.Args[0], "module not found: %q") ||
		nativeInputUse(p, q.missing.Args[1]) != name {
		return nil
	}
	return q
}
