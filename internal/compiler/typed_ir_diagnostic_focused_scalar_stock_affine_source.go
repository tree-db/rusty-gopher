package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// This separate bounded profile relates two immutable byte descriptors
// to one canonical min-length local. It does not infer general range
// facts, admit descriptor writers, loops, full slices or panic effects.
type typedIRScalarStockAffineSource struct{
    lengths,initial *ast.AssignStmt
    choose *ast.IfStmt
    update *ast.AssignStmt
    bases,lengthVars [2]*types.Var
    min *types.Var
}
type typedIRScalarStockAffineBound struct{
    min bool
    constant int
}
type typedIRScalarStockAffineGuard struct{
    node *ast.IfStmt
    edge int
    lower int
}
type typedIRScalarStockAffineView struct{
    expr *ast.SliceExpr
    base *types.Var
    low,high typedIRScalarStockAffineBound
    tail bool
    required int
    guards []typedIRScalarStockAffineGuard
}
func typedIRScalarStockAffineCandidate(info *types.Info,body *ast.BlockStmt,formals map[*types.Var]bool)*typedIRScalarStockAffineSource{
    if info==nil||body==nil||len(formals)!=2||len(body.List)<4{return nil}
    lengths,ok:=body.List[0].(*ast.AssignStmt)
    if !ok||lengths.Tok!=token.DEFINE||len(lengths.Lhs)!=2||len(lengths.Rhs)!=2{return nil}
    initial,ok:=body.List[1].(*ast.AssignStmt)
    if !ok||initial.Tok!=token.DEFINE||len(initial.Lhs)!=1||len(initial.Rhs)!=1{return nil}
    choose,ok:=body.List[2].(*ast.IfStmt)
    if !ok||choose.Init!=nil||choose.Else!=nil||choose.Body==nil||len(choose.Body.List)!=1{return nil}
    update,ok:=choose.Body.List[0].(*ast.AssignStmt)
    if !ok||update.Tok!=token.ASSIGN||len(update.Lhs)!=1||len(update.Rhs)!=1{return nil}
    out:=&typedIRScalarStockAffineSource{lengths:lengths,initial:initial,choose:choose,update:update}
    used:=func(expr ast.Expr)*types.Var{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil};v,_:=info.Uses[id].(*types.Var);return v
    }
    declared:=func(expr ast.Expr)*types.Var{
        id,ok:=expr.(*ast.Ident);if !ok||id.Name=="_"{return nil};v,_:=info.Defs[id].(*types.Var)
        if v==nil||!types.Identical(v.Type(),types.Typ[types.Int]){return nil};return v
    }
    for i,rhs:=range lengths.Rhs{
        out.lengthVars[i]=declared(lengths.Lhs[i])
        call,ok:=ast.Unparen(rhs).(*ast.CallExpr)
        if !ok||out.lengthVars[i]==nil||len(call.Args)!=1||call.Ellipsis.IsValid()||!types.Identical(info.TypeOf(call),types.Typ[types.Int]){return nil}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        if !ok||info.Uses[id]!=types.Universe.Lookup("len"){return nil}
        out.bases[i]=used(call.Args[0])
        if out.bases[i]==nil||!formals[out.bases[i]]{return nil}
    }
    if out.bases[0]==out.bases[1]||out.lengthVars[0]==out.lengthVars[1]{return nil}
    out.min=declared(initial.Lhs[0])
    if out.min==nil||out.min==out.lengthVars[0]||out.min==out.lengthVars[1]||used(initial.Rhs[0])!=out.lengthVars[0]{return nil}
    predicate,ok:=ast.Unparen(choose.Cond).(*ast.BinaryExpr)
    if !ok||predicate.Op!=token.LSS||used(predicate.X)!=out.lengthVars[1]||used(predicate.Y)!=out.min||
        used(update.Lhs[0])!=out.min||used(update.Rhs[0])!=out.lengthVars[1]{return nil}
    // Exhaustive source writes for the three proof-bearing scalar
    // locals. The enclosing scalar grammar separately refuses all
    // address-taking, descriptor assignments, declarations and loops.
    expected:=map[ast.Expr]*types.Var{lengths.Lhs[0]:out.lengthVars[0],lengths.Lhs[1]:out.lengthVars[1],initial.Lhs[0]:out.min,update.Lhs[0]:out.min}
    seen:=map[ast.Expr]bool{};valid:=true
    ast.Inspect(body,func(n ast.Node)bool{
        a,ok:=n.(*ast.AssignStmt);if !ok{return valid}
        for _,lhs:=range a.Lhs{
            id,ok:=ast.Unparen(lhs).(*ast.Ident);if !ok{continue}
            obj,_:=info.ObjectOf(id).(*types.Var)
            if obj==out.min||obj==out.lengthVars[0]||obj==out.lengthVars[1]{
                if expected[lhs]!=obj||seen[lhs]{valid=false;return false};seen[lhs]=true
            }
        }
        return valid
    })
    if !valid||len(seen)!=len(expected){return nil};return out
}
func typedIRScalarStockAffineLiteral(info *types.Info,expr ast.Expr)(int,bool){
    if expr==nil{return 0,false}
    lit,ok:=ast.Unparen(expr).(*ast.BasicLit)
    if !ok||lit.Kind!=token.INT{return 0,false}
    tv:=info.Types[lit];if tv.Value==nil||tv.Value.Kind()!=constant.Int{return 0,false}
    v,ok:=constant.Int64Val(tv.Value);return int(v),ok&&v>=0&&v<=4096
}
func(a *typedIRScalarStockAffineSource) bound(info *types.Info,expr ast.Expr)(typedIRScalarStockAffineBound,bool){
    if k,ok:=typedIRScalarStockAffineLiteral(info,expr);ok{return typedIRScalarStockAffineBound{constant:k},true}
    if expr==nil{return typedIRScalarStockAffineBound{},false}
    minID:=func(e ast.Expr)bool{
        id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==a.min&&types.Identical(info.TypeOf(id),types.Typ[types.Int])
    }
    if minID(expr){return typedIRScalarStockAffineBound{min:true},true}
    x,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
    if !ok||x.Op!=token.SUB||!minID(x.X)||!types.Identical(info.TypeOf(x),types.Typ[types.Int]){return typedIRScalarStockAffineBound{},false}
    k,ok:=typedIRScalarStockAffineLiteral(info,x.Y);return typedIRScalarStockAffineBound{min:true,constant:-k},ok
}
func(a *typedIRScalarStockAffineSource) guard(info *types.Info,node *ast.IfStmt,edge int)(typedIRScalarStockAffineGuard,bool){
    if node==nil||node.Init!=nil||edge<0||edge>1{return typedIRScalarStockAffineGuard{},false}
    x,ok:=ast.Unparen(node.Cond).(*ast.BinaryExpr)
    if !ok{return typedIRScalarStockAffineGuard{},false}
    id,ok:=ast.Unparen(x.X).(*ast.Ident)
    if !ok||info.Uses[id]!=a.min||!types.Identical(info.TypeOf(id),types.Typ[types.Int]){return typedIRScalarStockAffineGuard{},false}
    k,ok:=typedIRScalarStockAffineLiteral(info,x.Y);if !ok{return typedIRScalarStockAffineGuard{},false}
    if edge==0{
        switch x.Op{case token.GEQ,token.EQL:case token.GTR:k++;default:return typedIRScalarStockAffineGuard{},false}
    }else{
        switch x.Op{case token.LSS:case token.LEQ:k++;default:return typedIRScalarStockAffineGuard{},false}
    }
    return typedIRScalarStockAffineGuard{node:node,edge:edge,lower:k},true
}
func typedIRScalarStockAffineAllReturn(node ast.Stmt)bool{
    switch x:=node.(type){
    case *ast.ReturnStmt:return true
    case *ast.BlockStmt:return len(x.List)!=0&&typedIRScalarStockAffineAllReturn(x.List[len(x.List)-1])
    case *ast.IfStmt:return x.Init==nil&&x.Else!=nil&&typedIRScalarStockAffineAllReturn(x.Body)&&typedIRScalarStockAffineAllReturn(x.Else)
    }
    return false
}
func(a *typedIRScalarStockAffineSource) guardsAt(info *types.Info,node ast.Node,parents map[ast.Node]ast.Node,required int)[]typedIRScalarStockAffineGuard{
    out:=[]typedIRScalarStockAffineGuard{}
    for current:=node;current!=nil;current=parents[current]{
        parent:=parents[current]
        switch x:=parent.(type){
        case *ast.IfStmt:
            edge:=-1
            if current==x.Body{edge=0}else if x.Else!=nil&&current==x.Else{edge=1}
            if row,ok:=a.guard(info,x,edge);ok&&row.lower>=required{out=append(out,row)}
        case *ast.BlockStmt:
            index:=-1
            for i,stmt:=range x.List{if current==stmt{index=i;break}}
            for i:=index-1;i>=0;i--{
                prior,ok:=x.List[i].(*ast.IfStmt)
                if !ok||prior.Else!=nil||!typedIRScalarStockAffineAllReturn(prior.Body){continue}
                if row,ok:=a.guard(info,prior,1);ok&&row.lower>=required{out=append(out,row)}
            }
        }
    }
    return out
}
func(a *typedIRScalarStockAffineSource) view(info *types.Info,arg ast.Expr,call *ast.CallExpr,width int,parents map[ast.Node]ast.Node)(*typedIRScalarStockAffineView,bool){
    if a==nil||arg==nil||call==nil{return nil,false}
    x,ok:=ast.Unparen(arg).(*ast.SliceExpr)
    if !ok||x.Slice3||x.Max!=nil||!types.Identical(info.TypeOf(x),types.NewSlice(types.Typ[types.Uint8])){return nil,false}
    id,ok:=ast.Unparen(x.X).(*ast.Ident)
    if !ok{return nil,false}
    base,_:=info.Uses[id].(*types.Var)
    if base==nil||base!=a.bases[0]&&base!=a.bases[1]{return nil,false}
    low:=typedIRScalarStockAffineBound{}
    if x.Low!=nil{low,ok=a.bound(info,x.Low);if !ok{return nil,false}}
    v:=&typedIRScalarStockAffineView{expr:x,base:base,low:low,tail:x.High==nil}
    if v.tail{
        // A lexical suffix may end at the immutable actual descriptor
        // length. Endian width is deliberately not inferred from a tail.
        if width!=0{return nil,false}
        if low.min{v.required=-low.constant}else{v.required=low.constant}
    }else{
        high,ok:=a.bound(info,x.High)
        if !ok||low.min!=high.min||low.constant>high.constant||
            high.constant-low.constant<width{return nil,false}
        v.high=high
        if low.min{v.required=-low.constant}else{v.required=high.constant}
    }
    if v.required<=0{return nil,false}
    v.guards=a.guardsAt(info,call,parents,v.required)
    if len(v.guards)==0||len(v.guards)>32{return nil,false}
    return v,true
}
