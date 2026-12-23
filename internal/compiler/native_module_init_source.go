package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The actual default loader probes only paths whose Base is ".jq".
// Successful module reads and parse results are not substitutable for
// the normal Code input or for LoadJSONWithMeta's separate decoder.
type nativeModuleInitSource struct {
	path *nativeModulePathSource
	decl *ast.FuncDecl
	loop *ast.RangeStmt
	base, stat, notExist, isDir, read, parse, dir *ast.CallExpr
	statSet, readSet, parseSet *ast.AssignStmt
	statGuard, dirGuard, readGuard, parseGuard *ast.IfStmt
	readText [2]*ast.CallExpr
	wrapped *ast.UnaryExpr
	fn map[*ast.CallExpr]*types.Func
	status, output *types.Var
}

func nativeModuleInitReturn(p *Package, s ast.Stmt, firstNil bool, second types.Object) *ast.ReturnStmt {
	r, _ := s.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 2 || (firstNil && !nativeCLIProcessBuiltin(p, r.Results[0], "nil")) ||
		p.Info.Uses[nativeInputIdent(r.Results[1])] != second {
		return nil
	}
	return r
}

func nativeModuleInitGuard(p *Package, s ast.Stmt, e *types.Var) *ast.IfStmt {
	r, _ := s.(*ast.IfStmt)
	if r == nil || r.Init != nil || r.Else != nil || !nativeCLIProcessNotNil(p, r.Cond, e) {
		return nil
	}
	return r
}

func nativeModuleInitText(p *Package, x ast.Expr, data *types.Var) *ast.CallExpr {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 || !p.Info.Types[c.Fun].IsType() ||
		!nativeCLIProcessBuiltin(p, c.Fun, "string") || !nativeModulePathAnyString(p.Info.TypeOf(c)) ||
		nativeInputUse(p, c.Args[0]) != data {
		return nil
	}
	return c
}

func (q *nativeModuleInitSource) external(x ast.Expr, path, name string, n int) *ast.CallExpr {
	c, f := nativeModulePathCall(q.path.pkg, x, path, name, n)
	if c != nil {
		q.fn[c] = f
	}
	return c
}

