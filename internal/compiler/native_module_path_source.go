package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// One path resolution is shared by the actual constructor, metadata-search
// and import parsing. This is not permission for module I/O or arbitrary
// OS/Path operations elsewhere in the same file.
type nativeModulePathSource struct {
	pkg *Package
	newDecl, resolver *ast.FuncDecl
	setup, joinHome, joinOrigin, joinRelative *ast.CallExpr
	absolute, prefixHome, prefixOrigin *ast.CallExpr
	home, executable, symlinks, executableDir *ast.CallExpr
	makeList, addPath *ast.CallExpr
	loader *types.Named
	fn map[*ast.CallExpr]*types.Func
}

func nativeModulePathCall(p *Package, x ast.Expr, path, name string, n int) (*ast.CallExpr, *types.Func) {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil {
		return nil, nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	f, _ := p.Info.Uses[s.Sel].(*types.Func)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != path || f.Name() != name ||
		!nativeCLIProcessImportFunction(p, c, f, n) {
		return nil, nil
	}
	return c, f
}

func (q *nativeModulePathSource) call(x ast.Expr, path, name string, n int) *ast.CallExpr {
	c, f := nativeModulePathCall(q.pkg, x, path, name, n)
	if c != nil {
		q.fn[c] = f
	}
	return c
}

func nativeModulePathTail(p *Package, x ast.Expr, raw *types.Var, from int64) bool {
	s, _ := ast.Unparen(x).(*ast.SliceExpr)
	if s == nil || s.Slice3 || s.High != nil || s.Max != nil || s.Low == nil || nativeInputUse(p, s.X) != raw {
		return false
	}
	i := p.Info.Types[s.Low].Value
	return i != nil && i.Kind() == constant.Int && constant.Compare(i, token.EQL, constant.MakeInt64(from))
}

func nativeModulePathGuard(p *Package, stmt ast.Stmt, errLocal *types.Var) bool {
	s, _ := stmt.(*ast.IfStmt)
	return s != nil && s.Init == nil && s.Else == nil && len(s.Body.List) == 1 &&
		nativeCLIProcessNotNil(p, s.Cond, errLocal) && nativeEnvironStringConstant(p, nativeCLIProcessPlainReturn(s.Body.List[0]), "")
}

func nativeModulePathAnyString(t types.Type) bool {
	return t != nil && types.Identical(t, types.Typ[types.String])
}

func nativeModulePathCheckResolver(q *nativeModulePathSource) bool {
	p, d := q.pkg, q.resolver
	if d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) != 1 {
		return false
	}
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	if fn == nil || fn.Parent() != p.Type.Scope() {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 1 || !nativeModulePathAnyString(sig.Results().At(0).Type()) {
		return false
	}
	path, dir := sig.Params().At(0), sig.Params().At(1)
	sw, _ := d.Body.List[0].(*ast.SwitchStmt)
	if sw == nil || sw.Init != nil || sw.Tag != nil || len(sw.Body.List) != 4 ||
		!nativeModulePathAnyString(path.Type()) || !nativeModulePathAnyString(dir.Type()) {
		return false
	}
	const fp, st, os = "path/filepath", "strings", "os"
	c := make([]*ast.CaseClause, len(sw.Body.List))
	for i, node := range sw.Body.List {
		c[i], _ = node.(*ast.CaseClause)
		if c[i] == nil || (i != 3 && len(c[i].List) != 1) || (i == 3 && len(c[i].List) != 0) {
			return false
		}
	}
	if len(c[0].Body) != 1 || len(c[1].Body) != 3 || len(c[2].Body) != 5 || len(c[3].Body) != 1 ||
		nativeInputUse(p, nativeCLIProcessPlainReturn(c[0].Body[0])) != path {
		return false
	}
	q.absolute = q.call(c[0].List[0], fp, "IsAbs", 1)
	q.prefixHome = q.call(c[1].List[0], st, "HasPrefix", 2)
	q.prefixOrigin = q.call(c[2].List[0], st, "HasPrefix", 2)
	if q.absolute == nil || q.prefixHome == nil || q.prefixOrigin == nil ||
		nativeInputUse(p, q.absolute.Args[0]) != path || nativeInputUse(p, q.prefixHome.Args[0]) != path ||
		nativeInputUse(p, q.prefixOrigin.Args[0]) != path || !nativeEnvironStringConstant(p, q.prefixHome.Args[1], "~/") ||
		!nativeEnvironStringConstant(p, q.prefixOrigin.Args[1], "$ORIGIN/") {
		return false
	}

	home := nativeCLIProcessShort(c[1].Body[0], 2)
	if home == nil {
		return false
	}
	h, homeErr := nativeInputDef(p, home.Lhs[0]), nativeInputDef(p, home.Lhs[1])
	q.home = q.call(home.Rhs[0], os, "UserHomeDir", 0)
	q.joinHome = q.call(nativeCLIProcessPlainReturn(c[1].Body[2]), fp, "Join", 2)
	if h == nil || homeErr == nil || !nativeModulePathAnyString(h.Type()) || !nativeCLIProcessError(homeErr.Type()) ||
		q.home == nil || !nativeModulePathGuard(p, c[1].Body[1], homeErr) || h == dir ||
		q.joinHome == nil || nativeInputUse(p, q.joinHome.Args[0]) != h ||
		!nativeModulePathTail(p, q.joinHome.Args[1], path, 2) {
		return false
	}

	exec := nativeCLIProcessShort(c[2].Body[0], 2)
	set, _ := c[2].Body[2].(*ast.AssignStmt)
	if exec == nil || set == nil || set.Tok != token.ASSIGN || len(set.Lhs) != 2 || len(set.Rhs) != 1 {
		return false
	}
	exe, execErr := nativeInputDef(p, exec.Lhs[0]), nativeInputDef(p, exec.Lhs[1])
	q.executable = q.call(exec.Rhs[0], os, "Executable", 0)
	q.symlinks = q.call(set.Rhs[0], fp, "EvalSymlinks", 1)
	if exe == nil || execErr == nil || !nativeModulePathAnyString(exe.Type()) || !nativeCLIProcessError(execErr.Type()) ||
		q.executable == nil || !nativeModulePathGuard(p, c[2].Body[1], execErr) || q.symlinks == nil ||
		nativeInputUse(p, set.Lhs[0]) != exe || nativeInputUse(p, set.Lhs[1]) != execErr ||
		nativeInputUse(p, q.symlinks.Args[0]) != exe || !nativeModulePathGuard(p, c[2].Body[3], execErr) {
		return false
	}
	q.joinOrigin = q.call(nativeCLIProcessPlainReturn(c[2].Body[4]), fp, "Join", 2)
	if q.joinOrigin == nil || !nativeModulePathTail(p, q.joinOrigin.Args[1], path, 8) {
		return false
	}
	q.executableDir = q.call(q.joinOrigin.Args[0], fp, "Dir", 1)
	q.joinRelative = q.call(nativeCLIProcessPlainReturn(c[3].Body[0]), fp, "Join", 2)
	return q.executableDir != nil && nativeInputUse(p, q.executableDir.Args[0]) == exe &&
		q.joinRelative != nil && nativeInputUse(p, q.joinRelative.Args[0]) == dir && nativeInputUse(p, q.joinRelative.Args[1]) == path
}

func prepareNativeModulePathSource(p *Package, selected, resolve *ast.FuncDecl, owner *types.Named) *nativeModulePathSource {
	if p == nil || p.Info == nil || p.Type == nil || selected == nil || selected.Body == nil || owner == nil ||
		owner.Obj().Pkg() != p.Type || owner.Obj().Parent() != p.Type.Scope() || len(selected.Body.List) != 3 || resolve == nil {
		return nil
	}
	ctor, _ := p.Info.Defs[selected.Name].(*types.Func)
	resolver, _ := p.Info.Defs[resolve.Name].(*types.Func)
	if ctor == nil || resolver == nil || ctor == resolver || ctor.Pkg() != p.Type || resolver.Pkg() != p.Type {
		return nil
	}
	sig, _ := ctor.Type().(*types.Signature)
	stringsType := types.NewSlice(types.Typ[types.String])
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), stringsType) {
		return nil
	}
	q := &nativeModulePathSource{pkg: p, newDecl: selected, resolver: resolve, loader: owner,
		fn: map[*ast.CallExpr]*types.Func{}}
	if !nativeModulePathCheckResolver(q) {
		return nil
	}
	paths := sig.Params().At(0)
	init := nativeCLIProcessShort(selected.Body.List[0], 1)
	if init == nil {
		return nil
	}
	ps := nativeInputDef(p, init.Lhs[0])
	q.makeList, _ = ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	if ps == nil || !types.Identical(ps.Type(), stringsType) || q.makeList == nil || q.makeList.Ellipsis.IsValid() ||
		len(q.makeList.Args) != 3 || !nativeCLIProcessBuiltin(p, q.makeList.Fun, "make") ||
		!p.Info.Types[q.makeList.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(q.makeList.Args[0]), stringsType) {
		return nil
	}
	zero := p.Info.Types[q.makeList.Args[1]].Value
	length, _ := ast.Unparen(q.makeList.Args[2]).(*ast.CallExpr)
	if zero == nil || zero.Kind() != constant.Int || constant.Sign(zero) != 0 || length == nil ||
		length.Ellipsis.IsValid() || len(length.Args) != 1 || !nativeCLIProcessBuiltin(p, length.Fun, "len") ||
		nativeInputUse(p, length.Args[0]) != paths {
		return nil
	}
	r, _ := selected.Body.List[1].(*ast.RangeStmt)
	if r == nil || len(r.Body.List) != 1 || r.Tok != token.DEFINE || nativeInputUse(p, r.X) != paths {
		return nil
	}
	ignore := nativeInputIdent(r.Key)
	path := nativeInputDef(p, r.Value)
	body, _ := r.Body.List[0].(*ast.IfStmt)
	if ignore == nil || ignore.Name != "_" || path == nil || body == nil || body.Else != nil || len(body.Body.List) != 1 ||
		!nativeModulePathNonEmpty(p, body.Cond, path) {
		return nil
	}
	q.setup, _ = ast.Unparen(nativeModulePathStore(p, body.Init, path)).(*ast.CallExpr)
	q.addPath, _ = ast.Unparen(nativeModulePathStore(p, body.Body.List[0], ps)).(*ast.CallExpr)
	if q.setup == nil || q.setup.Ellipsis.IsValid() || len(q.setup.Args) != 2 ||
		nativeCLIPositionalIdentFunc(p.Info, q.setup.Fun) != resolver ||
		nativeInputUse(p, q.setup.Args[0]) != path || !nativeEnvironStringConstant(p, q.setup.Args[1], "") ||
		q.addPath == nil || q.addPath.Ellipsis.IsValid() || len(q.addPath.Args) != 2 ||
		!nativeCLIProcessBuiltin(p, q.addPath.Fun, "append") ||
		nativeInputUse(p, q.addPath.Args[0]) != ps || nativeInputUse(p, q.addPath.Args[1]) != path {
		return nil
	}
	rv, _ := ast.Unparen(nativeCLIProcessPlainReturn(selected.Body.List[2])).(*ast.UnaryExpr)
	st, _ := owner.Underlying().(*types.Struct)
	if rv == nil || rv.Op != token.AND || st == nil || st.NumFields() != 1 ||
		!types.Identical(st.Field(0).Type(), stringsType) ||
		!types.Identical(p.Info.TypeOf(rv), types.NewPointer(owner)) {
		return nil
	}
	rec, _ := ast.Unparen(rv.X).(*ast.CompositeLit)
	if rec == nil || len(rec.Elts) != 1 || nativeInputUse(p, rec.Elts[0]) != ps {
		return nil
	}
	return q
}

