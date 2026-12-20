package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Recognize the exact pure local RuneCountInString operation. A same-named
// function is insufficient: the typed body must just count string range steps.
func (e Emitter) emitBorrowedRuneCount(n *ast.CallExpr) string {
	if len(n.Args) != 1 || n.Ellipsis.IsValid() || !e.production() || e.genericName != "" {
		return ""
	}
	id, ok := ast.Unparen(n.Fun).(*ast.Ident)
	if !ok || id.Name != "RuneCountInString" {
		return ""
	}
	info := e.p.Info
	fn, ok := info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() != e.p.Type || fn != e.p.Type.Scope().Lookup(id.Name) {
		return ""
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return ""
	}
	cv, ok := ast.Unparen(n.Args[0]).(*ast.CallExpr)
	if !ok {
		return ""
	}
	b := byteSnapshotInput(e.p, cv)
	if b == nil || !types.Identical(info.TypeOf(cv), types.Typ[types.String]) ||
		!types.Identical(info.TypeOf(b), types.NewSlice(types.Typ[types.Byte])) {
		return ""
	}
	param, result := sig.Params().At(0), sig.Results().At(0)
	uses := func(x ast.Expr, obj types.Object) bool {
		id, ok := x.(*ast.Ident)
		return ok && info.Uses[id] == obj
	}
	for _, f := range e.p.Files {
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || info.Defs[d.Name] != fn || d.Body == nil || len(d.Body.List) != 2 {
				continue
			}
			loop, ok := d.Body.List[0].(*ast.RangeStmt)
			if !ok || loop.Key != nil || loop.Value != nil || !uses(loop.X, param) ||
				len(loop.Body.List) != 1 {
				return ""
			}
			inc, ok := loop.Body.List[0].(*ast.IncDecStmt)
			ret, hasReturn := d.Body.List[1].(*ast.ReturnStmt)
			if !ok || inc.Tok != token.INC || !uses(inc.X, result) ||
				!hasReturn || len(ret.Results) != 1 || !uses(ret.Results[0], result) {
				return ""
			}
			e.c.usesStd, e.c.usesSlice = true, true
			e.c.stringScans |= stringBorrowedRuneCount
			// eval computes the original view (including bounds) once, before
			// acquiring a borrow. The borrow ends with this scalar result.
			return "(" + e.eval(b, nil) + ").with_values(crate::go_std::bytes_rune_count)"
		}
	}
	return ""
}

const borrowedRuneCountRuntime = `
pub(crate) fn bytes_rune_count(bytes: &[u8]) -> i64 {
    let mut count = 0i64;
    let mut i = 0;
    while i < bytes.len() {
        i += crate::go_string::raw_rune(&bytes[i..]).1;
        count += 1;
    }
    count
}
`