func prepareNativeModuleInitSource(path *nativeModulePathSource, d *ast.FuncDecl, parse *types.Func,
	parseError *types.Named,
) *nativeModuleInitSource {
	if path == nil || path.pkg == nil || path.loader == nil || d == nil || d.Body == nil ||
		parse == nil || parse.Pkg() != path.pkg.Type || parse.Parent() != path.pkg.Type.Scope() ||
		parseError == nil || parseError.Obj().Pkg() != path.pkg.Type || len(d.Body.List) != 3 {
		return nil
	}
	const filepath, os = "path/filepath", "os"
	p := path.pkg
	sig, recv := nativeInputOwner(p, d)
	if sig == nil || recv == nil || !types.Identical(recv.Type(), types.NewPointer(path.loader)) ||
		sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 2 ||
		!nativeCLIProcessError(sig.Results().At(1).Type()) {
		return nil
	}
	queryList, _ := sig.Results().At(0).Type().(*types.Slice)
	ps, _ := parse.Type().(*types.Signature)
	if queryList == nil || ps == nil || ps.Recv() != nil || ps.Variadic() || ps.Params().Len() != 2 ||
		ps.Results().Len() != 2 || !nativeModulePathAnyString(ps.Params().At(0).Type()) ||
		!nativeModulePathAnyString(ps.Params().At(1).Type()) ||
		!types.Identical(ps.Results().At(0).Type(), queryList.Elem()) ||
		!nativeCLIProcessError(ps.Results().At(1).Type()) {
		return nil
	}
	zero := nativeCLIPositionalZeroVar(p.Info, d.Body.List[0])
	rng, _ := d.Body.List[1].(*ast.RangeStmt)
	returned := nativeModuleInitReturn(p, d.Body.List[2], false, types.Universe.Lookup("nil"))
	if zero == nil || !types.Identical(zero.Type(), queryList) || rng == nil || rng.Tok != token.DEFINE ||
		len(rng.Body.List) != 9 || returned == nil || nativeInputUse(p, returned.Results[0]) != zero {
		return nil
	}
	holder, _ := path.loader.Underlying().(*types.Struct)
	blank := nativeInputIdent(rng.Key)
	pathVar := nativeInputDef(p, rng.Value)
	if holder == nil || holder.NumFields() != 1 || blank == nil || blank.Name != "_" ||
		pathVar == nil || !nativeModulePathAnyString(pathVar.Type()) ||
		!nativeCLIProcessField(p, rng.X, recv, holder.Field(0)) {
		return nil
	}
	q := &nativeModuleInitSource{path: path, decl: d, loop: rng, output: zero, fn: map[*ast.CallExpr]*types.Func{}}
	t := rng.Body.List
	checkBase, _ := t[0].(*ast.IfStmt)
	if checkBase == nil || checkBase.Init != nil || checkBase.Else != nil || len(checkBase.Body.List) != 1 ||
		!nativeCLIProcessSimpleBranch(checkBase.Body.List[0], token.CONTINUE) {
		return nil
	}
	base := terminalBinary(checkBase.Cond, token.NEQ)
	if base == nil || !nativeEnvironStringConstant(p, base.Y, ".jq") {
		return nil
	}
	q.base = q.external(base.X, filepath, "Base", 1)
	q.statSet = nativeCLIProcessShort(t[1], 2)
	if q.base == nil || nativeInputUse(p, q.base.Args[0]) != pathVar || q.statSet == nil {
		return nil
	}
	q.stat = q.external(q.statSet.Rhs[0], os, "Stat", 1)
	fi := nativeInputDef(p, q.statSet.Lhs[0])
	q.status = nativeInputDef(p, q.statSet.Lhs[1])
	q.statGuard = nativeModuleInitGuard(p, t[2], q.status)
	if q.stat == nil || nativeInputUse(p, q.stat.Args[0]) != pathVar || fi == nil || q.status == nil ||
		!nativeCLIProcessError(q.status.Type()) || q.statGuard == nil || len(q.statGuard.Body.List) != 2 {
		return nil
	}
	missing, _ := q.statGuard.Body.List[0].(*ast.IfStmt)
	if missing == nil || missing.Init != nil || missing.Else != nil || len(missing.Body.List) != 1 ||
		!nativeCLIProcessSimpleBranch(missing.Body.List[0], token.CONTINUE) ||
		nativeModuleInitReturn(p, q.statGuard.Body.List[1], true, q.status) == nil {
		return nil
	}
	q.notExist = q.external(missing.Cond, os, "IsNotExist", 1)
	if q.notExist == nil || nativeInputUse(p, q.notExist.Args[0]) != q.status {
		return nil
	}
	q.dirGuard, _ = t[3].(*ast.IfStmt)
	isDir := types.NewMethodSet(fi.Type()).Lookup(nil, "IsDir")
	if q.dirGuard == nil || q.dirGuard.Init != nil || q.dirGuard.Else != nil || len(q.dirGuard.Body.List) != 1 ||
		isDir == nil || !nativeCLIProcessSimpleBranch(q.dirGuard.Body.List[0], token.CONTINUE) {
		return nil
	}
	fn, _ := isDir.Obj().(*types.Func)
	q.isDir = nativeCLIProcessMethod(p, q.dirGuard.Cond, fi, fn, 0)
	if q.isDir == nil || q.isDir.Ellipsis.IsValid() {
		return nil
	}
	q.fn[q.isDir] = fn

	// The second short declaration reuses the exact prior error slot,
	// and only the new byte result and its two string conversions survive.
	q.readSet = nativeCLIProcessShort(t[4], 2)
	q.readGuard = nativeModuleInitGuard(p, t[5], q.status)
	if q.readSet == nil || q.readGuard == nil || len(q.readGuard.Body.List) != 1 ||
		nativeModuleInitReturn(p, q.readGuard.Body.List[0], true, q.status) == nil ||
		nativeInputUse(p, q.readSet.Lhs[1]) != q.status {
		return nil
	}
	data := nativeInputDef(p, q.readSet.Lhs[0])
	q.read = q.external(q.readSet.Rhs[0], os, "ReadFile", 1)
	if q.read == nil || nativeInputUse(p, q.read.Args[0]) != pathVar || data == nil ||
		!nativeCLIProcessBytes(data.Type()) || !nativeReadFileSignature(q.fn[q.read].Type()) {
		return nil
	}
	q.parseSet = nativeCLIProcessShort(t[6], 2)
	q.parseGuard = nativeModuleInitGuard(p, t[7], q.status)
	if q.parseSet == nil || nativeInputUse(p, q.parseSet.Lhs[1]) != q.status ||
		q.parseGuard == nil || len(q.parseGuard.Body.List) != 1 {
		return nil
	}
	parsed := nativeInputDef(p, q.parseSet.Lhs[0])
	q.parse, _ = ast.Unparen(q.parseSet.Rhs[0]).(*ast.CallExpr)
	if parsed == nil || !types.Identical(parsed.Type(), queryList.Elem()) || q.parse == nil ||
		q.parse.Ellipsis.IsValid() || len(q.parse.Args) != 2 ||
		nativeCLIPositionalIdentFunc(p.Info, q.parse.Fun) != parse {
		return nil
	}
	q.fn[q.parse] = parse
	q.readText[0] = nativeModuleInitText(p, q.parse.Args[0], data)
	q.dir = q.external(q.parse.Args[1], filepath, "Dir", 1)
	if q.readText[0] == nil || q.dir == nil || nativeInputUse(p, q.dir.Args[0]) != pathVar {
		return nil
	}
	ret, _ := q.parseGuard.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 || !nativeCLIProcessBuiltin(p, ret.Results[0], "nil") {
		return nil
	}
	q.wrapped, _ = ast.Unparen(ret.Results[1]).(*ast.UnaryExpr)
	if q.wrapped == nil || q.wrapped.Op != token.AND ||
		!types.Identical(p.Info.TypeOf(q.wrapped), types.NewPointer(parseError)) {
		return nil
	}
	lit, _ := ast.Unparen(q.wrapped.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 3 || nativeInputUse(p, lit.Elts[0]) != pathVar ||
		nativeInputUse(p, lit.Elts[2]) != q.status {
		return nil
	}
	q.readText[1] = nativeModuleInitText(p, lit.Elts[1], data)
	app, _ := ast.Unparen(nativeModulePathStore(p, t[8], zero)).(*ast.CallExpr)
	if q.readText[1] == nil || app == nil || app.Ellipsis.IsValid() || len(app.Args) != 2 ||
		!nativeCLIProcessBuiltin(p, app.Fun, "append") || nativeInputUse(p, app.Args[0]) != zero ||
		nativeInputUse(p, app.Args[1]) != parsed {
		return nil
	}
	return q
}

type nativeModuleInitAuthorities struct {
	lexical, stat, notExist, isDir, read, parse func(*Package, *ast.CallExpr, *types.Func) bool
	materializeText func(*Package, *ast.AssignStmt, *ast.CallExpr, [2]*ast.CallExpr) bool
	parseError func(*Package, *ast.UnaryExpr) bool
}

func (q *nativeModuleInitSource) ready(c *Compiler, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, a nativeModuleInitAuthorities,
) bool {
	if q == nil || q.path == nil || c == nil || init == nil || io == nil || io.init != init ||
		io.prepare == nil || io.prepare.compiler != c || c.closedPackageInit != init ||
		io.process == nil || io.process.io == nil || c.borrowedProcessIO != io.process.io ||
		io.decoder == nil || c.liveLogicalInput != io.decoder ||
		a.lexical == nil || a.stat == nil || a.notExist == nil || a.isDir == nil || a.read == nil || a.parse == nil ||
		a.materializeText == nil || a.parseError == nil {
		return false
	}
	p := q.path.pkg
	return a.lexical(p, q.base, q.fn[q.base]) && a.lexical(p, q.dir, q.fn[q.dir]) &&
		a.stat(p, q.stat, q.fn[q.stat]) && a.notExist(p, q.notExist, q.fn[q.notExist]) && a.isDir(p, q.isDir, q.fn[q.isDir]) &&
		a.read(p, q.read, q.fn[q.read]) && a.parse(p, q.parse, q.fn[q.parse]) &&
		a.materializeText(p, q.readSet, q.read, q.readText) && a.parseError(p, q.wrapped)
}
