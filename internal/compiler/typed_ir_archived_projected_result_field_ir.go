package compiler

// Nonemitting rejoin of a checked projected-result source shape to one
// complete actual combined original CFG. Only a sole named local record
// result and exact field-place reads are admitted, on the nil edge of
// the paired trailing error guard. This cannot fabricate a full record,
// install a hand provider, compare arbitrary Go errors or authorize a
// new renderer/effect. The active final binding must separately prove
// the lower ABI, raw field semantics and actual original error roles.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRArchivedProjectedFieldIRSite struct {
    Source IRSpan
    Block IRBlockID
    Instruction int
    Place IRPlaceID
    Result IRValueID
}

type typedIRArchivedProjectedResultFieldIR struct {
    Status string
    Caller IRInstanceID
    Callee IRInstanceID
    CallSource IRSpan
    CallBlock IRBlockID
    CallInstruction int
    RecordResult IRValueID
    ErrorResult IRValueID
    MethodValue IRValueID
    MethodBlock IRBlockID
    MethodInstruction int
    ReceiverValue IRValueID
    RecordSlot IRSymbolID
    ErrorSlot IRSymbolID
    GuardBlock IRBlockID
    NilSuccessor IRBlockID
    NonnilSuccessor IRBlockID
    FieldReads []typedIRArchivedProjectedFieldIRSite
    source *IRProgram
    program *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    checked *typedIRArchivedProjectedResultFieldSource
}

func typedIRArchivedProjectedResultFieldIRFor(source *IRProgram, entry *typedIROwnedV11EntryIRReport, checked *typedIRArchivedProjectedResultFieldSource, adapterID string)(*typedIRArchivedProjectedResultFieldIR,error){
    fail:=func(reason string)(*typedIRArchivedProjectedResultFieldIR,error){return nil,fmt.Errorf("unproved actual projected result field IR: %s",reason)}
    if source==nil||source.Compiler==nil||entry==nil||entry.Status!="complete_combined_cfg_observation_not_execution"||
        entry.scratch==nil||entry.bindings==nil||entry.bindings.Program!=entry.scratch||
        !typedIROwnedArchivedCombinedIRScope(entry.scratch,entry.bindings,source)||checked==nil||
        checked.Status!="checked_projected_field_source_after_returning_error_guard_only_no_ir_or_provider_authority"||
        checked.function==nil||checked.operation==nil||adapterID==""{return fail("exact actual combined original graph and checked source projection")}
    return typedIRArchivedProjectedResultFieldIRCore(source,entry.scratch,entry.bindings,checked,adapterID,false)
}

// Distinct ordinary checked neutral source/IR observation. The actual
// lower source function remains expanded; this never claims a hand cut,
// archived startup scope, or emitted/runtime equivalence.
func typedIRNeutralProjectedResultFieldIRFor(p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedProjectedResultFieldSource,lowerID string)(*typedIRArchivedProjectedResultFieldIR,error){
    fail:=func()(*typedIRArchivedProjectedResultFieldIR,error){return nil,fmt.Errorf("unproved ordinary neutral projected result field IR transaction")}
    if p==nil||p.Compiler==nil||p.archiveSource!=nil||p.ownedV7!=nil||p.manualPlan!=nil||p.manualOrdinaryResources!=nil||
        p.manualResourcePlan!=nil||p.manualLocalResourcePlan!=nil||p.selectedSourceDispositions!=nil||
        b==nil||b.Program!=p||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.selectedSourceProgram!=nil||
        b.Graph.manualPlan!=nil{return fail()}
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    return typedIRArchivedProjectedResultFieldIRCore(p,p,b,checked,lowerID,true)
}

