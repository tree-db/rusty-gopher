package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Capacity only varies across representations before the full slice
// expression. Verify that the callee's first statement overwrites the
// incoming header with exactly p[:len(p):len(p)] before any other use.
func (c *Compiler) byteCapacityClampedAtEntry(p *Package, conv *ast.CallExpr, parents []ast.Node) bool {
	var call *ast.CallExpr
	for i:=len(parents)-1;i>=0;i-- {
		if _,ok:=parents[i].(*ast.ParenExpr); ok {continue}
		call,_=parents[i].(*ast.CallExpr)
		break
	}
	if call==nil || call.Ellipsis.IsValid() {return false}
	pos:=-1
	for i,x:=range call.Args {if ast.Unparen(x)==conv {pos=i;break}}
	if pos<0 {return false}
	var fn *types.Func
	switch x:=ast.Unparen(call.Fun).(type) {
	case *ast.Ident: fn,_=p.Info.ObjectOf(x).(*types.Func)
	case *ast.SelectorExpr:
		if p.Info.Selections[x]!=nil {return false}
		fn,_=p.Info.ObjectOf(x.Sel).(*types.Func)
	}
	if fn==nil || fn.Pkg()==nil {return false}
	q:=c.pkgs[fn.Pkg().Path()]
	if q==nil || q.Type!=fn.Pkg() {return false}
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()!=nil || sig.Variadic() || sig.TypeParams().Len()!=0 || pos>=sig.Params().Len() {return false}
	formal:=sig.Params().At(pos)
	if !goBytes(formal.Type()) {return false}
	d:=(Emitter{c:c,p:q}).localBody(fn)
	if d==nil || len(d.Body.List)==0 {return false}
	a,ok:=d.Body.List[0].(*ast.AssignStmt)
	if !ok || a.Tok!=token.ASSIGN || len(a.Lhs)!=1 || len(a.Rhs)!=1 {return false}
	same:=func(x ast.Expr) bool {
		id,ok:=ast.Unparen(x).(*ast.Ident)
		return ok && q.Info.ObjectOf(id)==formal
	}
	sl,ok:=ast.Unparen(a.Rhs[0]).(*ast.SliceExpr)
	if !ok || !same(a.Lhs[0]) || !same(sl.X) || sl.Low!=nil || !sl.Slice3 {return false}
	length:=func(x ast.Expr) bool {
		op,ok:=ast.Unparen(x).(*ast.CallExpr)
		if !ok || op.Ellipsis.IsValid() || len(op.Args)!=1 || !same(op.Args[0]) {return false}
		id,ok:=ast.Unparen(op.Fun).(*ast.Ident)
		return ok && q.Info.ObjectOf(id)==types.Universe.Lookup("len")
	}
	return length(sl.High)&&length(sl.Max)
}
