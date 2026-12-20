package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// State is local to one conversion. Active formal arguments reject cycles;
// completed formal arguments reuse their proof across shared helper edges.
type byteCapacityReadonlyProof struct {
	active    map[*types.Var]bool
	completed map[*types.Var]bool
}

func newByteCapacityReadonlyProof() *byteCapacityReadonlyProof {
	return &byteCapacityReadonlyProof{
		active:    make(map[*types.Var]bool),
		completed: make(map[*types.Var]bool),
	}
}

func (c *Compiler) byteCapacityReadOnlyConversion(p *Package, conv *ast.CallExpr, parents []ast.Node) bool {
	// At the outer call site a fresh conversion must be an actual operand.
	for i:=len(parents)-1;i>=0;i-- {
		if _,ok:=parents[i].(*ast.ParenExpr); ok {continue}
		n,_:=parents[i].(*ast.CallExpr)
		return c.byteCapacityReadonlyArgument(p,conv,n,newByteCapacityReadonlyProof())
	}
	return false
}

func (c *Compiler) byteCapacityReadonlyArgument(p *Package, x ast.Expr, n *ast.CallExpr, proof *byteCapacityReadonlyProof) bool {
	if n==nil || n.Ellipsis.IsValid() {return false}
	pos:=-1
	for j,a:=range n.Args {if ast.Unparen(a)==ast.Unparen(x) {pos=j;break}}
	if pos<0 {return false}
	var fn *types.Func
	switch f:=ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		switch v:=p.Info.ObjectOf(f).(type) {
		case *types.Builtin: return v==types.Universe.Lookup("len") && len(n.Args)==1 && goBytes(p.Info.TypeOf(x))
		case *types.Func: fn=v
		}
	case *ast.SelectorExpr:
		if p.Info.Selections[f]!=nil {return false}
		fn,_=p.Info.ObjectOf(f.Sel).(*types.Func)
	}
	if p.Info.Types[n.Fun].IsType() {return len(n.Args)==1 && goStr(p.Info.TypeOf(n))}
	if fn==nil || fn.Pkg()==nil {return false}
	q:=c.pkgs[fn.Pkg().Path()]
	if q==nil || q.Type!=fn.Pkg() {return false}
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()!=nil || sig.Variadic() || sig.TypeParams().Len()!=0 || pos>=sig.Params().Len() {return false}
	formal:=sig.Params().At(pos)
	if !goBytes(formal.Type()) || proof.active[formal] {return false}
	if result, ok := proof.completed[formal]; ok {return result}
	d:=(Emitter{c:c,p:q}).localBody(fn)
	if d==nil {
		proof.completed[formal] = false
		return false
	}
	proof.active[formal]=true
	defer delete(proof.active,formal)
	parents:=parentNodes(d.Body)
	valid:=true
	ast.Inspect(d.Body,func(node ast.Node)bool{
		if !valid {return false}
		switch v:=node.(type) {
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:
			valid=false
		case *ast.UnaryExpr:
			if v.Op==token.ARROW {valid=false}
		case *ast.Ident:
			if q.Info.Uses[v]!=formal {return true}
			path:=outerRuneRowExpr(v,parents)
			// A low-only view defaults its high bound to len, so it never
			// reads spare capacity. Follow that view to its checked sink.
			for {
				s,ok:=parents[path].(*ast.SliceExpr)
				if !ok || s.X!=path || s.Slice3 || s.High!=nil {break}
				path=outerRuneRowExpr(s,parents)
			}
			switch use:=parents[path].(type) {
			case *ast.RangeStmt:
				valid=use.X==path
			case *ast.IndexExpr:
				valid=use.X==path && byteFormalIndexRead(use,parents)
			case *ast.CallExpr:
				valid=c.byteCapacityReadonlyArgument(q,path,use,proof)
			default:
				valid=false
			}
		}
		return valid
	})
	proof.completed[formal] = valid
	return valid
}
