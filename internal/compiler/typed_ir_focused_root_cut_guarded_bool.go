package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// This source-only profile is deliberately a single ordinary guarded
// Boolean result of one same-receiver checked integer method cut. The
// complete ordinary CFG and renderer remain responsible for emission.
type typedIRFocusedRootCutGuardedSource struct{
    sig *types.Signature
    owner *types.Named
    guard *ast.IfStmt
    condition *ast.BinaryExpr
    field *ast.SelectorExpr
    guardRecv *ast.Ident
    fieldObject *types.Var
    ordinal int
    compared ast.Expr
    early *ast.ReturnStmt
    falseValue *ast.Ident
    returned *ast.ReturnStmt
    nonzero *ast.BinaryExpr
    masked *ast.BinaryExpr
    method *ast.SelectorExpr
    methodRecv *ast.Ident
    call *ast.CallExpr
    target *types.Func
    mask ast.Expr
    zero *ast.BasicLit
}
type typedIRFocusedRootCutGuardedResult struct{
    Entry IRBlockID `json:"entry"`
    TrueReturn IRBlockID `json:"true_return"`
    FalseEntry IRBlockID `json:"false_entry"`
    BodyReturn IRBlockID `json:"body_return"`
    Receiver IRSymbolID `json:"receiver_symbol"`
    FieldPlace IRPlaceID `json:"field_place"`
    FieldOrdinal int `json:"field_ordinal"`
    FieldName string `json:"field_name"`
    FieldValue IRValueID `json:"field_value"`
    ComparedValue IRValueID `json:"compared_value"`
    ComparedConstant string `json:"compared_constant"`
    GuardValue IRValueID `json:"guard_value"`
    EarlyFalse IRValueID `json:"early_false"`
    MethodReceiver IRValueID `json:"method_receiver"`
    MethodValue IRValueID `json:"method_value"`
    CutSymbol IRSymbolID `json:"cut_symbol"`
    CutInstance IRInstanceID `json:"cut_instance"`
    CutResult IRValueID `json:"cut_result"`
    MaskValue IRValueID `json:"mask_value"`
    MaskConstant string `json:"mask_constant"`
    MaskedValue IRValueID `json:"masked_value"`
    ZeroValue IRValueID `json:"zero_value"`
    ReturnValue IRValueID `json:"return_value"`
}
func typedIRFocusedRootCutGuardedIntegerConstant(info *types.Info,expr ast.Expr,want types.Type)bool{
    if info==nil||expr==nil||want==nil{return false}
    x:=ast.Unparen(expr);tv,ok:=info.Types[x]
    if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(tv.Type,want){return false}
    switch id:=x.(type){
    case *ast.BasicLit:return id.Kind==token.INT
    case *ast.Ident:
        o,ok:=info.Uses[id].(*types.Const)
        return ok&&o.Pkg()!=nil&&o.Parent()==o.Pkg().Scope()&&o.Parent().Lookup(o.Name())==o&&o.Val()!=nil&&constant.Compare(o.Val(),token.EQL,tv.Value)
    case *ast.SelectorExpr:
        qualifier,ok:=ast.Unparen(id.X).(*ast.Ident)
        if !ok||info.Selections[id]!=nil{return false}
        name,ok:=info.Uses[qualifier].(*types.PkgName);if !ok{return false}
        o,ok:=info.Uses[id.Sel].(*types.Const)
        return ok&&o.Pkg()!=nil&&name.Imported()==o.Pkg()&&o.Parent()==o.Pkg().Scope()&&o.Parent().Lookup(o.Name())==o&&
            o.Val()!=nil&&constant.Compare(o.Val(),token.EQL,tv.Value)
    default:return false
    }
}
func typedIRFocusedRootCutGuardedAST(info *types.Info,sig *types.Signature,body *ast.BlockStmt)*typedIRFocusedRootCutGuardedSource{
    if info==nil||sig==nil||sig.Recv()==nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=1||
        sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])||
        typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||body==nil||len(body.List)!=2{return nil}
    ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);if !ok{return nil}
    owner,ok:=types.Unalias(ptr.Elem()).(*types.Named)
    if !ok||owner.Origin()!=owner||owner.Obj()==nil||owner.Obj().Pkg()==nil||owner.Obj().Parent()!=owner.Obj().Pkg().Scope()||
        owner.Obj().Parent().Lookup(owner.Obj().Name())!=owner.Obj()||!typedIRFocusedRootCutSmallData(owner){return nil}
    record,ok:=owner.Underlying().(*types.Struct);if !ok{return nil}
    guard,ok:=body.List[0].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return nil}
    condition,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||condition.Op!=token.NEQ{return nil}
    field,ok:=ast.Unparen(condition.X).(*ast.SelectorExpr);if !ok{return nil}
    recv,ok:=ast.Unparen(field.X).(*ast.Ident)
    if !ok||info.Uses[recv]!=sig.Recv()||!types.Identical(info.TypeOf(recv),sig.Recv().Type()){return nil}
    selected:=info.Selections[field]
    if selected==nil||selected.Kind()!=types.FieldVal||len(selected.Index())!=1||!types.Identical(selected.Recv(),sig.Recv().Type()){return nil}
    ordinal:=selected.Index()[0];fieldObject,ok:=selected.Obj().(*types.Var)
    if !ok||!fieldObject.IsField()||fieldObject.Embedded()||ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=fieldObject||
        info.Uses[field.Sel]!=fieldObject||!types.Identical(info.TypeOf(field),fieldObject.Type()){return nil}
    fieldType,ok:=fieldObject.Type().Underlying().(*types.Basic)
    if !ok||fieldType.Info()&types.IsInteger==0||!typedIRFocusedRootCutGuardedIntegerConstant(info,condition.Y,fieldObject.Type()){return nil}
    early,ok:=guard.Body.List[0].(*ast.ReturnStmt);if !ok||len(early.Results)!=1{return nil}
    falseValue,ok:=ast.Unparen(early.Results[0]).(*ast.Ident)
    if !ok||info.Uses[falseValue]!=types.Universe.Lookup("false")||!types.Identical(info.TypeOf(falseValue),types.Typ[types.Bool]){return nil}
    ret,ok:=body.List[1].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return nil}
    nonzero,ok:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
    if !ok||nonzero.Op!=token.NEQ||!types.Identical(info.TypeOf(nonzero),types.Typ[types.Bool]){return nil}
    masked,ok:=ast.Unparen(nonzero.X).(*ast.BinaryExpr);if !ok||masked.Op!=token.AND{return nil}
    call,ok:=ast.Unparen(masked.X).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=0{return nil}
    method,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return nil}
    methodRecv,ok:=ast.Unparen(method.X).(*ast.Ident)
    if !ok||info.Uses[methodRecv]!=sig.Recv()||!types.Identical(info.TypeOf(methodRecv),sig.Recv().Type())||methodRecv==recv{return nil}
    methodSelection:=info.Selections[method]
    if methodSelection==nil||methodSelection.Kind()!=types.MethodVal||len(methodSelection.Index())!=1||
        !types.Identical(methodSelection.Recv(),sig.Recv().Type()){return nil}
    target,ok:=methodSelection.Obj().(*types.Func)
    if !ok||target.Pkg()!=owner.Obj().Pkg()||target.Origin()!=target||info.Uses[method.Sel]!=target{return nil}
    cut,ok:=target.Type().(*types.Signature)
    if !ok||cut.Recv()==nil||!types.Identical(cut.Recv().Type(),sig.Recv().Type())||cut.Variadic()||cut.Params().Len()!=0||cut.Results().Len()!=1||
        typedIRParamLen(cut.TypeParams())!=0||typedIRParamLen(cut.RecvTypeParams())!=0{return nil}
    result,ok:=types.Unalias(cut.Results().At(0).Type()).(*types.Basic)
    if !ok||result.Info()&types.IsInteger==0||irIsUntyped(result)||!types.Identical(info.TypeOf(call),result)||!types.Identical(info.TypeOf(masked),result)||
        !typedIRFocusedRootCutGuardedIntegerConstant(info,masked.Y,result)||!typedIRFocusedRootCutGuardedIntegerConstant(info,nonzero.Y,result){return nil}
    zero,ok:=ast.Unparen(nonzero.Y).(*ast.BasicLit)
    if !ok||info.Types[zero].Value.ExactString()!="0"{return nil}
    return &typedIRFocusedRootCutGuardedSource{sig:sig,owner:owner,guard:guard,condition:condition,field:field,guardRecv:recv,fieldObject:fieldObject,ordinal:ordinal,
        compared:condition.Y,early:early,falseValue:falseValue,returned:ret,nonzero:nonzero,masked:masked,method:method,methodRecv:methodRecv,
        call:call,target:target,mask:masked.Y,zero:zero}
}
func typedIRFocusedRootCutGuardedSourceFor(plan *typedIRArchiveFocusRootCutPlan)*typedIRFocusedRootCutGuardedSource{
    if plan==nil||plan.root==nil||plan.focus==nil||len(plan.calls)!=1||len(plan.targets)!=1||len(plan.fields)!=1||
        len(plan.readIndexes)!=0||len(plan.errorReads)!=0||plan.alias!=nil||plan.descriptor!=nil||plan.mapPlan!=nil{return nil}
    sig,_,err:=typedIRArchiveFocusLocalSignature(plan.root);if err!=nil{return nil}
    source:=typedIRFocusedRootCutGuardedAST(plan.root.owner.Info,sig,plan.root.decl.Body);if source==nil{return nil}
    call,ok:=plan.calls[source.call];if !ok||call.target==nil||call.target.origin!=source.target||plan.targets[source.target]!=call.target||
        call.site.Boundary!="explicit_root_cut"||call.site.Site.Kind!="direct_method"{return nil}
    field,ok:=plan.fields[source.field]
    if !ok||field.field!=source.fieldObject||field.ordinal!=source.ordinal||field.receiver==nil{return nil}
    return source
}
func typedIRFocusedRootCutGuardedPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,source *typedIRFocusedRootCutGuardedSource)(*typedIRFocusedRootCutGuardedResult,error){
    fail:=func(reason string)(*typedIRFocusedRootCutGuardedResult,error){return nil,fmt.Errorf("unproved private guarded Boolean cut result: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||info==nil||f.Decl==nil||f.Body==nil||
        f.Receiver==0||f.Entry!=1||len(f.Blocks)!=5||len(f.Params)!=0||len(f.Results)!=1||len(f.Locals)!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
        len(f.Values)!=13||len(f.Places)!=5{return fail("exact four-block guarded method result frame")}
    actual,ok:=info.Defs[f.Decl.Name].(*types.Func)
    if !ok||actual.Type()!=source.sig{return fail("exact checked root signature")}
    fresh:=typedIRFocusedRootCutGuardedAST(info,source.sig,f.Body)
    if fresh==nil||*fresh!=*source{return fail("same actual checked guarded Boolean source")}
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    same:=func(id IRTypeID,want types.Type)bool{t:=typ(id);return t!=nil&&want!=nil&&types.Identical(t,want)}
    symbol:=func(id IRSymbolID)bool{return id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].ID==id}
    for _,row:=range []struct{id IRSymbolID;object *types.Var}{{f.Receiver,source.sig.Recv()},{f.Results[0],source.sig.Results().At(0)}}{
        if !symbol(row.id)||b.locals[f.Instance][row.object]!=row.id{return fail("exact canonical per-instance storage")}
        sym:=p.Symbols[row.id]
        if sym.Object!=row.object||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Global||sym.External||!same(sym.Type,row.object.Type()){return fail("exact checked owned receiver/result storage")}
    }
    entry:=f.Blocks[f.Entry];guardSpan:=p.SpanNode(source.guard)
    if entry.ID!=f.Entry||len(entry.Instrs)!=4||entry.Term.Kind!=IRBranch||entry.Term.UseResultSlots||entry.Term.Span!=guardSpan||
        len(entry.Term.Inputs)!=1||len(entry.Term.Targets)!=2{return fail("exact entry branch source")}
    yesID,noID:=entry.Term.Targets[0],entry.Term.Targets[1]
    blockID:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    if !blockID(yesID)||!blockID(noID)||yesID==entry.ID||noID==entry.ID||yesID==noID{return fail("exact distinct ordered if edges")}
    yes,no:=f.Blocks[yesID],f.Blocks[noID]
    if len(yes.Instrs)!=1||yes.Term.Kind!=IRReturn||yes.Term.UseResultSlots||len(yes.Term.Inputs)!=1||len(yes.Term.Targets)!=0||
        yes.Term.Span!=p.SpanNode(source.early)||len(no.Instrs)!=0||no.Term.Kind!=IRJump||no.Term.UseResultSlots||
        len(no.Term.Inputs)!=0||len(no.Term.Targets)!=1||no.Term.Span!=guardSpan{return fail("exact true early return and empty false edge")}
    bodyID:=no.Term.Targets[0]
    if !blockID(bodyID)||bodyID==entry.ID||bodyID==yesID||bodyID==noID{return fail("exact distinct continuation")}
    body:=f.Blocks[bodyID]
    if len(body.Instrs)!=7||body.Term.Kind!=IRReturn||body.Term.UseResultSlots||len(body.Term.Inputs)!=1||len(body.Term.Targets)!=0||
        body.Term.Span!=p.SpanNode(source.returned){return fail("exact body direct Boolean return")}
    // The only four physical blocks and their complete terminator
    // census are fixed above: no alternate entry or bypass is legal.
    used:=map[IRValueID]bool{}
    value:=func(op IRInstr,span IRSpan,want types.Type)(IRValueID,bool){
        if len(op.Results)!=1||op.Span!=span{return 0,false}
        id:=op.Results[0]
        if id==0||int(id)>=len(f.Values)||used[id]||f.Values[id].ID!=id||f.Values[id].Span!=span||!same(f.Values[id].Type,want){return 0,false}
        used[id]=true;return id,true
    }
    plain:=func(op IRInstr)bool{
        return op.Symbol==0&&op.Instance==0&&op.Callee==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&len(op.FieldPath)==0&&
            !op.Spread&&!op.Ellipsis&&op.BoundMask==0&&len(op.CompositeKeys)==0&&op.Index==0&&len(op.SelectCases)==0&&!op.SelectDefault
    }
    load:=func(op IRInstr,sp,placeSpan IRSpan,want types.Type)(IRValueID,IRPlaceID,bool){
        id,ok:=value(op,sp,want)
        if !ok||!plain(op)||op.Token!=token.ILLEGAL||op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||op.Constant!=nil||op.Type!=f.Values[id].Type{return 0,0,false}
        pl:=op.Places[0]
        if pl==0||int(pl)>=len(f.Places)||f.Places[pl].ID!=pl||f.Places[pl].Type!=op.Type||f.Places[pl].Span!=placeSpan{return 0,0,false}
        return id,pl,true
    }
    recv:=func(pl IRPlaceID)bool{
        slot:=f.Places[pl]
        return slot.Kind==IRPlaceSymbol&&slot.Symbol==f.Receiver&&slot.Parent==0&&slot.Base==0&&slot.Index==0&&len(slot.Field)==0
    }
    constantValue:=func(op IRInstr,expr ast.Expr,want types.Type)(IRValueID,bool){
        x:=ast.Unparen(expr);id,ok:=value(op,p.SpanNode(x),want);tv:=info.Types[x]
        if !ok||!plain(op)||op.Token!=token.ILLEGAL||op.Op!=IRConst||len(op.Inputs)!=0||len(op.Places)!=0||op.Type!=f.Values[id].Type||
            op.Constant==nil||tv.Value==nil||op.Constant.Kind()!=tv.Value.Kind()||op.Constant.ExactString()!=tv.Value.ExactString(){return 0,false}
        return id,true
    }
    binary:=func(op IRInstr,expr *ast.BinaryExpr,left,right IRValueID,want types.Type)(IRValueID,bool){
        id,ok:=value(op,p.SpanNode(expr),want)
        if !ok||!plain(op)||op.Op!=IRBinary||op.Token!=expr.Op||len(op.Inputs)!=2||op.Inputs[0]!=left||op.Inputs[1]!=right||
            len(op.Places)!=0||op.Constant!=nil||op.Type!=f.Values[id].Type{return 0,false}
        return id,true
    }
    recType:=source.sig.Recv().Type();fieldSpan:=p.SpanNode(source.field);guardRecvSpan:=p.SpanNode(source.guardRecv)
    rv,rp,ok:=load(entry.Instrs[0],guardRecvSpan,guardRecvSpan,recType);if !ok||!recv(rp){return fail("exact sampled receiver for guard")}
    fv,fp,ok:=load(entry.Instrs[1],fieldSpan,fieldSpan,source.fieldObject.Type());if !ok||fp==rp{return fail("exact sampled checked guard field")}
    field:=f.Places[fp]
    if field.Kind!=IRPlaceField||field.Parent==0||int(field.Parent)>=len(f.Places)||field.Parent==rp||field.Parent==fp||
        field.Symbol!=0||field.Base!=0||field.Index!=0||len(field.Field)!=1||field.Field[0]!=source.ordinal{return fail("exact direct guard field storage")}
    deref:=f.Places[field.Parent]
    if deref.ID!=field.Parent||deref.Kind!=IRPlaceDeref||deref.Base!=rv||deref.Parent!=0||deref.Symbol!=0||deref.Index!=0||len(deref.Field)!=0||
        deref.Span!=fieldSpan||!same(deref.Type,source.owner){return fail("exact checked receiver dereference guard")}
    compared,ok:=constantValue(entry.Instrs[2],source.compared,source.fieldObject.Type());if !ok{return fail("exact checked guard constant")}
    gv,ok:=binary(entry.Instrs[3],source.condition,fv,compared,info.TypeOf(source.condition))
    if !ok||entry.Term.Inputs[0]!=gv{return fail("exact actual branch condition value and true/false order")}
    early,ok:=constantValue(yes.Instrs[0],source.falseValue,types.Typ[types.Bool])
    if !ok||yes.Term.Inputs[0]!=early{return fail("exact checked early false return value")}
    mrSpan,methodSpan:=p.SpanNode(source.methodRecv),p.SpanNode(source.call.Fun)
    mrv,mrp,ok:=load(body.Instrs[0],methodSpan,mrSpan,recType)
    if !ok||!recv(mrp)||mrp==rp||mrp==fp||mrp==field.Parent{return fail("exact separate same live receiver sample for method")}
    method:=body.Instrs[1];ref,resolved:=b.Graph.Resolve(f.Instance,source.call.Fun)
    if !resolved||ref.Kind!=typedIRBoundMethod||ref.Origin!=source.target||ref.Instance==0||ref.Signature==nil||
        !types.Identical(ref.Signature,source.target.Type())||ref.DynamicInterface||ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||
        !types.Identical(ref.DeclaredReceiver,recType)||ref.Selection==nil||ref.Selection.Obj()!=source.target{return fail("exact checked same-receiver method binding")}
    mv,ok:=value(method,methodSpan,ref.Signature)
    if !ok||method.Op!=IRMethodRef||method.Instance!=ref.Instance||!symbol(method.Symbol)||b.functions[ref.Instance]!=method.Symbol||
        p.Symbols[method.Symbol].Object!=source.target||p.Symbols[method.Symbol].Kind!=IRSymbolFunc||p.Symbols[method.Symbol].Package!=f.Package||
        !same(p.Symbols[method.Symbol].Type,ref.Signature)||method.Receiver!=IRReceiverPointer||len(method.FieldPath)!=0||len(method.Inputs)!=1||
        method.Inputs[0]!=mrv||len(method.Places)!=0||method.Callee!=0||method.Closure!=0||method.DeclaringReceiver!=0||method.Constant!=nil||method.Token!=token.ILLEGAL||
        method.Spread||method.Ellipsis||method.BoundMask!=0||len(method.CompositeKeys)!=0||method.Index!=0||len(method.SelectCases)!=0||method.SelectDefault||
        !same(method.Type,ref.Signature){return fail("exact physical sampled checked method callable")}
    call:=body.Instrs[2];resultType:=ref.Signature.Results().At(0).Type()
    cv,ok:=value(call,p.SpanNode(source.call),resultType)
    if !ok||call.Op!=IRCall||call.Callee!=mv||call.Symbol!=0||call.Instance!=0||len(call.Inputs)!=0||len(call.Places)!=0||
        call.Closure!=0||call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.FieldPath)!=0||call.Constant!=nil||call.Token!=token.ILLEGAL||
        call.Spread||call.Ellipsis||call.BoundMask!=0||len(call.CompositeKeys)!=0||call.Index!=0||len(call.SelectCases)!=0||call.SelectDefault||
        !same(call.Type,ref.Signature){return fail("exact sole call of sampled method")}
    mask,ok:=constantValue(body.Instrs[3],source.mask,resultType);if !ok{return fail("exact checked bit mask constant")}
    masked,ok:=binary(body.Instrs[4],source.masked,cv,mask,resultType);if !ok{return fail("exact ordered bitwise AND")}
    zero,ok:=constantValue(body.Instrs[5],source.zero,resultType);if !ok{return fail("exact typed zero comparison")}
    result,ok:=binary(body.Instrs[6],source.nonzero,masked,zero,types.Typ[types.Bool])
    if !ok||body.Term.Inputs[0]!=result||len(used)!=len(f.Values)-1{return fail("exact sole body return and complete value census")}
    return &typedIRFocusedRootCutGuardedResult{Entry:entry.ID,TrueReturn:yesID,FalseEntry:noID,BodyReturn:bodyID,Receiver:f.Receiver,FieldPlace:fp,
        FieldOrdinal:source.ordinal,FieldName:source.fieldObject.Name(),FieldValue:fv,ComparedValue:compared,ComparedConstant:entry.Instrs[2].Constant.ExactString(),
        GuardValue:gv,EarlyFalse:early,MethodReceiver:mrv,MethodValue:mv,CutSymbol:method.Symbol,CutInstance:method.Instance,CutResult:cv,
        MaskValue:mask,MaskConstant:body.Instrs[3].Constant.ExactString(),MaskedValue:masked,ZeroValue:zero,ReturnValue:result},nil
}
