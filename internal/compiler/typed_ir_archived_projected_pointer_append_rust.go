package compiler

// Actual original pointer append control for a checked projected receiver.
// The two key-aware interface headers and ordinary appender header are
// conditional input facts, not synthesized Go values. A separate owner
// factory/provider proof must establish them and the caller's nil dst.
// This core renders the original feasible IR and one explicit selected
// interface provider operation. Other original blocks remain explicit
// unsupported paths, never substituted by a rewritten source function.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
    "strings"
)

type typedIRArchivedProjectedPointerFieldSample struct{
    Field *types.Var
    Place IRPlaceID
    Receiver,Value IRValueID
    ReceiverLoad,Load,Consumer typedIRArchivedNilAppendGetIRPoint
    Fact typedIRCheckedProjectedFact
}
type typedIRArchivedProjectedPointerAppendIR struct{
    Status string
    Caller,Stats IRInstanceID
    Facts *typedIRCheckedProjectedCFGFacts
    Fields []typedIRArchivedProjectedPointerFieldSample
    ProviderCall,StatsCall typedIRArchivedNilAppendGetIRPoint
    ProviderSymbol IRSymbolID
    ReceiverValue,PointerValue,DestinationValue IRValueID
    Results []IRValueID
    KeySlot,PointerSlot,DestinationSlot,OldLenSlot,TailSlot,ErrorSlot IRSymbolID
    ErrorReturn,SuccessReturn IRBlockID
    RecordType IRTypeID
    ActiveValues []IRValueID
    ActiveSlots []IRSymbolID
    SourceAuthority bool
    source,p *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    storeAppend,stats *types.Func
    statsGuard *types.Const
    appender,keyAppender,keyReader *types.Var
    store *types.Named
    neutral bool
}