func typedIRArchivedProjectedResultFieldIRCore(source,p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedProjectedResultFieldSource,lowerID string,neutral bool)(*typedIRArchivedProjectedResultFieldIR,error){
    fail:=func(reason string)(*typedIRArchivedProjectedResultFieldIR,error){return nil,fmt.Errorf("unproved actual projected result field IR: %s",reason)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||checked==nil||
        checked.Status!="checked_projected_field_source_after_returning_error_guard_only_no_ir_or_provider_authority"||
        checked.function==nil||checked.operation==nil||lowerID==""{return fail("same actual checked source projection and IR registry")}
    q:=b.Graph
    if q.expanded!=len(q.instances){return fail("complete same actual graph registry")}
    if neutral{
        if source!=p||q.archiveCutObservation!=nil||q.selectedSourceProgram!=nil||q.manualPlan!=nil{return fail("distinct actual ordinary neutral graph")}
    }else if q.selectedSourceProgram!=source||q.archiveCutObservation==nil{return fail("actual combined original archived registry")}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if candidate==nil||candidate.Decl!=checked.function{continue}
        if f!=nil||candidate.InitOwner||candidate.Closure!=0||candidate.Instance==0||!neutral&&q.archiveCutObservation.seen[candidate.Instance]!=""{return fail("unique generated original caller frame")}
        f=candidate
    }
    if f==nil||f.Body!=checked.function.Body||len(f.Captures)!=0||len(f.CapturedCells)!=0{return fail("actual original source caller frame")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    inst:=q.Instance(f.Instance)
    if inst==nil||inst.Decl!=checked.function||inst.Package==nil||inst.Package.Info==nil{return fail("same checked caller instance")}
    info:=inst.Package.Info
    singletons:=[]*types.Var{}
    for _,st:=range checked.singletonGuards{
        if st==nil{return fail("actual source singleton guards")}
        cond,ok:=st.Cond.(*ast.BinaryExpr);if !ok{return fail("actual source singleton guard condition")}
        var obj types.Object
        switch e:=cond.Y.(type){case *ast.Ident:obj=info.Uses[e];case *ast.SelectorExpr:obj=info.Uses[e.Sel]}
        v,ok:=obj.(*types.Var);if !ok{return fail("actual source singleton guard object")}
        singletons=append(singletons,v)
    }
    rechecked,e:=typedIRArchivedProjectedResultFieldSourceFor(info,checked.function,checked.operation,checked.record,checked.field,singletons)
    if e!=nil||!reflect.DeepEqual(rechecked,checked){return fail("same actual source checker identities and complete field/guard census")}
    ref,ok:=q.Resolve(f.Instance,checked.call.Fun)
    if !ok||ref.Origin!=checked.operation||ref.DynamicInterface||ref.Instance==0{return fail("exact selected lower source origin and graph instance")}
    if neutral{
        target:=q.Instance(ref.Instance);frame:=p.Function(b.functions[ref.Instance])
        if target==nil||target.External||target.Origin!=checked.operation||target.Decl==nil||target.Decl.Body==nil||frame==nil||
            frame.Instance!=target.ID||frame.Decl!=target.Decl||frame.Body!=target.Decl.Body||frame.ManualAdapter!=0{return fail("actual ordinary lower source body remains generated in this observation")}
        sp:=source.SpanNode(target.Decl)
        row,e:=typedIRDiagnosticDeclarationFor(source,sp.File,target.Decl)
        if e!=nil||row.ID!=lowerID||row.origin!=checked.operation{return fail("exact independent neutral lower source declaration identity")}
    }else if q.archiveCutObservation.seen[ref.Instance]!=lowerID{return fail("exact selected lower hand origin and graph instance")}
    callSpan:=source.SpanNode(checked.call)
    guardSpan:=source.SpanNode(checked.errorGuard)
    condSpan:=source.SpanNode(checked.errorGuard.Cond)
    if callSpan.File==0||callSpan.End<=callSpan.Start||guardSpan.File!=callSpan.File||condSpan.File!=callSpan.File{return fail("actual original physical source spans")}
    var call IRInstr
    var callBlock IRBlockID
    callIndex:=-1
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRCall||i.Span!=callSpan{continue}
        if callIndex>=0{return fail("unique actual direct producer call")}
        call,callBlock,callIndex=i,block.ID,j
    }}
    if callIndex<0||len(call.Results)!=2||call.Closure!=0||call.Spread||call.Ellipsis||len(call.Places)!=0||
        len(call.SelectCases)!=0||len(call.FieldPath)!=0||call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||
        !types.Identical(typedIRMethodSiteValueType(p,f,call.Results[0]),checked.record)||
        !types.Identical(typedIRMethodSiteValueType(p,f,call.Results[1]),checked.errorLocal.Type()){return fail("exact actual original checked record/error producer result pair")}
    sig,_:=checked.operation.Type().(*types.Signature)
    if sig==nil||ref.Signature==nil||!types.Identical(sig,ref.Signature){return fail("actual checked producer signature")}
    if call.Type==0||int(call.Type)>=len(p.Types)||!types.Identical(typedIRStockCallableSignature(p.Types[call.Type].Go),ref.Signature)||
        len(call.Inputs)!=sig.Params().Len(){return fail("actual checked normalized argument/signature shape")}
    var methodValue,receiverValue IRValueID
    var methodBlock IRBlockID
    methodInstruction:=-1
    if sig.Recv()!=nil{
        // Ordinary concrete bound-method calls carry their exact callee
        // in the evaluated MethodRef; unlike authenticated native direct
        // receiver calls they intentionally leave Instance/Symbol zero.
        // Native receiver admission is a different proof and is refused.
        if ref.Kind!=typedIRBoundMethod||call.Instance!=0||call.Symbol!=0||call.Callee==0{return fail("ordinary actual bound-method callable form, not a native receiver direct call")}
        producer,pb,pi,ok:=typedIRManualMethodValueProducer(f,call.Callee)
        if !ok||call.Callee==0||pb!=callBlock||pi>=callIndex||producer.Op!=IRMethodRef||producer.Instance!=ref.Instance||
            producer.Symbol==0||int(producer.Symbol)>=len(p.Symbols)||p.Symbols[producer.Symbol].Object!=checked.operation||
            len(producer.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,producer.Inputs[0]),ref.DeclaredReceiver){return fail("exact immediate method-value producer")}
        methodValue,receiverValue,methodBlock,methodInstruction=call.Callee,producer.Inputs[0],pb,pi
        uses:=0
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            for _,v:=range i.Inputs{if v==call.Callee{uses++}}
            if i.Callee==call.Callee{uses++}
        };for _,v:=range block.Term.Inputs{if v==call.Callee{uses++}}}
        for _,place:=range f.Places[1:]{if place.Base==call.Callee||place.Index==call.Callee{uses++}}
        if uses!=1{return fail("actual sole producer callable use")}
    }else if ref.Kind!=typedIRDirectFunction||call.Instance!=ref.Instance||call.Callee!=0||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||p.Symbols[call.Symbol].Object!=checked.operation{return fail("exact direct original function producer")}
    expectedErrors:=map[IRSpan]bool{}
    duplicate:=false
    ast.Inspect(checked.function.Body,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident)
        if !ok||info.Uses[id]!=checked.errorLocal{return true}
        span:=source.SpanNode(id)
        if span.File!=callSpan.File||span.End<=span.Start||expectedErrors[span]{duplicate=true}else{expectedErrors[span]=true}
        return true
    })
    if duplicate||len(expectedErrors)==0{return fail("actual distinct source error local use census")}
    out,e:=typedIRArchivedProjectedResultFieldIRSlots(source,p,b,f,checked,ref.Instance,call,callBlock,callIndex,guardSpan,condSpan,info.TypeOf(checked.errorGuard.Cond),expectedErrors)
    if e!=nil{return nil,e}
    out.MethodValue,out.ReceiverValue,out.MethodBlock,out.MethodInstruction=methodValue,receiverValue,methodBlock,methodInstruction
    if neutral{out.Status="checked_actual_ordinary_neutral_projected_field_after_nil_edge_ir_only_no_provider_authority"}
    return out,nil
}

