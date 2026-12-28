package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// Source-only direct result of one checked receiverless cut. The
// existing ordinary root-cut renderer remains the only emitter.
type typedIRFocusedRootCutScalarSource struct{
    sig *types.Signature
    owner *types.Named
    receiver *ast.Ident
    selector *ast.SelectorExpr
    field *types.Var
    ordinal int
    offset *ast.BasicLit
    target *types.Func
    call *ast.CallExpr
    returned *ast.ReturnStmt
}
type typedIRFocusedRootCutScalarResult struct{
    Receiver IRSymbolID `json:"receiver_symbol"`
    ReceiverValue IRValueID `json:"receiver_value"`
    ReceiverPlace IRPlaceID `json:"receiver_place"`
    DerefPlace IRPlaceID `json:"deref_place"`
    FieldPlace IRPlaceID `json:"field_place"`
    FieldName string `json:"field_name"`
    FieldOrdinal int `json:"field_ordinal"`
    FieldValue IRValueID `json:"field_value"`
    OffsetValue IRValueID `json:"offset_value"`
    OffsetConstant string `json:"offset_constant"`
    CutSymbol IRSymbolID `json:"cut_symbol"`
    CutInstance IRInstanceID `json:"cut_instance"`
    ReturnValue IRValueID `json:"return_value"`
    FieldSpan typedIRArchiveLocalIRSpan `json:"field_source"`
    CallSpan typedIRArchiveLocalIRSpan `json:"call_source"`
    ReturnSpan typedIRArchiveLocalIRSpan `json:"return_source"`
}
func typedIRFocusedRootCutScalarAST(info *types.Info,sig *types.Signature,body *ast.BlockStmt)*typedIRFocusedRootCutScalarSource{
    if info==nil||sig==nil||sig.Recv()==nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=1||
        sig.Results().At(0).Name()!=""||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        body==nil||len(body.List)!=1{return nil}
    ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);if !ok{return nil}
    owner,ok:=types.Unalias(ptr.Elem()).(*types.Named)
    if !ok||owner.Origin()!=owner||owner.Obj()==nil||owner.Obj().Pkg()==nil||owner.Obj().Parent()!=owner.Obj().Pkg().Scope()||
        owner.Obj().Parent().Lookup(owner.Obj().Name())!=owner.Obj()||!typedIRFocusedRootCutSmallData(owner){return nil}
    record,ok:=owner.Underlying().(*types.Struct);if !ok{return nil}
    result,ok:=types.Unalias(sig.Results().At(0).Type()).(*types.Basic)
    if !ok||result.Info()&(types.IsBoolean|types.IsInteger)==0||irIsUntyped(result){return nil}
    ret,ok:=body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return nil}
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2||!types.Identical(info.TypeOf(call),sig.Results().At(0).Type()){return nil}
    name,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{return nil}
    target,ok:=info.Uses[name].(*types.Func)
    if !ok||target.Origin()!=target||target.Pkg()!=owner.Obj().Pkg()||target.Parent()!=target.Pkg().Scope()||
        target.Parent().Lookup(target.Name())!=target{return nil}
    cut,ok:=target.Type().(*types.Signature)
    if !ok||cut.Recv()!=nil||cut.Variadic()||typedIRParamLen(cut.TypeParams())!=0||cut.Params().Len()!=2||cut.Results().Len()!=1||
        !types.Identical(cut.Params().At(0).Type(),types.NewSlice(types.Typ[types.Uint8]))||
        !types.Identical(cut.Params().At(1).Type(),types.Typ[types.Int])||
        !types.Identical(cut.Results().At(0).Type(),sig.Results().At(0).Type()){return nil}
    selector,ok:=ast.Unparen(call.Args[0]).(*ast.SelectorExpr);if !ok{return nil}
    recv,ok:=ast.Unparen(selector.X).(*ast.Ident)
    if !ok||info.Uses[recv]!=sig.Recv()||!types.Identical(info.TypeOf(recv),sig.Recv().Type()){return nil}
    selected:=info.Selections[selector]
    if selected==nil||selected.Kind()!=types.FieldVal||len(selected.Index())!=1||!types.Identical(selected.Recv(),sig.Recv().Type()){return nil}
    ordinal:=selected.Index()[0];field,ok:=selected.Obj().(*types.Var)
    if !ok||!field.IsField()||field.Embedded()||ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=field||
        info.Uses[selector.Sel]!=field||!types.Identical(info.TypeOf(selector),field.Type())||
        !types.Identical(field.Type(),cut.Params().At(0).Type()){return nil}
    literal,ok:=ast.Unparen(call.Args[1]).(*ast.BasicLit)
    if !ok||literal.Kind!=token.INT{return nil}
    tv,ok:=info.Types[literal]
    if !ok||tv.Value==nil||!types.Identical(tv.Type,types.Typ[types.Int]){return nil}
    return &typedIRFocusedRootCutScalarSource{sig:sig,owner:owner,receiver:recv,selector:selector,field:field,ordinal:ordinal,offset:literal,target:target,call:call,returned:ret}
}
func typedIRFocusedRootCutScalarSourceFor(plan *typedIRArchiveFocusRootCutPlan)*typedIRFocusedRootCutScalarSource{
    if plan==nil||plan.root==nil||plan.focus==nil||len(plan.calls)!=1||len(plan.targets)!=1||len(plan.fields)!=1||
        len(plan.readIndexes)!=0||len(plan.errorReads)!=0||plan.alias!=nil||plan.descriptor!=nil||plan.mapPlan!=nil{return nil}
    sig,_,err:=typedIRArchiveFocusLocalSignature(plan.root);if err!=nil{return nil}
    source:=typedIRFocusedRootCutScalarAST(plan.root.owner.Info,sig,plan.root.decl.Body)
    if source==nil{return nil}
    cut,ok:=plan.calls[source.call]
    if !ok||cut.target==nil||cut.target.origin!=source.target||plan.targets[source.target]!=cut.target||
        cut.site.Boundary!="explicit_root_cut"||cut.site.Site.Kind!="direct_function"{return nil}
    field,ok:=plan.fields[source.selector]
    if !ok||field.field!=source.field||field.ordinal!=source.ordinal||field.receiver==nil{return nil}
    return source
}
func typedIRFocusedRootCutScalarPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,source *typedIRFocusedRootCutScalarSource)(*typedIRFocusedRootCutScalarResult,error){
    fail:=func(reason string)(*typedIRFocusedRootCutScalarResult,error){return nil,fmt.Errorf("unproved private direct scalar root-cut result: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||info==nil||f.Decl==nil||f.Body==nil||
        f.Receiver==0||f.Entry!=1||len(f.Blocks)!=2||len(f.Params)!=0||len(f.Results)!=1||len(f.Locals)!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
        len(f.Values)!=5||len(f.Places)!=4{return fail("exact single direct scalar cut frame")}
    actual,ok:=info.Defs[f.Decl.Name].(*types.Func)
    if !ok||actual.Type()!=source.sig{return fail("exact actual checked root signature")}
    fresh:=typedIRFocusedRootCutScalarAST(info,source.sig,f.Body)
    if fresh==nil||*fresh!=*source{return fail("same actual direct scalar call-return source")}
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
    }
    same:=func(id IRTypeID,want types.Type)bool{t:=typ(id);return t!=nil&&want!=nil&&types.Identical(t,want)}
    symbol:=func(id IRSymbolID)bool{return id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].ID==id}
    for _,row:=range []struct{id IRSymbolID;object *types.Var}{{f.Receiver,source.sig.Recv()},{f.Results[0],source.sig.Results().At(0)}}{
        if !symbol(row.id)||b.locals[f.Instance][row.object]!=row.id{return fail("exact canonical per-instance storage")}
        sym:=p.Symbols[row.id]
        if sym.Object!=row.object||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Global||sym.External||!same(sym.Type,row.object.Type()){return fail("exact checked owned receiver/result storage")}
    }
    block:=f.Blocks[1]
    if block.ID!=1||len(block.Instrs)!=4||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=0||
        block.Term.Span!=p.SpanNode(source.returned){return fail("sole checked direct source return")}
    common:=func(op IRInstr)bool{
        return op.Callee==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
            len(op.FieldPath)==0&&!op.Spread&&!op.Ellipsis&&op.BoundMask==0&&len(op.CompositeKeys)==0&&op.Token==token.ILLEGAL&&op.Index==0&&
            len(op.SelectCases)==0&&!op.SelectDefault
    }
    value:=func(op IRInstr,span IRSpan,want types.Type)(IRValueID,bool){
        if len(op.Results)!=1||op.Span!=span{return 0,false}
        id:=op.Results[0]
        return id,id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==span&&same(f.Values[id].Type,want)
    }
    load:=func(op IRInstr,span IRSpan,want types.Type)(IRValueID,IRPlaceID,bool){
        id,ok:=value(op,span,want)
        if !ok||!common(op)||op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||op.Symbol!=0||op.Instance!=0||op.Constant!=nil||
            op.Type!=f.Values[id].Type{return 0,0,false}
        place:=op.Places[0]
        if place==0||int(place)>=len(f.Places)||f.Places[place].ID!=place||f.Places[place].Type!=op.Type||f.Places[place].Span!=span{return 0,0,false}
        return id,place,true
    }
    recvSpan,fieldSpan:=p.SpanNode(source.receiver),p.SpanNode(source.selector)
    rv,rp,ok:=load(block.Instrs[0],recvSpan,source.sig.Recv().Type());if !ok{return fail("exact direct receiver sample")}
    fv,fp,ok:=load(block.Instrs[1],fieldSpan,source.field.Type());if !ok||rv==fv||rp==fp{return fail("exact sampled byte descriptor")}
    slot,field:=f.Places[rp],f.Places[fp]
    if slot.Kind!=IRPlaceSymbol||slot.Symbol!=f.Receiver||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||
        field.Kind!=IRPlaceField||field.Parent==0||int(field.Parent)>=len(f.Places)||field.Parent==rp||field.Parent==fp||
        field.Symbol!=0||field.Base!=0||field.Index!=0||len(field.Field)!=1||field.Field[0]!=source.ordinal{return fail("exact checked named receiver field storage")}
    deref:=f.Places[field.Parent]
    if deref.ID!=field.Parent||deref.Kind!=IRPlaceDeref||deref.Base!=rv||deref.Parent!=0||deref.Symbol!=0||deref.Index!=0||len(deref.Field)!=0||
        deref.Span!=fieldSpan||!same(deref.Type,source.owner){return fail("exact original sampled receiver dereference")}
    offset:=block.Instrs[2];offSpan:=p.SpanNode(source.offset)
    ov,ok:=value(offset,offSpan,types.Typ[types.Int]);tv:=info.Types[source.offset]
    if !ok||!common(offset)||offset.Op!=IRConst||offset.Symbol!=0||offset.Instance!=0||len(offset.Inputs)!=0||len(offset.Places)!=0||
        offset.Type!=f.Values[ov].Type||offset.Constant==nil||tv.Value==nil||offset.Constant.Kind()!=tv.Value.Kind()||
        offset.Constant.ExactString()!=tv.Value.ExactString(){return fail("exact checked literal cut offset")}
    call:=block.Instrs[3];callSpan:=p.SpanNode(source.call)
    result,ok:=value(call,callSpan,source.sig.Results().At(0).Type())
    ref,resolved:=b.Graph.Resolve(f.Instance,source.call.Fun)
    if !ok||!common(call)||call.Op!=IRCall||!resolved||ref.Kind!=typedIRDirectFunction||ref.Origin!=source.target||ref.Instance==0||
        ref.Signature==nil||!types.Identical(ref.Signature,source.target.Type())||ref.DynamicInterface||
        call.Instance!=ref.Instance||!symbol(call.Symbol)||b.functions[ref.Instance]!=call.Symbol||p.Symbols[call.Symbol].Object!=source.target||
        p.Symbols[call.Symbol].Kind!=IRSymbolFunc||p.Symbols[call.Symbol].Package!=f.Package||!same(p.Symbols[call.Symbol].Type,ref.Signature)||
        !same(call.Type,ref.Signature)||len(call.Inputs)!=2||call.Inputs[0]!=fv||call.Inputs[1]!=ov||len(call.Places)!=0||call.Constant!=nil||
        block.Term.Inputs[0]!=result||rv==ov||rv==result||fv==ov||fv==result||ov==result{return fail("exact ordered direct cut and sole returned result identity")}
    span:=func(s IRSpan)typedIRArchiveLocalIRSpan{return typedIRArchiveLocalIRSpan{Known:true,Start:s.Start,End:s.End}}
    return &typedIRFocusedRootCutScalarResult{Receiver:f.Receiver,ReceiverValue:rv,ReceiverPlace:rp,DerefPlace:deref.ID,FieldPlace:fp,FieldName:source.field.Name(),
        FieldOrdinal:source.ordinal,FieldValue:fv,OffsetValue:ov,OffsetConstant:offset.Constant.ExactString(),CutSymbol:call.Symbol,CutInstance:call.Instance,
        ReturnValue:result,FieldSpan:span(fieldSpan),CallSpan:span(callSpan),ReturnSpan:span(block.Term.Span)},nil
}
