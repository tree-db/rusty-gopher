package compiler

// Provisional checked source shape for one field of a two-result
// (record,error) boundary observed only after a returning nonnil-error
// guard. This does not lower a record or Grant the boundary. A later
// actual same-instance IR proof must rejoin local places, producer,
// selector field path, all value/place users and the nonnil-error
// control flow. No unobserved field may be fabricated.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchivedProjectedResultFieldSource struct {
    FieldIndex int
    FieldName string
    FieldReads int
    NonnilGuardStatement int
    Status string
    function *ast.FuncDecl
    operation *types.Func
    call *ast.CallExpr
    assignment *ast.AssignStmt
    record *types.Named
    field *types.Var
    recordLocal *types.Var
    errorLocal *types.Var
    errorGuard *ast.IfStmt
    singletonGuards []*ast.IfStmt
    selectors []*ast.SelectorExpr
}

func typedIRArchivedProjectedResultFieldSourceFor(info *types.Info, fn *ast.FuncDecl, operation *types.Func, record *types.Named, field *types.Var, singletons []*types.Var)(*typedIRArchivedProjectedResultFieldSource,error){
    fail:=func(reason string)(*typedIRArchivedProjectedResultFieldSource,error){return nil,fmt.Errorf("unproved checked projected result field: %s",reason)}
    if info==nil||fn==nil||fn.Body==nil||len(fn.Body.List)<3||operation==nil||operation.Origin()!=operation||
        record==nil||record.Origin()!=record||field==nil||!field.IsField(){return fail("exact checked source function, operation and declared named record field")}
    if _,ok:=info.Defs[fn.Name].(*types.Func);!ok{return fail("actual checked enclosing declaration")}
    strct,ok:=record.Underlying().(*types.Struct)
    if !ok{return fail("declared named result record")}
    index:=-1
    for j:=0;j<strct.NumFields();j++{if strct.Field(j)==field{if index!=-1{return fail("unique declared field identity")};index=j}}
    base,ok:=field.Type().(*types.Basic)
    if index<0||!ok||base.Info()&types.IsUntyped!=0||base.Info()&(types.IsBoolean|types.IsInteger)==0{return fail("exact scalar integer/boolean projected field")}
    sig,ok:=operation.Type().(*types.Signature)
    if !ok||sig.Variadic()||sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0||sig.Results().Len()!=2||
        !types.Identical(sig.Results().At(0).Type(),record)||
        !types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type()){return fail("exact checked operation result pair")}
    roots:=map[*types.Var]bool{}
    for _,v:=range singletons{
        if v==nil||typedIRArchiveDiagnosticGlobalID(v)==""||roots[v]||!types.Identical(v.Type(),sig.Results().At(1).Type()){return fail("distinct exact checked singleton guard variable")}
        roots[v]=true
    }
    assign,ok:=fn.Body.List[0].(*ast.AssignStmt)
    if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=2||len(assign.Rhs)!=1{return fail("sole first local tuple result declaration")}
    rid,ok:=assign.Lhs[0].(*ast.Ident)
    eid,eok:=assign.Lhs[1].(*ast.Ident)
    if !ok||!eok||rid.Name=="_"||eid.Name=="_"{return fail("two exact named local result slots")}
    rv,rok:=info.Defs[rid].(*types.Var)
    ev,eok:=info.Defs[eid].(*types.Var)
    if !rok||!eok||rv==nil||ev==nil||rv==ev||!types.Identical(rv.Type(),record)||!types.Identical(ev.Type(),sig.Results().At(1).Type()){return fail("exact checked local result identities and types")}
    call,ok:=assign.Rhs[0].(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid(){return fail("exact direct original producer call")}
    target:=types.Object(nil)
    switch x:=call.Fun.(type){
    case *ast.Ident:target=info.Uses[x];if sig.Recv()!=nil{return fail("checked direct operation not a callable local")}
    case *ast.SelectorExpr:
        if sel:=info.Selections[x];sel!=nil{
            if sel.Kind()!=types.MethodVal||sel.Obj()!=operation||sig.Recv()==nil{return fail("direct checked method-value call")}
            target=sel.Obj()
        }else{target=info.Uses[x.Sel];if sig.Recv()!=nil{return fail("checked qualified function call")}}
    default:return fail("direct identifier or checked selector producer")
    }
    if target!=operation{return fail("exact checked producer identity")}
    tuple,ok:=info.TypeOf(call).(*types.Tuple)
    if !ok||tuple.Len()!=2||!types.Identical(tuple.At(0).Type(),rv.Type())||!types.Identical(tuple.At(1).Type(),ev.Type()){return fail("actual checked result tuple")}

    out:=&typedIRArchivedProjectedResultFieldSource{FieldIndex:index,FieldName:field.Name(),NonnilGuardStatement:-1,
        Status:"checked_projected_field_source_after_returning_error_guard_only_no_ir_or_provider_authority",
        function:fn,operation:operation,call:call,assignment:assign,record:record,field:field,recordLocal:rv,errorLocal:ev}
    exactErrorLocal:=func(expr ast.Expr)bool{id,ok:=expr.(*ast.Ident);return ok&&info.Uses[id]==ev}
    var singletonUse=map[*types.Var]bool{}
    for j:=1;j<len(fn.Body.List)-1;j++{
        st,ok:=fn.Body.List[j].(*ast.IfStmt)
        if !ok||st.Init!=nil||st.Else!=nil||st.Body==nil||len(st.Body.List)!=1{return fail("uninterrupted checked returning error guards")}
        if _,ok:=st.Body.List[0].(*ast.ReturnStmt);!ok{return fail("error guard unconditionally returns")}
        cond,ok:=st.Cond.(*ast.BinaryExpr)
        if !ok||!exactErrorLocal(cond.X){return fail("exact error result as guard operand")}
        if id,ok:=cond.Y.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil")&&cond.Op==token.NEQ{
            out.errorGuard=st
            out.NonnilGuardStatement=j
            if j!=len(fn.Body.List)-2{return fail("nonnil guard immediately precedes final observation")}
            break
        }
        var obj types.Object
        switch y:=cond.Y.(type){
        case *ast.Ident:obj=info.Uses[y]
        case *ast.SelectorExpr:if info.Selections[y]==nil{obj=info.Uses[y.Sel]}
        }
        v,ok:=obj.(*types.Var)
        if cond.Op!=token.EQL||!ok||!roots[v]||singletonUse[v]{return fail("exact explicitly named singleton guard or builtin nil guard")}
        singletonUse[v]=true
        out.singletonGuards=append(out.singletonGuards,st)
    }
    if out.errorGuard==nil||len(singletonUse)!=len(roots){return fail("complete checked explicit returning error guards")}
    final,ok:=fn.Body.List[len(fn.Body.List)-1].(*ast.ReturnStmt)
    if !ok{return fail("final source return observer")}
    parents:=typedIRArchivedCheckedSourceParents(fn)
    within:=func(n,ancestor ast.Node)bool{for n!=nil{if n==ancestor{return true};n=parents[n]};return false}
    bad:=false
    counted:=map[*ast.Ident]bool{}
    ast.Inspect(fn.Body,func(n ast.Node)bool{
        if n==nil{return true}
        switch n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.LabeledStmt,*ast.BranchStmt:
            bad=true; return false
        }
        id,ok:=n.(*ast.Ident);if !ok{return true}
        obj:=info.Uses[id]
        if obj!=rv&&obj!=ev{return true}
        if counted[id]||!typedIRArchivedCheckedReadOnlyPlace(id,parents){bad=true;return false}
        counted[id]=true
        if obj==ev{return true}
        sel,ok:=parents[id].(*ast.SelectorExpr)
        if !ok||sel.X!=id||!within(sel,final){bad=true;return false}
        selected:=info.Selections[sel]
        if selected==nil||selected.Kind()!=types.FieldVal||selected.Obj()!=field||selected.Indirect()||
            !types.Identical(selected.Recv(),record)||len(selected.Index())!=1||selected.Index()[0]!=index||
            !types.Identical(info.TypeOf(sel),field.Type())||!typedIRArchivedCheckedReadOnlyPlace(sel,parents){bad=true;return false}
        out.selectors=append(out.selectors,sel)
        return true
    })
    if bad||len(out.selectors)==0{return fail("complete local source use: only exact postguard field reads, no mutation/address/escape")}
    for id,obj:=range info.Uses{if (obj==rv||obj==ev)&&!counted[id]{return fail("unconsumed actual local checked result reference")}}
    out.FieldReads=len(out.selectors)
    return out,nil
}