// Comparisons in a Go condition retain their actual checked boolean type.
// The shared lowerer intentionally preserves predeclared or untyped bool;
// accept only the exact current source type, not arbitrary boolean-like types.
func typedIRArchivedProjectedCheckedBooleanType(expected,actual types.Type)bool{
    return expected!=nil&&actual!=nil&&
        (types.Identical(expected,types.Typ[types.Bool])||types.Identical(expected,types.Typ[types.UntypedBool]))&&
        types.Identical(expected,actual)
}

func typedIRArchivedProjectedResultFieldIRSlots(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,checked *typedIRArchivedProjectedResultFieldSource,callee IRInstanceID,call IRInstr,callBlock IRBlockID,callIndex int,guardSpan,condSpan IRSpan,checkedConditionType types.Type,expectedErrors map[IRSpan]bool)(*typedIRArchivedProjectedResultFieldIR,error){
    fail:=func(reason string)(*typedIRArchivedProjectedResultFieldIR,error){return nil,fmt.Errorf("unproved actual projected result slot/edge IR: %s",reason)}
    if source==nil||p==nil||b==nil||b.Program!=p||f==nil||checked==nil||checked.recordLocal==nil||checked.errorLocal==nil||
        checked.field==nil||callBlock==0||int(callBlock)>=len(f.Blocks)||callIndex<0||callIndex>=len(f.Blocks[callBlock].Instrs)||
        !reflect.DeepEqual(call,f.Blocks[callBlock].Instrs[callIndex])||len(call.Results)!=2||call.Results[0]==0||call.Results[1]==0||
        call.Results[0]==call.Results[1]||int(call.Results[0])>=len(f.Values)||int(call.Results[1])>=len(f.Values){return fail("actual paired original producer and private registry")}
    rv,ev:=call.Results[0],call.Results[1]
    out:=&typedIRArchivedProjectedResultFieldIR{Status:"checked_actual_combined_projected_field_after_nil_edge_ir_only_no_provider_authority",
        Caller:f.Instance,Callee:callee,CallSource:call.Span,CallBlock:callBlock,CallInstruction:callIndex,RecordResult:rv,ErrorResult:ev,
        source:source,program:p,bindings:b,frame:f,checked:checked}
    for _,id:=range f.Locals{
        if id==0||int(id)>=len(p.Symbols){return fail("actual local symbol roster")}
        s:=p.Symbols[id]
        var dst *IRSymbolID
        switch s.Object{case checked.recordLocal:dst=&out.RecordSlot;case checked.errorLocal:dst=&out.ErrorSlot}
        if dst==nil{continue}
        if *dst!=0||s.Global||s.External||s.Type==0||int(s.Type)>=len(p.Types)||
            !types.Identical(p.Types[s.Type].Go,s.Object.Type()){return fail("unique exact local result slot")}
        *dst=id
    }
    if out.RecordSlot==0||out.ErrorSlot==0||out.RecordSlot==out.ErrorSlot{return fail("both exact fresh local result slots")}
    for _,id:=range append(append(append([]IRSymbolID{},f.Params...),f.Results...),f.Receiver){
        if id==out.RecordSlot||id==out.ErrorSlot{return fail("local result slots not parameter/receiver/return alias")}
    }
    recordPlaces,errorPlaces,fieldPlaces:=map[IRPlaceID]bool{},map[IRPlaceID]bool{},map[IRPlaceID]bool{}
    for j,place:=range f.Places[1:]{
        id:=IRPlaceID(j+1)
        if place.ID!=id||place.Base==rv||place.Index==rv||place.Base==ev||place.Index==ev{return fail("actual paired producer cannot become a place base/index")}
        if place.Symbol!=out.RecordSlot&&place.Symbol!=out.ErrorSlot{continue}
        if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type==0||int(place.Type)>=len(p.Types){return fail("exact local result symbol place")}
        if place.Symbol==out.RecordSlot{
            if !types.Identical(p.Types[place.Type].Go,checked.record){return fail("actual source record slot type")}
            recordPlaces[id]=true
        }else{
            if !types.Identical(p.Types[place.Type].Go,checked.errorLocal.Type()){return fail("actual source error slot type")}
            errorPlaces[id]=true
        }
    }
    expectedFields:=map[IRSpan]bool{}
    for _,sel:=range checked.selectors{
        span:=source.SpanNode(sel)
        if span.File==0||span.End<=span.Start||expectedFields[span]{return fail("unique physical checked field selectors")}
        expectedFields[span]=true
    }
    for j,place:=range f.Places[1:]{
        id:=IRPlaceID(j+1)
        if errorPlaces[place.Parent]{return fail("derived error result slot place")}
        if !recordPlaces[place.Parent]{continue}
        if place.Kind!=IRPlaceField||place.Symbol!=0||place.Base!=0||place.Index!=0||len(place.Field)!=1||place.Field[0]!=checked.FieldIndex||
            place.Type==0||int(place.Type)>=len(p.Types)||!types.Identical(p.Types[place.Type].Go,checked.field.Type())||
            !expectedFields[place.Span]{return fail("only exact checked direct field-place projection")}
        fieldPlaces[id]=true
    }
    for _,place:=range f.Places[1:]{if fieldPlaces[place.Parent]{return fail("projected scalar field must not have a derived place")}}
    if len(recordPlaces)==0||len(errorPlaces)==0||len(fieldPlaces)!=len(expectedFields){return fail("actual complete projected place census")}

    type slotSite struct{block IRBlockID;index int}
    var recordStore,errorStore slotSite
    recordStores,errorStores,recordDecls,errorDecls:=0,0,0,0
    assignSpan:=source.SpanNode(checked.assignment)
    if assignSpan.File==0||assignSpan.End<=assignSpan.Start{return fail("actual physical local result assignment")}
    fieldUses:=map[IRPlaceID]int{}
    recordUses,errorUses:=map[IRPlaceID]int{},map[IRPlaceID]int{}
    errorLoads:=map[IRValueID]slotSite{}
    errorLoadSpans:=map[IRValueID]IRSpan{}
    actualErrors:=map[IRSpan]bool{}
    actualFields:=map[IRSpan]bool{}
    var guardValue IRValueID
    guardTests:=0
    var guardTest slotSite
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if len(i.SelectCases)!=0||i.Op==IRGo||i.Op==IRGoMethod||i.Op==IRGoClosure||i.Op==IRGoIndirect||i.Op==IRMakeClosure||i.Op==IRDefer{return fail("no asynchronous/captured result observation")}
        if i.Symbol==out.RecordSlot||i.Symbol==out.ErrorSlot{
            if i.Op!=IRDeclare||i.Span!=assignSpan||len(i.Places)!=0||len(i.Inputs)!=0||len(i.Results)!=0||
                i.Type!=p.Symbols[i.Symbol].Type{return fail("result symbol used outside exact local declaration/place")}
            if i.Symbol==out.RecordSlot{recordDecls++}else{errorDecls++}
        }
        for _,v:=range i.Results{
            if (v==rv||v==ev)&&(block.ID!=callBlock||j!=callIndex){return fail("paired original result defined outside exact producer")}
        }
        for _,v:=range i.Inputs{
            if v!=rv&&v!=ev{continue}
            if i.Op!=IRStore||len(i.Inputs)!=1||len(i.Places)!=1||v==rv&&!recordPlaces[i.Places[0]]||v==ev&&!errorPlaces[i.Places[0]]{return fail("paired original result must only enter its exact local store")}
        }
        if i.Callee==rv||i.Callee==ev{return fail("paired result used as callable")}
        for _,place:=range i.Places{
            if recordPlaces[place]{
                recordUses[place]++
                if i.Op!=IRStore||i.Span!=assignSpan||len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0||i.Inputs[0]!=rv{return fail("whole record read/write/address/escape")}
                recordStores++;recordStore=slotSite{block.ID,j}
            }
            if errorPlaces[place]{
                errorUses[place]++
                switch i.Op{
                case IRStore:
                    if i.Span!=assignSpan||len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0||i.Inputs[0]!=ev{return fail("error result slot reassignment")}
                    errorStores++;errorStore=slotSite{block.ID,j}
                case IRLoad:
                    if len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||!types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),checked.errorLocal.Type()){return fail("exact actual error local load")}
                    if _,exists:=errorLoads[i.Results[0]];exists||!expectedErrors[i.Span]||actualErrors[i.Span]{return fail("duplicate or different physical actual error load")}
                    actualErrors[i.Span]=true
                    errorLoads[i.Results[0]]=slotSite{block.ID,j};errorLoadSpans[i.Results[0]]=i.Span
                default:return fail("error slot address or escape")
                }
            }
            if fieldPlaces[place]{
                fieldUses[place]++
                if i.Op!=IRLoad||len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||!types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),checked.field.Type())||
                    i.Span!=f.Places[place].Span||!expectedFields[i.Span]||actualFields[i.Span]{return fail("exact unique original projected scalar load")}
                actualFields[i.Span]=true
                out.FieldReads=append(out.FieldReads,typedIRArchivedProjectedFieldIRSite{i.Span,block.ID,j,place,i.Results[0]})
            }
        }
        if i.Span==condSpan&&i.Op==IRIsNil{
            if i.Token!=token.NEQ||len(i.Inputs)!=1||len(i.Results)!=1||i.Results[0]==0{return fail(fmt.Sprintf("actual nonnil error test operands token=%v inputs=%d results=%d",i.Token,len(i.Inputs),len(i.Results)))}
            actualConditionType:=typedIRMethodSiteValueType(p,f,i.Results[0])
            if !typedIRArchivedProjectedCheckedBooleanType(checkedConditionType,actualConditionType){return fail(fmt.Sprintf("actual nonnil error test same checked boolean type source=%v ir=%v",checkedConditionType,actualConditionType))}
            guardTests++;guardValue=i.Results[0];guardTest=slotSite{block.ID,j}
        }
    };for _,v:=range block.Term.Inputs{if v==rv||v==ev{return fail("paired producer result bypasses original local store")}}}
    if recordStores!=1||errorStores!=1||recordDecls!=1||errorDecls!=1||guardTests!=1||len(actualFields)!=len(expectedFields)||len(actualErrors)!=len(expectedErrors){return fail("actual sole paired stores, test and all projected field loads")}
    for place:=range fieldPlaces{if fieldUses[place]!=1{return fail("unconsumed or multiply consumed projected field place")}}
    for place:=range recordPlaces{
        if recordUses[place]==1{continue}
        used:=false
        for child:=range fieldPlaces{if f.Places[child].Parent==place{used=true}}
        if recordUses[place]!=0||!used{return fail("unconsumed or multiply used record place")}
    }
    for place:=range errorPlaces{if errorUses[place]!=1{return fail("unconsumed or multiply used error place")}}
    callPos:=typedIRStaticCallablePosition{callBlock,callIndex}
    rs:=typedIRStaticCallablePosition{recordStore.block,recordStore.index}
    es:=typedIRStaticCallablePosition{errorStore.block,errorStore.index}
    gt:=typedIRStaticCallablePosition{guardTest.block,guardTest.index}
    if !typedIRStaticCallableDominates(f,callPos,rs)||!typedIRStaticCallableDominates(f,callPos,es)||!typedIRStaticCallableDominates(f,es,gt){return fail("actual producer/store/test dominance")}
    for _,load:=range errorLoads{if !typedIRStaticCallableDominates(f,es,typedIRStaticCallablePosition{load.block,load.index}){return fail("error load not dominated by paired store")}}
    guardInstr:=f.Blocks[guardTest.block].Instrs[guardTest.index]
    loaded:=guardInstr.Inputs[0]
    load,ok:=errorLoads[loaded]
    cond,okCond:=checked.errorGuard.Cond.(*ast.BinaryExpr)
    if !ok||!okCond||errorLoadSpans[loaded]!=source.SpanNode(cond.X)||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{load.block,load.index},gt){return fail("actual test consumes exact paired error slot source load")}
    term:=f.Blocks[guardTest.block].Term
    if term.Kind!=IRBranch||term.Span!=guardSpan||len(term.Inputs)!=1||term.Inputs[0]!=guardValue||len(term.Targets)!=2{return fail("actual branch from exact nonnil test")}
    out.GuardBlock,out.NonnilSuccessor,out.NilSuccessor=guardTest.block,term.Targets[0],term.Targets[1]
    for _,read:=range out.FieldReads{
        if !typedIRStaticCallableDominates(f,rs,typedIRStaticCallablePosition{read.Block,read.Instruction})||
            !typedIRArchivedProjectedResultNilEdge(f,out.GuardBlock,out.NonnilSuccessor,out.NilSuccessor,read.Block){return fail("actual field load not dominated by paired store and only nil successor")}
    }
    return out,nil
}

