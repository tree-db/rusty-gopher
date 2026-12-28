package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// A counted prefix loop owns one checked local integer index. The
// only bound is the independently checked minimum of the two immutable
// byte descriptors. Conditions may compare exactly two sampled bytes;
// the taken arms return a checked scalar constant, otherwise the
// ordinary control flow advances once. No address, capture, mutation,
// nested loop, arbitrary exit, or unchecked index is supported.
type typedIRScalarStockCountedSource struct{
    node *ast.ForStmt
    init *ast.AssignStmt
    cond *ast.BinaryExpr
    post *ast.IncDecStmt
    index *types.Var
    reads map[*ast.IndexExpr]*types.Var
}
func typedIRScalarStockCountedCandidate(info *types.Info,body *ast.BlockStmt,a *typedIRScalarStockAffineSource)*typedIRScalarStockCountedSource{
    if info==nil||body==nil||a==nil{return nil}
    var loop *ast.ForStmt
    for _,stmt:=range body.List{if f,ok:=stmt.(*ast.ForStmt);ok{if loop!=nil{return nil};loop=f}}
    if loop==nil||loop.Body==nil||len(loop.Body.List)==0{return nil}
    initial,ok:=loop.Init.(*ast.AssignStmt)
    if !ok||initial.Tok!=token.DEFINE||len(initial.Lhs)!=1||len(initial.Rhs)!=1{return nil}
    lhs,ok:=initial.Lhs[0].(*ast.Ident);if !ok||lhs.Name=="_"{return nil}
    obj,ok:=info.Defs[lhs].(*types.Var)
    if !ok||!types.Identical(obj.Type(),types.Typ[types.Int])||obj==a.min{return nil}
    if v,ok:=typedIRScalarStockAffineLiteral(info,initial.Rhs[0]);!ok||v!=0{return nil}
    used:=func(expr ast.Expr)*types.Var{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil};v,_:=info.Uses[id].(*types.Var);return v
    }
    cond,ok:=ast.Unparen(loop.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.LSS||used(cond.X)!=obj||used(cond.Y)!=a.min{return nil}
    post,ok:=loop.Post.(*ast.IncDecStmt)
    if !ok||post.Tok!=token.INC||used(post.X)!=obj{return nil}
    out:=&typedIRScalarStockCountedSource{node:loop,init:initial,cond:cond,post:post,index:obj,reads:map[*ast.IndexExpr]*types.Var{}}
    expectedUses:=map[*ast.Ident]bool{}
    expect:=func(x ast.Expr){expectedUses[ast.Unparen(x).(*ast.Ident)]=true}
    expect(cond.X);expect(post.X)
    read:=func(raw ast.Expr)(*types.Var,bool){
        x,ok:=ast.Unparen(raw).(*ast.IndexExpr)
        if !ok||used(x.Index)!=obj||!types.Identical(info.TypeOf(x),types.Typ[types.Uint8])||len(out.reads)>=32{return nil,false}
        base:=used(x.X)
        if base==nil||base!=a.bases[0]&&base!=a.bases[1]{return nil,false}
        if out.reads[x]!=nil{return nil,false}
        out.reads[x]=base;expect(x.Index);return base,true
    }
    var walk func([]ast.Stmt,bool,int)bool
    walk=func(list []ast.Stmt,returning bool,depth int)bool{
        if len(list)==0||depth>8{return false}
        for i,n:=range list{
            switch x:=n.(type){
            case *ast.IfStmt:
                if x.Init!=nil||x.Else!=nil||x.Body==nil||returning&&i==len(list)-1{return false}
                pred,ok:=ast.Unparen(x.Cond).(*ast.BinaryExpr)
                if !ok{return false}
                switch pred.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return false}
                l,ok:=read(pred.X);r,ok2:=read(pred.Y)
                if !ok||!ok2||l==r||!walk(x.Body.List,true,depth+1){return false}
            case *ast.ReturnStmt:
                if !returning||i!=len(list)-1||len(x.Results)!=1{return false}
                tv,ok:=info.Types[ast.Unparen(x.Results[0])]
                if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(tv.Type,types.Typ[types.Int]){return false}
            default:return false
            }
        }
        return true
    }
    if !walk(loop.Body.List,false,0)||len(out.reads)<2{return nil}
    // No second loop or additional use of the induction variable may
    // exist anywhere in the checked root, including an address/write.
    valid:=true;seen:=map[*ast.Ident]bool{}
    ast.Inspect(body,func(n ast.Node)bool{
        if !valid{return false}
        if f,ok:=n.(*ast.ForStmt);ok&&f!=loop{valid=false;return false}
        if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==obj{
            if !expectedUses[id]||seen[id]{valid=false;return false};seen[id]=true
        }
        return valid
    })
    if !valid||len(seen)!=len(expectedUses){return nil}
    return out
}