func nativeModulePathNonEmpty(p *Package, x ast.Expr, v *types.Var) bool {
	b := terminalBinary(x, token.NEQ)
	return b != nil && nativeInputUse(p, b.X) == v && nativeEnvironStringConstant(p, b.Y, "")
}

func nativeModulePathStore(p *Package, stmt ast.Stmt, to *types.Var) ast.Expr {
	s, _ := stmt.(*ast.AssignStmt)
	if s == nil || s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 ||
		nativeInputUse(p, s.Lhs[0]) != to {
		return nil
	}
	return s.Rhs[0]
}

// The real provider must issue all three OS-backed operations on the same
// actual process. In particular, no assumption that HOME exists, /proc
// succeeds or an executable path has no symlinks may take their place.
type nativeModulePathAuthorities struct {
	lexical, prefix, process func(*Package, *ast.CallExpr, *types.Func) bool
	loader func(*Package, *ast.FuncDecl, *types.Named) bool
}

func (q *nativeModulePathSource) applies(c *Compiler, start *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	a nativeModulePathAuthorities,
) bool {
	if q == nil || c == nil || start == nil || start.stockTestOnly || c.closedPackageInit != start ||
		io == nil || io.init != start || io.prepare == nil || io.prepare.compiler != c ||
		io.process == nil || io.process.argv == nil || io.process.io == nil || c.borrowedProcessIO != io.process.io ||
		c.processInput == nil || c.processInput != io.process.argv.input ||
		c.pkgs[q.pkg.ImportPath] != q.pkg || a.lexical == nil || a.prefix == nil || a.process == nil || a.loader == nil ||
		!a.loader(q.pkg, q.newDecl, q.loader) {
		return false
	}
	checked := false
	for _, unit := range start.units {
		if unit.pkg == q.pkg {
			checked = true
		}
	}
	if !checked {
		return false
	}
	for _, n := range []*ast.CallExpr{q.absolute, q.joinHome, q.joinOrigin, q.joinRelative, q.executableDir} {
		if q.fn[n] == nil || !a.lexical(q.pkg, n, q.fn[n]) {
			return false
		}
	}
	for _, n := range []*ast.CallExpr{q.prefixHome, q.prefixOrigin} {
		if q.fn[n] == nil || !a.prefix(q.pkg, n, q.fn[n]) {
			return false
		}
	}
	for _, n := range []*ast.CallExpr{q.home, q.executable, q.symlinks} {
		if q.fn[n] == nil || !a.process(q.pkg, n, q.fn[n]) {
			return false
		}
	}
	return true
}