// A block-level guard is insufficient: the actual false successor of
// err != nil must dominate the field use as an EDGE. Refuse malformed
// CFGs, a non-returning true successor, or any alternate path to the
// field that bypasses the actual nil edge.
func typedIRArchivedProjectedResultNilEdge(f *IRFunction,guard,nonnil,nilNext,use IRBlockID)bool{
    if f==nil||len(f.Blocks)<2{return false}
    valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    if !valid(f.Entry)||!valid(guard)||!valid(nonnil)||!valid(nilNext)||!valid(use)||guard==nonnil||guard==nilNext||nonnil==nilNext||use==guard{return false}
    for j,block:=range f.Blocks[1:]{
        if block.ID!=IRBlockID(j+1){return false}
        switch block.Term.Kind{
        case IRJump:if len(block.Term.Targets)!=1{return false}
        case IRBranch:if len(block.Term.Targets)!=2||block.Term.Targets[0]==block.Term.Targets[1]{return false}
        case IRReturn,IRUnreachable:if len(block.Term.Targets)!=0{return false}
        default:return false
        }
        for _,target:=range block.Term.Targets{if !valid(target){return false}}
    }
    g:=f.Blocks[guard].Term
    if g.Kind!=IRBranch||g.Targets[0]!=nonnil||g.Targets[1]!=nilNext||f.Blocks[nonnil].Term.Kind!=IRReturn{return false}
    reachable:=func(start,skipFrom,skipTo IRBlockID)map[IRBlockID]bool{
        seen:=map[IRBlockID]bool{};work:=[]IRBlockID{start}
        for len(work)!=0{
            id:=work[len(work)-1];work=work[:len(work)-1]
            if seen[id]{continue};seen[id]=true
            for _,to:=range f.Blocks[id].Term.Targets{
                if id!=skipFrom||to!=skipTo{work=append(work,to)}
            }
        }
        return seen
    }
    whole:=reachable(f.Entry,0,0)
    if !whole[guard]||!whole[use]||!reachable(nilNext,0,0)[use]||reachable(nonnil,0,0)[use]||reachable(f.Entry,guard,nilNext)[use]{return false}
    // A repeated traversal through this producer/guard is outside the
    // current single local result shape.
    return !reachable(nilNext,0,0)[guard]
}
