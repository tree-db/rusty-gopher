package compiler

// Source-only proof for a checked method returning owned byte-slice/error
// from one same-receiver lower append operation with a literal nil dst.
// The exact original error, nil/non-nil empty, capacity and copy branches
// are retained. No lower implementation, actual capacity provider, IR,
// emission, runtime execution, or broader append behavior is admitted.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchivedNilAppendGetSource struct{
    Status string
    Function string
    Operation string
    NilDestination bool
    ErrorReturnNil bool
    EmptyReturnNonNil bool
    ExactCapacityReturn bool
    ExactOwnedCopyReturn bool
    SourceAuthority bool
    function *ast.FuncDecl
    origin,operation *types.Func
    receiver,key,appendLocal,errorLocal,ownedLocal *types.Var
    appendCall,makeCall,copyCall *ast.CallExpr
    appendAssign,ownedAssign *ast.AssignStmt
    errorGuard,emptyGuard,capacityGuard *ast.IfStmt
    errorReturn,emptyReturn,capacityReturn,ownedReturn *ast.ReturnStmt
    emptyLiteral *ast.CompositeLit
    emptyLength,capacityLength,capacityValue,ownedLength *ast.CallExpr
}

func typedIRArchivedNilAppendGetSourceFor(info *types.Info,decl *ast.FuncDecl,origin,lower *types.Func)(*typedIRArchivedNilAppendGetSource,error){
    fail:=func(detail string)(*typedIRArchivedNilAppendGetSource,error){return nil,fmt.Errorf("unproved checked nil-append owned byte result source: %s",detail)}
    if info==nil||decl==nil||decl.Name==nil||decl.Body==nil||len(decl.Body.List)!=7||origin==nil||lower==nil||
        origin==lower||origin.Origin()!=origin||lower.Origin()!=lower||origin.Pkg()==nil||origin.Pkg()!=lower.Pkg()||
        info.Defs[decl.Name]!=origin{return fail("exact original checked method and seven statement result shape")}
    bytes:=types.NewSlice(types.Typ[types.Uint8])
    errType:=types.Universe.Lookup("error").Type()
    signature:=func(fn *types.Func,params int)*types.Signature{
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig==nil||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
            sig.Params().Len()!=params||sig.Results().Len()!=2||
            !types.Identical(sig.Results().At(0).Type(),bytes)||!types.Identical(sig.Results().At(1).Type(),errType){return nil}
        for i:=0;i<params;i++{if !types.Identical(sig.Params().At(i).Type(),bytes){return nil}}
        return sig
    }
    sig,lowerSig:=signature(origin,1),signature(lower,2)
    if sig==nil||lowerSig==nil||!types.Identical(sig.Recv().Type(),lowerSig.Recv().Type()){return fail("same exact checked direct receiver and byte/error ABI")}
    // This first source profile uses a direct nongeneric pointer method.
    ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
    if !ok{return fail("actual checked pointer receiver")}
    named,ok:=types.Unalias(ptr.Elem()).(*types.Named)
    if !ok||named.Obj().Pkg()!=origin.Pkg()||typedIRParamLen(named.TypeParams())!=0{return fail("actual checked nongeneric named receiver")}
    selected:=types.NewMethodSet(sig.Recv().Type()).Lookup(lower.Pkg(),lower.Name())
    if selected==nil||selected.Obj()!=lower||len(selected.Index())!=1{return fail("actual direct checked lower method object")}
    local:=func(expr ast.Expr,v *types.Var)bool{return typedIROwnedLifecycleLocal(info,expr,v)}
    nilExpr:=func(expr ast.Expr)bool{return typedIROwnedLifecycleNil(info,expr)}
    def:=func(expr ast.Expr,typ types.Type)*types.Var{
        id,ok:=expr.(*ast.Ident)
        if !ok||id.Name=="_"{return nil}
        v,ok:=info.Defs[id].(*types.Var)
        if !ok||v==nil||!types.Identical(v.Type(),typ){return nil}
        return v
    }
    builtin:=func(expr ast.Expr,name string,arity int)*ast.CallExpr{
        call,ok:=ast.Unparen(expr).(*ast.CallExpr)
        if !ok||call.Ellipsis.IsValid()||len(call.Args)!=arity{return nil}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        if !ok||info.Uses[id]!=types.Universe.Lookup(name){return nil}
        return call
    }
    ret:=func(stmt ast.Stmt)*ast.ReturnStmt{
        r,ok:=stmt.(*ast.ReturnStmt)
        if !ok||len(r.Results)!=2{return nil}
        return r
    }
    guard:=func(stmt ast.Stmt)(*ast.IfStmt,*ast.BinaryExpr,*ast.ReturnStmt){
        q,ok:=stmt.(*ast.IfStmt)
        if !ok||q.Init!=nil||q.Else!=nil||q.Body==nil||len(q.Body.List)!=1{return nil,nil,nil}
        cond,ok:=ast.Unparen(q.Cond).(*ast.BinaryExpr)
        if !ok{return nil,nil,nil}
        t:=info.TypeOf(cond)
        if t==nil||!(types.Identical(t,types.Typ[types.Bool])||types.Identical(t,types.Typ[types.UntypedBool])){return nil,nil,nil}
        r:=ret(q.Body.List[0])
        if r==nil{return nil,nil,nil}
        return q,cond,r
    }
    first,ok:=decl.Body.List[0].(*ast.AssignStmt)
    if !ok||first.Tok!=token.DEFINE||len(first.Lhs)!=2||len(first.Rhs)!=1{return fail("exact fresh paired lower result assignment")}
    out,errLocal:=def(first.Lhs[0],bytes),def(first.Lhs[1],errType)
    if out==nil||errLocal==nil||out==errLocal||out==sig.Recv()||out==sig.Params().At(0)||errLocal==sig.Recv()||errLocal==sig.Params().At(0){return fail("actual distinct local byte and error results")}
    call,ok:=ast.Unparen(first.Rhs[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2||!local(call.Args[0],sig.Params().At(0))||!nilExpr(call.Args[1])||
        !types.Identical(info.TypeOf(call),lowerSig.Results()){return fail("exact original key and literal nil lower dst")}
    method,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||!local(method.X,sig.Recv()){return fail("same actual original receiver directly calls lower method")}
    sel:=info.Selections[method]
    if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=lower||len(sel.Index())!=1||
        !types.Identical(sel.Recv(),sig.Recv().Type())||selected.Obj()!=sel.Obj(){return fail("exact checked direct lower method selection")}
    eg,ec,er:=guard(decl.Body.List[1])
    if eg==nil||ec.Op!=token.NEQ||!local(ec.X,errLocal)||!nilExpr(ec.Y)||!nilExpr(er.Results[0])||!local(er.Results[1],errLocal){
        return fail("on original nonnil error return nil bytes and same error identity")}
    eg0,emptyCond,emptyRet:=guard(decl.Body.List[2])
    if eg0==nil||emptyCond.Op!=token.EQL{return fail("exact original zero length guard")}
    length0:=builtin(emptyCond.X,"len",1)
    zero:=info.Types[ast.Unparen(emptyCond.Y)].Value
    if length0==nil||!types.Identical(info.TypeOf(length0),types.Typ[types.Int])||!local(length0.Args[0],out)||
        zero==nil||zero.Kind()!=constant.Int||constant.Sign(zero)!=0||!nilExpr(emptyRet.Results[1]){return fail("actual same local length zero condition and nil error")}
    empty,ok:=ast.Unparen(emptyRet.Results[0]).(*ast.CompositeLit)
    if !ok||empty.Type==nil||len(empty.Elts)!=0||!types.Identical(info.TypeOf(empty),bytes){return fail("actual nonnil empty byte slice literal, not nil")}
    cg,cc,cr:=guard(decl.Body.List[3])
    if cg==nil||cc.Op!=token.EQL||!local(cr.Results[0],out)||!nilExpr(cr.Results[1]){return fail("actual exact original capacity equality returns same slice")}
    capacity:=builtin(cc.X,"cap",1)
    capLength:=builtin(cc.Y,"len",1)
    if capacity==nil||capLength==nil||!types.Identical(info.TypeOf(capacity),types.Typ[types.Int])||
        !types.Identical(info.TypeOf(capLength),types.Typ[types.Int])||!local(capacity.Args[0],out)||!local(capLength.Args[0],out){
        return fail("actual cap and len of the same original slice")}
    makeAssign,ok:=decl.Body.List[4].(*ast.AssignStmt)
    if !ok||makeAssign.Tok!=token.DEFINE||len(makeAssign.Lhs)!=1||len(makeAssign.Rhs)!=1{return fail("exact fresh owned slice assignment")}
    owned:=def(makeAssign.Lhs[0],bytes)
    if owned==nil||owned==out||owned==errLocal||owned==sig.Recv()||owned==sig.Params().At(0){return fail("actual independent fresh owned byte local")}
    makeCall:=builtin(makeAssign.Rhs[0],"make",2)
    if makeCall==nil||!types.Identical(info.TypeOf(makeCall),bytes){return fail("exact checked make byte slice with no separate capacity operand")}
    makeType:=info.Types[makeCall.Args[0]]
    if !makeType.IsType()||!types.Identical(makeType.Type,bytes){return fail("actual exact make byte slice type")}
    ownedLen:=builtin(makeCall.Args[1],"len",1)
    if ownedLen==nil||!types.Identical(info.TypeOf(ownedLen),types.Typ[types.Int])||!local(ownedLen.Args[0],out){return fail("fresh exact original slice length and capacity")}
    copyStmt,ok:=decl.Body.List[5].(*ast.ExprStmt)
    if !ok{return fail("sole actual copy expression statement")}
    copyCall:=builtin(copyStmt.X,"copy",2)
    if copyCall==nil||!types.Identical(info.TypeOf(copyCall),types.Typ[types.Int])||!local(copyCall.Args[0],owned)||!local(copyCall.Args[1],out){
        return fail("actual exact owned destination and original source byte copy")}
    final:=ret(decl.Body.List[6])
    if final==nil||!local(final.Results[0],owned)||!nilExpr(final.Results[1]){return fail("actual returned fresh owned copy and nil error")}
    return &typedIRArchivedNilAppendGetSource{Status:"checked_original_nil_append_owned_byte_result_source_only_no_provider_authority",
        Function:origin.FullName(),Operation:lower.FullName(),NilDestination:true,ErrorReturnNil:true,EmptyReturnNonNil:true,
        ExactCapacityReturn:true,ExactOwnedCopyReturn:true,function:decl,origin:origin,operation:lower,receiver:sig.Recv(),key:sig.Params().At(0),
        appendLocal:out,errorLocal:errLocal,ownedLocal:owned,appendCall:call,makeCall:makeCall,copyCall:copyCall,appendAssign:first,ownedAssign:makeAssign,
        errorGuard:eg,emptyGuard:eg0,capacityGuard:cg,errorReturn:er,emptyReturn:emptyRet,capacityReturn:cr,ownedReturn:final,
        emptyLiteral:empty,emptyLength:length0,capacityLength:capLength,capacityValue:capacity,ownedLength:ownedLen},nil
}