func typedIRArchivedProjectedPointerAppendIRFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    storeAppend,stats *types.Func,statsGuard *types.Const,appender,keyAppender,keyReader *types.Var,store *types.Named,
    neutral bool)(*typedIRArchivedProjectedPointerAppendIR,error){
    fail:=func(detail string)(*typedIRArchivedProjectedPointerAppendIR,error){return nil,fmt.Errorf("unproved actual projected pointer append source/IR: %s",detail)}
    if source==nil||p==nil||b==nil||b.Graph==nil||f==nil||f.Decl==nil||f.Decl.Body==nil||storeAppend==nil||stats==nil||statsGuard==nil||
        appender==nil||keyAppender==nil||keyReader==nil||appender==keyAppender||appender==keyReader||keyAppender==keyReader||store==nil||
        len(f.Params)!=3{return fail("actual selected source/frame and concrete ordinary appender roles")}
    x:=b.Graph.Instance(f.Instance)
    if x==nil||x.Origin==nil||x.Signature==nil||x.Signature.Recv()==nil||x.Package==nil||x.Package.Info==nil||x.Decl!=f.Decl||f.Body!=f.Decl.Body{
        return fail("same actual checked original pointer method")}
    if e:=typedIRArchivedNilAppendCheckPointerShape(x.Package,f.Decl,x.Origin,storeAppend,stats,appender,keyAppender,keyReader,store);e!=nil{return nil,e}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    errType:=types.Universe.Lookup("error").Type()
    sig:=x.Signature
    if sig.Params().Len()!=3||sig.Results().Len()!=2||!types.Identical(sig.Params().At(0).Type(),byteSlice)||
        !types.Identical(sig.Params().At(2).Type(),byteSlice)||!types.Identical(sig.Results().At(0).Type(),byteSlice)||
        !types.Identical(sig.Results().At(1).Type(),errType){return fail("actual key,nil-dst and byte/error signature")}
    for i,id:=range f.Params{
        if typedIRCheckedTupleSymbolFor(p,f,sig.Params().At(i),f.Params)!=id{return fail("actual same ordered original formal slots")}
    }
    record,ok:=types.Unalias(sig.Params().At(1).Type()).(*types.Named)
    if !ok{return fail("actual original named pointer record")}
    rec,ok:=record.Underlying().(*types.Struct)
    if !ok||rec.NumFields()!=3{return fail("actual three-field nominal pointer record")}
    for i,k:=range []types.BasicKind{types.Uint64,types.Uint32,types.Uint32}{
        if !types.Identical(rec.Field(i).Type(),types.Typ[k]){return fail("actual pointer record field types/order")}
    }
    recordType:=p.Symbols[f.Params[1]].Type
    if recordType==0||int(recordType)>=len(p.Types)||p.Types[recordType].Go!=record{return fail("same actual nominal pointer record type ID")}
    input:=typedIRCheckedProjectedCFGFactsInput{NilSliceParams:[]*types.Var{sig.Params().At(2)},
        InterfaceFields:[]typedIRCheckedProjectedInterfaceFieldInput{{keyAppender,true},{keyReader,true},{appender,false}},
        SequentialOwnerLease:true}
    facts,e:=typedIRCheckedProjectedCFGFactsFor(source,p,b,f,input,neutral)
    if e!=nil{return nil,e}
    // Reached CFG facts are conditional on the separately rejoined
    // concrete appender and nil caller input; no provider grant here.
    body:=f.Decl.Body.List
    branch:=body[2].(*ast.IfStmt)
    active:=branch.Body.List
    oldAssign:=active[0].(*ast.AssignStmt)
    callAssign:=active[1].(*ast.AssignStmt)
    call:=ast.Unparen(callAssign.Rhs[0]).(*ast.CallExpr)
    errGuard:=active[2].(*ast.IfStmt)
    zeroGuard:=active[3].(*ast.IfStmt)
    errReturn:=errGuard.Body.List[0].(*ast.ReturnStmt)
    yesReturn:=zeroGuard.Body.List[1].(*ast.ReturnStmt)
    reached:=map[IRBlockID]bool{}
    for _,id:=range facts.Reachable{if reached[id]||id==0{return fail("actual unique conditional reached blocks")};reached[id]=true}
    known:=map[IRBlockID]typedIRCheckedProjectedCFGBranch{}
    for _,row:=range facts.KnownBranches{known[row.Block]=row}
    findBranch:=func(stmt *ast.IfStmt)(IRBlockID,bool){
        var result IRBlockID
        for _,bb:=range f.Blocks[1:]{
            if bb.Term.Kind==IRBranch&&bb.Term.Span==source.SpanNode(stmt){
                if result!=0{return 0,false};result=bb.ID
            }
        }
        return result,result!=0&&reached[result]
    }
    for i,q:=range []*ast.IfStmt{body[0].(*ast.IfStmt),body[1].(*ast.IfStmt),branch,zeroGuard}{
        id,ok:=findBranch(q)
        fact,present:=known[id]
        if !ok||!present||fact.True!=(i>=2){return fail("actual conditional key-aware/appender/zero-length branch facts")}
    }
    errorBlock,ok:=findBranch(errGuard)
    if !ok{return fail("actual reached dynamic returned error branch")}
    if _,present:=known[errorBlock];present{return fail("actual dynamic returned error branch must remain unknown")}
    if len(f.Blocks[errorBlock].Term.Targets)!=2||!reached[f.Blocks[errorBlock].Term.Targets[0]]||!reached[f.Blocks[errorBlock].Term.Targets[1]]{
        return fail("both original dynamic error branches remain possible")
    }
    out:=&typedIRArchivedProjectedPointerAppendIR{Status:"checked_actual_conditional_pointer_append_source_ir_no_provider_authority",
        Caller:f.Instance,Facts:facts,KeySlot:f.Params[0],PointerSlot:f.Params[1],DestinationSlot:f.Params[2],RecordType:recordType,
        source:source,p:p,bindings:b,frame:f,storeAppend:storeAppend,stats:stats,statsGuard:statsGuard,appender:appender,keyAppender:keyAppender,keyReader:keyReader,store:store,neutral:neutral}
    info:=x.Package.Info
    old,_:=info.Defs[oldAssign.Lhs[0].(*ast.Ident)].(*types.Var)
    tail,_:=info.Defs[callAssign.Lhs[0].(*ast.Ident)].(*types.Var)
    errLocal,_:=info.Defs[callAssign.Lhs[1].(*ast.Ident)].(*types.Var)
    out.OldLenSlot=typedIRCheckedTupleSymbolFor(p,f,old,f.Locals)
    out.TailSlot=typedIRCheckedTupleSymbolFor(p,f,tail,f.Locals)
    out.ErrorSlot=typedIRCheckedTupleSymbolFor(p,f,errLocal,f.Locals)
    if out.OldLenSlot==0||out.TailSlot==0||out.ErrorSlot==0{return fail("actual selected original local slots")}
    c:=&typedIRArchivedNilAppendGetCensus{source:source,p:p,f:f,producers:map[IRValueID]typedIRArchivedNilAppendGetActualInstr{},
        consumed:map[typedIRStaticCallablePosition]bool{},places:map[IRPlaceID]bool{},blocks:map[IRBlockID]bool{},stores:map[IRSymbolID]typedIRStaticCallablePosition{}}
    evaluator:=&typedIRCheckedProjectedCFGEval{source:source,p:p,frame:f,producers:map[IRValueID]IRInstr{}}
    for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
        for _,v:=range i.Results{
            if v==0||c.producers[v].point.Block!=0{return fail("actual unique SSA producer")}
            c.producers[v]=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span},i}
            evaluator.producers[v]=i
        }
    }}
    pointFacts:=map[typedIRStaticCallablePosition][]typedIRCheckedProjectedFact{}
    for _,row:=range facts.Instructions{pointFacts[typedIRStaticCallablePosition{row.Block,row.Instruction}]=row.Inputs}
    provider,ok:=c.find(call,IRCallInterface)
    if !ok||!reached[provider.point.Block]||provider.op.Callee!=0||provider.op.Instance!=0||provider.op.Receiver!=IRReceiverInterface||
        len(provider.op.Inputs)!=3||len(provider.op.Results)!=2||len(provider.op.Places)!=0||provider.op.Symbol==0||
        int(provider.op.Symbol)>=len(p.Symbols)||provider.op.Type==0||int(provider.op.Type)>=len(p.Types)||provider.op.Spread||provider.op.Ellipsis||
        !types.Identical(c.typeOf(provider.op.Results[0]),byteSlice)||!types.Identical(c.typeOf(provider.op.Results[1]),errType){
        return fail("actual sole selected dynamic interface call and result pair")
    }
    selected:=info.Selections[ast.Unparen(call.Fun).(*ast.SelectorExpr)]
    ifaceMethod,ok:=selected.Obj().(*types.Func)
    ref,rok:=b.Graph.Resolve(f.Instance,call.Fun)
    if !ok||!rok||!ref.DynamicInterface||ref.Kind!=typedIRBoundMethod||ref.Origin==nil||b.Graph.interfaceMethodOrigin(ref.Origin)!=b.Graph.interfaceMethodOrigin(ifaceMethod)||ref.Selection!=selected||
        !types.Identical(ref.DeclaredReceiver,appender.Type())||ref.Signature==nil||!types.Identical(p.Types[provider.op.Type].Go,ref.Signature)||
        p.Symbols[provider.op.Symbol].Object!=b.Graph.interfaceMethodOrigin(ifaceMethod){return fail("actual exact selected interface method identity")}
    actualBinding:=false
    for _,row:=range b.interfaceMethods{
        if row.symbol==provider.op.Symbol&&row.origin==b.Graph.interfaceMethodOrigin(ifaceMethod)&&
            types.Identical(row.receiver,ref.DeclaredReceiver)&&types.Identical(row.signature,ref.Signature){if actualBinding{return fail("duplicate actual interface method binding")};actualBinding=true}
    }
    if !actualBinding{return fail("actual existing interface method symbol binding")}
    providerFacts:=pointFacts[typedIRStaticCallablePosition{provider.point.Block,provider.point.Instruction}]
    if len(providerFacts)!=3||providerFacts[0].Kind!=typedIRProjectedNonNilInterface||providerFacts[2].Kind!=typedIRProjectedNilSlice{
        return fail("actual conditional nonnil concrete appender and nil zero-bound destination")
    }
    if !c.load(provider.op.Inputs[1],call.Args[0],out.PointerSlot,provider.point.Block){return fail("actual forwarded original pointer formal sample")}
    view:=ast.Unparen(call.Args[1]).(*ast.SliceExpr)
    slice,ok:=c.producer(provider.op.Inputs[2],view,IRSliceView,byteSlice)
    if !ok||slice.point.Block!=provider.point.Block||slice.op.BoundMask!=3||len(slice.op.Inputs)!=3||len(slice.op.Places)!=0||
        !c.load(slice.op.Inputs[0],view.X,out.DestinationSlot,provider.point.Block)||
        !c.load(slice.op.Inputs[1],view.Low,out.OldLenSlot,provider.point.Block)||
        !c.load(slice.op.Inputs[2],view.High,out.OldLenSlot,provider.point.Block){return fail("actual exact original dst[oldLen:oldLen] evaluation")}
    lenCall:=ast.Unparen(oldAssign.Rhs[0]).(*ast.CallExpr)
    length,ok:=c.find(lenCall,IRLen)
    if !ok||len(length.op.Results)!=1||!c.length(length.op.Results[0],lenCall,"len",IRLen,out.DestinationSlot,length.point.Block)||
        !c.declareStore(oldAssign,oldAssign.Lhs[0],out.OldLenSlot,length.op.Results[0],length.point.Block,length.point.Instruction)||
        !c.declareStore(callAssign,callAssign.Lhs[0],out.TailSlot,provider.op.Results[0],provider.point.Block,provider.point.Instruction)||
        !c.declareStore(callAssign,callAssign.Lhs[1],out.ErrorSlot,provider.op.Results[1],provider.point.Block,provider.point.Instruction){return fail("actual original length and returned pair stores")}
    out.ProviderCall=provider.point
    out.ProviderSymbol=provider.op.Symbol
    out.ReceiverValue,out.PointerValue,out.DestinationValue=provider.op.Inputs[0],provider.op.Inputs[1],provider.op.Inputs[2]
    out.Results=append([]IRValueID(nil),provider.op.Results...)
    statsID,ok:=typedIRArchivedGetAppendStatsTarget(source,p,b,f,stats,statsGuard)
    if !ok{return fail("actual original selected disabled pointer statistics frame")}
    out.Stats=statsID
    statsStmt:=zeroGuard.Body.List[0]
    statsCall:=ast.Unparen(statsStmt.(*ast.ExprStmt).X).(*ast.CallExpr)
    statsInstr,ok:=c.find(statsCall,IRCall)
    if !ok||!reached[statsInstr.point.Block]{return fail("actual selected pointer statistics direct call")}
    statsActual,arg,ok:=typedIRArchivedGetAppendStatsCall(c,b,statsStmt,stats,statsID,statsInstr.point.Block)
    if !ok||!c.length(statsActual.op.Inputs[0],ast.Unparen(arg.Args[0]).(*ast.CallExpr),"len",IRLen,out.TailSlot,statsActual.point.Block){
        return fail("actual original selected pointer statistics length evaluation")
    }
    out.StatsCall=statsActual.point
    // The only reachable returns are the original explicit error and
    // oldLen==0 success returns. Rejoin actual sampled result slots.
    for _,bb:=range f.Blocks[1:]{
        if !reached[bb.ID]||bb.Term.Kind!=IRReturn{continue}
        switch bb.Term.Span{
        case source.SpanNode(errReturn):
            if out.ErrorReturn!=0{return fail("duplicate actual error return")}
            values,ok:=c.returnAt(errReturn,bb.ID)
            if !ok||!c.load(values[0],errReturn.Results[0],out.DestinationSlot,bb.ID)||!c.load(values[1],errReturn.Results[1],out.ErrorSlot,bb.ID){
                return fail("actual original dst and propagated error return")
            }
            out.ErrorReturn=bb.ID
        case source.SpanNode(yesReturn):
            if out.SuccessReturn!=0{return fail("duplicate actual success return")}
            values,ok:=c.returnAt(yesReturn,bb.ID)
            if !ok||!c.load(values[0],yesReturn.Results[0],out.TailSlot,bb.ID)||!c.zero(values[1],yesReturn.Results[1],errType,bb.ID){
                return fail("actual original returned appender slice and nil error")
            }
            out.SuccessReturn=bb.ID
        default:return fail("unproved additional reachable original return")
        }
    }
    if out.ErrorReturn==0||out.SuccessReturn==0{return fail("both actual return paths")}
    // Pin every active projected field sample and its sole checked use.
    receiver:=sig.Recv()
    owner:=types.Unalias(types.Unalias(receiver.Type()).(*types.Pointer).Elem()).(*types.Named)
    seeds:=map[*types.Var]typedIRCheckedProjectedFact{
        keyAppender:{Kind:typedIRProjectedNilInterface},keyReader:{Kind:typedIRProjectedNilInterface},appender:{Kind:typedIRProjectedNonNilInterface}}
    uses:=typedIRCheckedTupleUseCounts(f)
    ignored:=map[IRValueID]bool{}
    sampleCount:=map[*types.Var]int{}
    for _,bb:=range f.Blocks[1:]{if reached[bb.ID]{for j,i:=range bb.Instrs{
        if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1{continue}
        fact:=evaluator.fieldPlace(info,receiver,owner,seeds,i.Places[0])
        if fact.Kind==typedIRProjectedUnknown{continue}
        fieldPlace:=f.Places[i.Places[0]]
        receiverValue:=f.Places[fieldPlace.Parent].Base
        receiverLoad:=c.producers[receiverValue]
        field:=owner.Underlying().(*types.Struct).Field(fieldPlace.Field[0])
        value:=i.Results[0]
        if ignored[receiverValue]||ignored[value]||uses[receiverValue]!=1||uses[value]!=1||receiverLoad.point.Block!=bb.ID||receiverLoad.point.Instruction>=j{
            return fail("actual scoped unique projected receiver/field samples")
        }
        var consumer typedIRArchivedNilAppendGetIRPoint
        for k,op:=range bb.Instrs{
            for n,arg:=range op.Inputs{
                if arg!=value{continue}
                if consumer.Block!=0||k<=j{return fail("actual unique downstream projected interface sample use")}
                row:=pointFacts[typedIRStaticCallablePosition{bb.ID,k}]
                if len(row)<=n||row[n]!=fact{return fail("same actual conditional projected interface fact at use")}
                if op.Op==IRIsNil{
                    if len(op.Inputs)!=1||n!=0||len(op.Results)!=1||(op.Token!=token.EQL&&op.Token!=token.NEQ){return fail("actual checked projected nil predicate")}
                }else if op.Op==IRCallInterface{
                    if bb.ID!=out.ProviderCall.Block||k!=out.ProviderCall.Instruction||n!=0||field!=appender{return fail("actual only selected nonnil appender consumer")}
                }else{return fail("alternate projected interface use")}
                consumer=typedIRArchivedNilAppendGetIRPoint{bb.ID,k,op.Span}
            }
        }
        if consumer.Block==0{return fail("actual projected interface sample consumer")}
        ignored[receiverValue],ignored[value]=true,true
        sampleCount[field]++
        out.Fields=append(out.Fields,typedIRArchivedProjectedPointerFieldSample{field,i.Places[0],receiverValue,value,
            receiverLoad.point,typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span},consumer,fact})
    }}}
    if len(out.Fields)!=4||sampleCount[keyAppender]!=1||sampleCount[keyReader]!=1||sampleCount[appender]!=2{return fail("actual three checked interface tests and one selected receiver sample")}
    // All reached instructions are retained or explicitly classified by
    // the same exact provider/field slots. Unsupported inactive blocks
    // are accounted but never rendered as successful source work.
    allowedSlots:=map[IRSymbolID]bool{}
    for _,id:=range append(append([]IRSymbolID(nil),f.Params...),f.Results...){allowedSlots[id]=true}
    activeValues:=map[IRValueID]bool{}
    calls,statCalls:=0,0
    for _,bb:=range f.Blocks[1:]{if reached[bb.ID]{
        for j,i:=range bb.Instrs{
            pt:=typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span}
            if pt==out.ProviderCall{calls++}else if pt==out.StatsCall{statCalls++}else{
                switch i.Op{
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRLen,IRCap,IRIsNil,IRBinary,IRUnary,IRConvert,IRSliceView:
                default:return fail(fmt.Sprintf("unproved reached original projected operation %d",i.Op))
                }
            }
            for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){if !ignored[v]{activeValues[v]=true}}
            if i.Callee!=0{return fail("alternate reached indirect callable")}
            if i.Op==IRDeclare{allowedSlots[i.Symbol]=true}
            for _,id:=range i.Places{
                if slot:=evaluator.directSlot(id);slot!=0&&slot!=f.Receiver{allowedSlots[slot]=true}
            }
        }
        for _,v:=range bb.Term.Inputs{if ignored[v]{return fail("escaping projected interface value")};activeValues[v]=true}
    }}
    if calls!=1||statCalls!=1{return fail("complete selected actual provider/statistics call census")}
    for _,v:=range f.Values[1:]{if activeValues[v.ID]{out.ActiveValues=append(out.ActiveValues,v.ID)}}
    for _,id:=range append(append(append([]IRSymbolID(nil),f.Params...),f.Results...),f.Locals...){
        if allowedSlots[id]{out.ActiveSlots=append(out.ActiveSlots,id);delete(allowedSlots,id)}
    }
    if len(allowedSlots)!=0{return fail("unproved active local slot roster")}
    return out,nil
}

