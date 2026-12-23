package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The code-module read is distinct from the decoder's file owner. Only
// the two original string conversions may see the successful ReadFile
// buffer. It may be represented directly as an owned Go byte string.
type nativeModuleCodeSource struct {
	lookup *nativeModuleLookupSource
	decl *ast.FuncDecl
	method *types.Func
	read, parse, dir *ast.CallExpr
	readFn, parseFn, dirFn *types.Func
	readSet *ast.AssignStmt
	readGuard *ast.IfStmt
	wrapped *ast.UnaryExpr
	texts [2]*ast.CallExpr
	path, bytes, status *types.Var
}

func prepareNativeModuleCodeSource(lookup *nativeModuleLookupSource, d *ast.FuncDecl, parse *types.Func,
	parseError *types.Named,
) *nativeModuleCodeSource {
	if lookup == nil || lookup.path == nil || d == nil || d.Body == nil || len(d.Body.List) != 7 ||
		parse == nil || parseError == nil {
		return nil
	}
	p := lookup.path.pkg
	method, _ := p.Info.Defs[d.Name].(*types.Func)
	sig, recv := nativeInputOwner(p, d)
	ps, _ := parse.Type().(*types.Signature)
	if method == nil || method.Pkg() != p.Type || recv == nil || !nativeModuleLookupParams(sig, 1) ||
		sig.Results().Len() != 2 || !nativeCLIProcessError(sig.Results().At(1).Type()) ||
		parse.Pkg() != p.Type || parse.Parent() != p.Type.Scope() || ps == nil || ps.Recv() != nil || ps.Variadic() ||
		ps.Params().Len() != 2 || !nativeModulePathAnyString(ps.Params().At(0).Type()) ||
		!nativeModulePathAnyString(ps.Params().At(1).Type()) || ps.Results().Len() != 2 ||
		!types.Identical(ps.Results().At(0).Type(), sig.Results().At(0).Type()) ||
		!nativeCLIProcessError(ps.Results().At(1).Type()) || parseError.Obj().Pkg() != p.Type {
		return nil
	}
	edge := nativeModuleLookupCaller(p, d, lookup.path.loader, lookup.fn, ".jq")
	if edge == nil || edge.call != lookup.code {
		return nil
	}
	q := &nativeModuleCodeSource{lookup: lookup, decl: d, method: method, parseFn: parse, path: edge.path, status: edge.err}
	t := d.Body.List
	q.readSet = nativeCLIProcessShort(t[2], 2)
	q.readGuard = nativeModuleInitGuard(p, t[3], q.status)
	if q.readSet == nil || q.readGuard == nil || len(q.readGuard.Body.List) != 1 ||
		nativeModuleInitReturn(p, q.readGuard.Body.List[0], true, q.status) == nil ||
		nativeInputUse(p, q.readSet.Lhs[1]) != q.status {
		return nil
	}
	q.bytes = nativeInputDef(p, q.readSet.Lhs[0])
	q.read, q.readFn = nativeModulePathCall(p, q.readSet.Rhs[0], "os", "ReadFile", 1)
	if q.bytes == nil || !nativeCLIProcessBytes(q.bytes.Type()) || q.read == nil ||
		!nativeReadFileSignature(q.readFn.Type()) || nativeInputUse(p, q.read.Args[0]) != q.path {
		return nil
	}
	parseSet := nativeCLIProcessShort(t[4], 2)
	parseGuard := nativeModuleInitGuard(p, t[5], q.status)
	if parseSet == nil || nativeInputUse(p, parseSet.Lhs[1]) != q.status ||
		parseGuard == nil || len(parseGuard.Body.List) != 1 {
		return nil
	}
	result := nativeInputDef(p, parseSet.Lhs[0])
	q.parse, _ = ast.Unparen(parseSet.Rhs[0]).(*ast.CallExpr)
	if result == nil || !types.Identical(result.Type(), sig.Results().At(0).Type()) ||
		q.parse == nil || q.parse.Ellipsis.IsValid() || len(q.parse.Args) != 2 ||
		nativeCLIPositionalIdentFunc(p.Info, q.parse.Fun) != parse {
		return nil
	}
	q.texts[0] = nativeModuleInitText(p, q.parse.Args[0], q.bytes)
	q.dir, q.dirFn = nativeModulePathCall(p, q.parse.Args[1], "path/filepath", "Dir", 1)
	if q.texts[0] == nil || q.dir == nil || nativeInputUse(p, q.dir.Args[0]) != q.path {
		return nil
	}
	ret, _ := parseGuard.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 || !nativeCLIProcessBuiltin(p, ret.Results[0], "nil") {
		return nil
	}
	q.wrapped, _ = ast.Unparen(ret.Results[1]).(*ast.UnaryExpr)
	if q.wrapped == nil || q.wrapped.Op != token.AND ||
		!types.Identical(p.Info.TypeOf(q.wrapped), types.NewPointer(parseError)) {
		return nil
	}
	lit, _ := ast.Unparen(q.wrapped.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 3 || nativeInputUse(p, lit.Elts[0]) != q.path ||
		nativeInputUse(p, lit.Elts[2]) != q.status {
		return nil
	}
	q.texts[1] = nativeModuleInitText(p, lit.Elts[1], q.bytes)
	returned := nativeModuleInitReturn(p, t[6], false, types.Universe.Lookup("nil"))
	if q.texts[1] == nil || returned == nil || nativeInputUse(p, returned.Results[0]) != result {
		return nil
	}
	return q
}

// A source identity only. E receives it through the installed file inputs,
// never as a certificate that its nominal factory is emitted.
func (q *nativeModuleCodeSource) ownsFileParse(p *Package, method *types.Func, call *ast.CallExpr,
	path, bytes, status *types.Var, literal *ast.UnaryExpr,
) bool {
	return q != nil && q.lookup.path.pkg == p && q.method == method && q.parse == call &&
		q.path == path && q.bytes == bytes && q.status == status && q.wrapped == literal
}
