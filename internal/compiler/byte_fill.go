package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A whole two-parameter leaf makes reordering explicit: the loop has no
// observable effect other than writing the same immutable byte everywhere.
// In particular no calls, aliases to header slots, deferred code, reads from
// the destination or user-defined operations are admitted.
func (e Emitter) planByteFill(f *ast.FuncDecl, s *types.Signature) *ast.RangeStmt {
	if e.test || e.genericName != "" || s.Recv() != nil || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 0 || f.Body == nil || len(f.Body.List) != 1 {
		return nil
	}
	dst, src := s.Params().At(0), s.Params().At(1)
	if !types.Identical(dst.Type(), types.NewSlice(types.Typ[types.Byte])) || !types.Identical(src.Type(), types.Typ[types.Byte]) {
		return nil
	}
	r, ok := f.Body.List[0].(*ast.RangeStmt)
	if !ok || r.Tok != token.DEFINE || r.Value != nil || len(r.Body.List) != 1 {
		return nil
	}
	match := func(x ast.Expr, o types.Object) bool {
		id, ok := x.(*ast.Ident)
		return ok && o != nil && e.p.Info.Uses[id] == o
	}
	k, ok := r.Key.(*ast.Ident)
	if !ok || k.Name == "_" || !match(r.X, dst) {
		return nil
	}
	a, ok := r.Body.List[0].(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || !match(a.Rhs[0], src) {
		return nil
	}
	ix, ok := a.Lhs[0].(*ast.IndexExpr)
	if !ok || !match(ix.X, dst) || !match(ix.Index, e.p.Info.Defs[k]) {
		return nil
	}
	return r
}
func (e Emitter) emitPlannedByteFill(n *ast.RangeStmt) (string, bool) {
	d := n.X.(*ast.Ident)
	v := n.Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.Ident)
	dst, src := name(d.Name), name(v.Name)
	if e.eval(d, nil) != "("+dst+").clone()" || e.eval(v, types.Typ[types.Byte]) != src {
		return "", false
	}
	e.c.usesByteFill = true
	return "{ " + dst + ".fill_byte(" + src + "); }\n", true
}

const byteFillRuntime = `
impl Slice<u8> {
 #[inline] pub(crate) fn fill_byte(&self, value:u8){
  if self.len==0{return}
  self.store.as_ref().unwrap().borrow_mut()[self.off..self.off+self.len].fill(value);
 }
}
`