type typedIRProjectedPointerAppendLowerRust struct{
    typedIRProjectedGetAppendLowerRust
    neutralPointerEnum string
}
type typedIRProjectedPointerAppendRustReceipt struct{
    Instance IRInstanceID `json:"actual_generated_pointer_append_instance"`
    ProviderSymbol IRSymbolID `json:"actual_selected_interface_appender_symbol"`
    ProviderCall typedIRArchivedNilAppendGetIRPoint `json:"actual_selected_provider_call"`
    Stats IRInstanceID `json:"actual_generated_pointer_statistics_instance"`
    Reached,Unsupported []IRBlockID
    ConditionalOnly bool
    WitnessPrivate bool
    RustSHA256 string
}

// Private common feasible-block emitter. The caller must already rejoin
// the same concrete owner factory/interface role proof and the exact
// selected nil-destination pointer caller. The source-semantic projection
// is bounded to that owner; no material Go interface object is fabricated.
// A selected interface field sample is specialized only at its exact nil
// predicate or the proved concrete provider operation.
func typedIRProjectedPointerAppendRustCore(e irRustEmitter,proof *typedIRArchivedProjectedPointerAppendIR,
    capacity *typedIRArchivedNilByteSpreadCapacity,record *typedIRProjectedGetAppendRecordRust,otherRoot *typedIRArchivedCheckedSingletonErrorIR,
    lower typedIRProjectedPointerAppendLowerRust)(string,*typedIRProjectedPointerAppendRustReceipt,error){
    fail:=func(detail string)(string,*typedIRProjectedPointerAppendRustReceipt,error){return "",nil,fmt.Errorf("unproved projected pointer append Rust: %s",detail)}
    if proof==nil||proof.SourceAuthority||proof.Status!="checked_actual_conditional_pointer_append_source_ir_no_provider_authority"||
        proof.source==nil||proof.p==nil||proof.bindings==nil||proof.frame==nil||proof.Facts==nil||
        !proof.Facts.ConditionalOnly||proof.Facts.SourceAuthority||e.p!=proof.p||e.interfaces==nil||
        proof.neutral!=lower.neutral||!lower.checkPointer()||record==nil||record.Type!=proof.RecordType||
        lower.neutral&&!typedIROwnedLifecycleRustIdent(lower.neutralPointerEnum)||!lower.neutral&&lower.neutralPointerEnum!=""{
        return fail("same actual checked conditional frame and explicit lower provider")}
    f:=proof.frame
    e.fn=f
    fresh,err:=typedIRArchivedProjectedPointerAppendIRFor(proof.source,proof.p,proof.bindings,f,proof.storeAppend,proof.stats,proof.statsGuard,
        proof.appender,proof.keyAppender,proof.keyReader,proof.store,proof.neutral)
    if err!=nil{return "",nil,err}
    if !reflect.DeepEqual(fresh,proof){return fail("recomputed exact actual pointer source/IR and conditional paths")}
    if len(f.Params)!=3||len(f.Results)!=2||f.Params[0]!=proof.KeySlot||f.Params[1]!=proof.PointerSlot||f.Params[2]!=proof.DestinationSlot||
        int(record.Type)>=len(e.p.Types)||record.Type==0||len(record.Fields)!=3{return fail("actual typed original pointer formal and result pair")}
    shape,ok:=e.memoryShape(record.Type)
    nominal,nok:=e.p.Types[record.Type].Go.(*types.Named)
    if !ok||!nok||shape.Kind!=IRTypeStruct||len(shape.Fields)!=3{return fail("actual common pointer record shape")}
    st,ok:=nominal.Underlying().(*types.Struct)
    if !ok||st.NumFields()!=3{return fail("actual ordered checked pointer record")}
    rt,err:=e.rustType(record.Type)
    if err!=nil{return "",nil,err}
    if rt!=record.RustType||rt!="crate::go_memory_types::"+e.memoryRecordName(record.Type){return fail("actual common Go record carrier")}
    for i,k:=range []types.BasicKind{types.Uint64,types.Uint32,types.Uint32}{
        field:=shape.Fields[i]
        if field.Type==0||int(field.Type)>=len(e.p.Types)||!types.Identical(st.Field(i).Type(),types.Typ[k])||
            !types.Identical(e.p.Types[field.Type].Go,types.Typ[k])||field.Name!=st.Field(i).Name()||
            record.Fields[i]!=e.memoryFieldName(i,field.Name){return fail("same ordered actual pointer record fields")}
    }
    grow,err:=typedIRProjectedGetAppendCapacityRust(e,proof.source,capacity,lower.valueMaximum)
    if err!=nil{return "",nil,err}
    other:=""
    if lower.neutral{
        if otherRoot==nil{return fail("actual neutral selected concrete appender error role")}
        other,err=typedIRProjectedGetAppendRootRust(e,proof.source,proof.bindings,otherRoot)
        if err!=nil{return "",nil,err}
    }else if otherRoot!=nil{return fail("no invented archived provider error identity")}

    type point struct{block IRBlockID;instruction int}
    skip:=map[point]bool{}
    predicates:=map[point]typedIRArchivedProjectedPointerFieldSample{}
    for _,row:=range proof.Fields{
        r,l,k:=point{row.ReceiverLoad.Block,row.ReceiverLoad.Instruction},point{row.Load.Block,row.Load.Instruction},point{row.Consumer.Block,row.Consumer.Instruction}
        if skip[r]||skip[l]{return fail("distinct exact projected source field producers")}
        skip[r],skip[l]=true,true
        consumer:=f.Blocks[k.block].Instrs[k.instruction]
        if consumer.Op==IRIsNil{
            if _,exists:=predicates[k];exists{return fail("distinct exact projected nil predicates")}
            predicates[k]=row
        }else if consumer.Op!=IRCallInterface||row.Consumer!=proof.ProviderCall||row.Value!=proof.ReceiverValue{
            return fail("alternate projected interface consumer")}
    }
    if len(predicates)!=3||len(skip)!=8{return fail("actual three projected nil guards and one selected receiver")}
    active:=map[IRBlockID]bool{}
    for _,id:=range proof.Facts.Reachable{active[id]=true}
    seenSlots:=map[IRSymbolID]bool{f.Receiver:true}
    params:=[]string{"projected_owner: &crate::go_native_local_resource::LocalResourceProjectedRef<'_, crate::"+lower.stateModule+"::"+lower.stateType+">"}
    for j,id:=range f.Params{
        row,err:=e.symbolRow(id);if err!=nil{return "",nil,err}
        rust,err:=e.rustType(row.Type);if err!=nil{return "",nil,err}
        want:="crate::go_memory::Slice<u8>";if j==1{want=record.RustType}
        if rust!=want{return fail("actual checked ordered pointer helper formal carriers")}
        params=append(params,"mut "+e.local(id)+": "+rust)
    }
    params=append(params,"projected_witness: crate::"+lower.providerModule+"::"+lower.witnessType)
    returns:=[]string{}
    for _,id:=range f.Results{row,err:=e.symbolRow(id);if err!=nil{return "",nil,err};rt,err:=e.rustType(row.Type);if err!=nil{return "",nil,err};returns=append(returns,rt)}
    if !reflect.DeepEqual(returns,[]string{"crate::go_memory::Slice<u8>","crate::go_interface::InterfaceValue"}){return fail("actual pointer helper result carriers")}
    var out strings.Builder
    fmt.Fprintf(&out,"pub(crate) fn %s(%s) -> %s {\n",e.unqualified(f.Symbol),strings.Join(params,", "),irResultType(returns))
    fmt.Fprintf(&out,"assert!(%s.is_nil(), \"unsupported nonnil projected pointer destination\");\nlet projected_key = %s.clone();\n",
        e.local(proof.DestinationSlot),e.local(proof.KeySlot))
    out.WriteString("let mut selected_pointer_witness = Some(projected_witness);\n")
    for _,id:=range f.Params{
        seenSlots[id]=true
        init,handled,err:=e.memorySlotInit(id,e.local(id));if err!=nil{return "",nil,err}
        if handled{fmt.Fprintf(&out,"let mut %s = %s;\n",e.local(id),init)}
    }
    for _,id:=range proof.ActiveSlots{
        if seenSlots[id]{continue}
        seenSlots[id]=true
        row,err:=e.symbolRow(id);if err!=nil{return "",nil,err}
        if row.Global{return fail("unexpected active projected global slot")}
        rust,err:=e.rustType(row.Type);if err!=nil{return "",nil,err}
        z,err:=e.zero(row.Type);if err!=nil{return "",nil,err}
        init,handled,err:=e.memorySlotInit(id,z);if err!=nil{return "",nil,err}
        if handled{fmt.Fprintf(&out,"let mut %s: crate::go_memory::Place<%s> = %s;\n",e.local(id),rust,init)}else{
            fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.local(id),rust,z)
        }
    }
    for _,id:=range proof.ActiveValues{
        if id==0||int(id)>=len(f.Values){return fail("actual active value ID")}
        row:=f.Values[id]
        rust,err:=e.rustType(row.Type);if err!=nil{return "",nil,err}
        z,err:=e.zero(row.Type);if err!=nil{return "",nil,err}
        fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.value(id),rust,z)
    }
    provider:=point{proof.ProviderCall.Block,proof.ProviderCall.Instruction}
    stats:=point{proof.StatsCall.Block,proof.StatsCall.Instruction}
    calls,statsCalls,predCount:=0,0,0
    fmt.Fprintf(&out,"let mut pc: u32 = %d;\nloop { match pc {\n",f.Entry)
    for _,block:=range f.Blocks[1:]{
        fmt.Fprintf(&out,"%d => {\n",block.ID)
        if !active[block.ID]{
            out.WriteString("panic!(\"unsupported projected inactive pointer append source path\");\n}\n")
            continue
        }
        for j,i:=range block.Instrs{
            pt:=point{block.ID,j};e.block,e.instructionIndex=block.ID,j
            if skip[pt]{continue}
            if row,ok:=predicates[pt];ok{
                if i.Op!=IRIsNil||len(i.Inputs)!=1||i.Inputs[0]!=row.Value||len(i.Results)!=1||
                    (i.Token!=token.EQL&&i.Token!=token.NEQ){return fail("same actual checked interface nil predicate")}
                // Header presence comes from the separately qualified
                // actual selected owner field-role profile, not a fake
                // Go dynamic interface or an omitted source branch.
                truth:=row.Fact.Kind==typedIRProjectedNilInterface
                if i.Token==token.NEQ{truth=!truth}
                fmt.Fprintf(&out,"%s = %t;\n",e.value(i.Results[0]),truth)
                predCount++;continue
            }
            if pt==provider{
                if i.Op!=IRCallInterface||i.Symbol!=proof.ProviderSymbol||
                    !reflect.DeepEqual(i.Inputs,[]IRValueID{proof.ReceiverValue,proof.PointerValue,proof.DestinationValue})||
                    !reflect.DeepEqual(i.Results,proof.Results){return fail("same actual checked dynamic appender call")}
                dst,ptr:=e.value(proof.DestinationValue),e.value(proof.PointerValue)
                fmt.Fprintf(&out,"assert!(%s.is_nil(), \"unsupported nonnil selected concrete appender destination\");\nlet witness = selected_pointer_witness.take().expect(\"missing exact pointer witness\");\nlet raw_ptr = %s;\n",
                    dst,record.toRaw(lower.providerModule,lower.rawPointerType,ptr))
                // The private original key and witness are provider
                // custody, not extra Go ReadUnsafeAppend arguments.
                fmt.Fprintf(&out,"let raw_append = projected_owner.with_state(|state| crate::go_native_visible_byte_input::with_visible_readonly_bytes(&projected_key, %dusize, |visible| crate::%s::%s(state, visible, raw_ptr, witness, %dusize))).expect(\"unsupported selected concrete appender owner\");\n",
                    lower.keyMaximum,lower.providerModule,lower.pointerFunction,lower.valueMaximum)
                if lower.neutral{
                    fmt.Fprintf(&out,"match raw_append {\ncrate::go_native_owned_resource_lifecycle::Outcome::Success(crate::%s::%s::Found{bytes}) => { assert!(bytes.len() <= %dusize, \"unsupported selected appender value bound\"); %s = (%s).clone().append_values(bytes, %s); %s = crate::go_interface::InterfaceValue::default(); },\n",
                        lower.providerModule,lower.neutralPointerEnum,lower.valueMaximum,e.value(i.Results[0]),dst,grow,e.value(i.Results[1]))
                    fmt.Fprintf(&out,"crate::go_native_owned_resource_lifecycle::Outcome::Success(crate::%s::%s::Other) => { %s = crate::go_memory::Slice::<u8>::default(); %s = %s; },\n",
                        lower.providerModule,lower.neutralPointerEnum,e.value(i.Results[0]),e.value(i.Results[1]),other)
                    out.WriteString("_ => panic!(\"unsupported selected appender effect\"),\n}\n")
                }else{
                    out.WriteString("let bytes = match raw_append { crate::go_native_owned_resource_lifecycle::Outcome::Success(observed) => observed, _ => panic!(\"unsupported selected appender effect\"), };\n")
                    fmt.Fprintf(&out,"assert!(bytes.len() <= %dusize, \"unsupported selected appender value bound\");\n%s = (%s).clone().append_values(bytes, %s);\n%s = crate::go_interface::InterfaceValue::default();\n",
                        lower.valueMaximum,e.value(i.Results[0]),dst,grow,e.value(i.Results[1]))
                }
                calls++;continue
            }
            if pt==stats{
                if i.Op!=IRCall||i.Instance!=proof.Stats||i.Callee!=0||len(i.Results)!=0{return fail("same actual generated disabled pointer statistics call")}
                statsCalls++
            }else{
                switch i.Op{
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRLen,IRCap,IRIsNil,IRBinary,IRUnary,IRConvert,IRSliceView:
                default:return fail("unproved active pointer original operation")
                }
            }
            code,err:=e.instruction(i);if err!=nil{return "",nil,err}
            out.WriteString(code);out.WriteByte('\n')
        }
        if block.Term.Kind==IRReturn{
            out.WriteString("assert!(selected_pointer_witness.is_none(), \"unconsumed exact pointer witness\");\n")
        }
        code,err:=e.terminator(block.Term);if err!=nil{return "",nil,err}
        out.WriteString(code);out.WriteString("}\n")
    }
    out.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n} }\n}\n")
    if calls!=1||statsCalls!=1||predCount!=3{return fail("complete actual selected provider, statistics and interface predicate rendering")}
    code:=out.String()
    return code,&typedIRProjectedPointerAppendRustReceipt{Instance:f.Instance,ProviderSymbol:proof.ProviderSymbol,
        ProviderCall:proof.ProviderCall,Stats:proof.Stats,Reached:append([]IRBlockID(nil),proof.Facts.Reachable...),
        Unsupported:append([]IRBlockID(nil),proof.Facts.Infeasible...),ConditionalOnly:true,WitnessPrivate:true,
        RustSHA256:typedIRManualDigest([]byte(code))},nil
}
