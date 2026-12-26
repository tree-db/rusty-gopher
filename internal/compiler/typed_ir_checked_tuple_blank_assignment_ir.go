package compiler

// Source/IR-only proof of an evaluated multi-result ordinary bound method.
// The blank assignment discards one result, never the call or its effects.
// This proof neither implements the selected callee nor authorizes a hand ABI.
import(
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRCheckedTupleMethodSite struct{
    Caller,Target IRInstanceID
    Call,Method typedIRArchivedNilAppendGetIRPoint
    Receiver,MethodValue IRValueID
    Arguments,Results []IRValueID
    ResultTypes []IRTypeID
    source,p *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    method *types.Func
    call *ast.CallExpr
    neutral bool
    generatedPointer *typedIRArchivedProjectedPointerAppendPlan // explicit archived generated pointer successor only
}
type typedIRCheckedTupleBlankAssignmentIR struct{
    Status string
    Method typedIRCheckedTupleMethodSite
    Slots []IRSymbolID // zero for the one checked source blank
    BlankIndex int
    BlankValue IRValueID
    SourceAuthority bool
    assignment *ast.AssignStmt
}
type typedIRCheckedTupleDirectReturnIR struct{
    Status string
    Method typedIRCheckedTupleMethodSite
    Return IRBlockID
    SourceAuthority bool
    statement *ast.ReturnStmt
}

func typedIRCheckedTupleUseCounts(f *IRFunction)map[IRValueID]int{
    uses:=map[IRValueID]int{}
    for _,block:=range f.Blocks[1:]{
        for _,i:=range block.Instrs{
            for _,v:=range i.Inputs{uses[v]++}
            if i.Callee!=0{uses[i.Callee]++}
            for _,sc:=range i.SelectCases{
                if sc.Channel!=0{uses[sc.Channel]++}
                if sc.Send!=0{uses[sc.Send]++}
            }
        }
        for _,v:=range block.Term.Inputs{uses[v]++}
    }
    for _,place:=range f.Places[1:]{
        if place.Base!=0{uses[place.Base]++}
        if place.Index!=0{uses[place.Index]++}
    }
    return uses
}
func typedIRCheckedTupleSymbolFor(p *IRProgram,f *IRFunction,v *types.Var,ids []IRSymbolID)IRSymbolID{
    if v==nil{return 0}
    var result IRSymbolID
    for _,id:=range ids{
        if id==0||int(id)>=len(p.Symbols){return 0}
        s:=p.Symbols[id]
        if s.Object!=v{continue}
        if result!=0||s.Global||s.External||s.Type==0||int(s.Type)>=len(p.Types)||!types.Identical(p.Types[s.Type].Go,v.Type()){return 0}
        result=id
    }
    return result
}
func typedIRCheckedTupleCallFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    call *ast.CallExpr,method *types.Func,neutral bool,generated ...*typedIRArchivedProjectedPointerAppendPlan)(*typedIRCheckedTupleMethodSite,*typedIRArchivedNilAppendGetCensus,error){
    fail:=func(detail string)(*typedIRCheckedTupleMethodSite,*typedIRArchivedNilAppendGetCensus,error){return nil,nil,fmt.Errorf("unproved actual checked tuple method IR: %s",detail)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||f.Decl==nil||f.Body!=f.Decl.Body||
        f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||call==nil||
        call.Ellipsis.IsValid()||method==nil{return fail("exact generated ordinary source method frame")}
    q:=b.Graph
    var generatedPointer *typedIRArchivedProjectedPointerAppendPlan
    if len(generated)!=0{
        if len(generated)!=1||generated[0]==nil||neutral{return fail("distinct exact generated pointer successor credential")}
        generatedPointer=generated[0]
        cut:=q.archiveCutObservation
        if cut==nil||cut.combinedStartup==nil||cut.combinedStartup.projected==nil||cut.combinedStartup.projected.Get==nil||
            generatedPointer.source!=source||generatedPointer.SourceAuthority||generatedPointer.getAppend==nil||
            generatedPointer.getAppend!=cut.combinedStartup.projected.Get.GetAppend||generatedPointer.getAppend.PointerAppend!=generatedPointer||
            generatedPointer.generated!=generatedPointer.getAppend.pointer||generatedPointer.generated==nil||
            generatedPointer.generated.origin!=method||generatedPointer.getAppend.generated==nil{return fail("same actual explicit archived pointer successor source")}
    }
    if q.expanded!=len(q.instances)||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return fail("complete actual graph and frame identity")}
    if neutral{
        if source!=p||q.archiveCutObservation!=nil||q.manualPlan!=nil||
            (q.selectedSourceProgram!=nil&&q.selectedSourceProgram!=source)||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil{return fail("distinct ordinary neutral source and IR")}
        if e:=p.checkSourceSnapshot();e!=nil{return nil,nil,e}
    }else if q.selectedSourceProgram!=source||q.archiveCutObservation==nil||!typedIROwnedArchivedCombinedIRScope(p,b,source)||
        q.archiveCutObservation.seen[f.Instance]!=""{return fail("same actual archived combined generated caller")}
    x:=q.Instance(f.Instance)
    if x==nil||x.Origin==nil||x.Decl!=f.Decl||x.External||x.Package==nil||x.Package.Info==nil||x.Signature==nil||
        x.Signature.Recv()==nil||len(f.Params)!=x.Signature.Params().Len(){return fail("actual checked caller source and formal tuple")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,nil,e}
    info:=x.Package.Info
    found:=0
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{if n==call{found++};return true})
    selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if found!=1||!ok{return fail("actual single checked source call")}
    recv,ok:=ast.Unparen(selector.X).(*ast.Ident)
    if !ok||info.Uses[recv]!=x.Signature.Recv()||typedIRCheckedTupleSymbolFor(p,f,x.Signature.Recv(),[]IRSymbolID{f.Receiver})!=f.Receiver||f.Receiver==0{return fail("actual same caller receiver object")}
    ref,ok:=q.Resolve(f.Instance,call.Fun)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.Origin!=method||ref.DynamicInterface||ref.Instance==0||ref.Signature==nil||
        !types.Identical(ref.Signature,method.Type())||ref.Selection!=info.Selections[selector]||ref.ReceiverBase!=selector.X||
        len(ref.ReceiverPath)!=0||!types.Identical(ref.ReceiverType,x.Signature.Recv().Type())||
        !types.Identical(ref.DeclaredReceiver,x.Signature.Recv().Type())||ref.Signature.Variadic()||
        ref.Signature.Params().Len()!=len(call.Args){return fail("actual exact checked non-promoted bound method target")}
    sig:=ref.Signature
    tuple,ok:=info.TypeOf(call).(*types.Tuple)
    if !ok||tuple.Len()<2||tuple.Len()!=sig.Results().Len(){return fail("actual checked multi-result tuple arity")}
    for i:=0;i<tuple.Len();i++{if !types.Identical(tuple.At(i).Type(),sig.Results().At(i).Type()){return fail("checked result type identity")}}
    target:=q.Instance(ref.Instance)
    symbol:=b.functions[ref.Instance]
    if target==nil||target.External||target.Origin!=method||symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Object!=method{return fail("exact actual reached method instance")}
    if neutral{
        reached:=p.Function(symbol)
        if reached==nil||target.Decl==nil||reached.Decl!=target.Decl||reached.Body!=target.Decl.Body||reached.ManualAdapter!=0{return fail("actual neutral callee source remains expanded")}
    }else if generatedPointer!=nil{
        reached:=p.Function(symbol)
        if x.Origin!=generatedPointer.getAppend.generated.origin||x.Decl!=generatedPointer.getAppend.generated.decl||
            target.Decl!=generatedPointer.generated.decl||len(q.byOrigin[method])!=1||q.archiveCutObservation.seen[ref.Instance]!=""||
            reached==nil||reached.Instance!=ref.Instance||reached.Decl!=target.Decl||reached.Body!=target.Decl.Body||
            reached.ManualAdapter!=0||reached.localResource!=nil||reached.InitOwner||reached.Closure!=0{return fail("actual selected generated pointer source target frame")}
    }else if q.archiveCutObservation.seen[ref.Instance]==""{return fail("actual selected lower hand source boundary")}
    c:=&typedIRArchivedNilAppendGetCensus{source:source,p:p,f:f,producers:map[IRValueID]typedIRArchivedNilAppendGetActualInstr{},
        consumed:map[typedIRStaticCallablePosition]bool{},places:map[IRPlaceID]bool{},blocks:map[IRBlockID]bool{},stores:map[IRSymbolID]typedIRStaticCallablePosition{}}
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        for _,v:=range i.Results{
            if v==0||int(v)>=len(f.Values)||c.producers[v].point.Block!=0{return fail("unique actual value producer")}
            c.producers[v]=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{block.ID,j,i.Span},i}
        }
    }}
    if len(c.producers)!=len(f.Values)-1{return fail("complete actual value producer census")}
    a,ok:=c.find(call,IRCall)
    if !ok||a.op.Callee==0||a.op.Instance!=0||a.op.Symbol!=0||a.op.Receiver!=IRReceiverNone||
        a.op.Type==0||int(a.op.Type)>=len(p.Types)||!types.Identical(typedIRStockCallableSignature(p.Types[a.op.Type].Go),sig)||
        len(a.op.Inputs)!=sig.Params().Len()||len(a.op.Results)!=tuple.Len()||len(a.op.Places)!=0||
        a.op.Spread||a.op.Ellipsis||!c.mark(a){return fail("actual evaluated ordered tuple call")}
    mb,ok:=c.producers[a.op.Callee]
    if !ok||mb.point.Block!=a.point.Block||mb.point.Instruction>=a.point.Instruction||
        mb.op.Op!=IRMethodRef||mb.op.Symbol!=symbol||mb.op.Instance!=ref.Instance||mb.op.Span!=source.SpanNode(call.Fun)||
        mb.op.Receiver!=irCallableReceiverMode(ref.ReceiverMode)||len(mb.op.Inputs)!=1||len(mb.op.Results)!=1||mb.op.Results[0]!=a.op.Callee||
        len(mb.op.Places)!=0||mb.op.Callee!=0||!c.mark(mb)||
        !c.loadAt(mb.op.Inputs[0],call.Fun,selector.X,f.Receiver,a.point.Block){return fail("actual same receiver and method reference")}
    uses:=typedIRCheckedTupleUseCounts(f)
    if uses[a.op.Callee]!=1||uses[mb.op.Inputs[0]]!=1{return fail("sole actual method reference and receiver samples")}
    allSlots:=append(append([]IRSymbolID(nil),f.Params...),f.Locals...)
    for i,arg:=range call.Args{
        actual:=a.op.Inputs[i]
        producer,ok:=c.producers[actual]
        if !ok||producer.point.Block!=a.point.Block||producer.point.Instruction>=a.point.Instruction||
            uses[actual]!=1||!types.Identical(c.typeOf(actual),sig.Params().At(i).Type()){return fail("exact actual method argument sample")}
        if id,ok:=ast.Unparen(arg).(*ast.Ident);ok{
            if v,ok:=info.Uses[id].(*types.Var);ok{
                slot:=typedIRCheckedTupleSymbolFor(p,f,v,allSlots)
                if slot==0||!c.load(actual,arg,slot,a.point.Block){return fail("actual original local argument load")}
                continue
            }
            // Exact canonical literal nil in the checked byte-slice
            // formal is a typed IRZero, not an arbitrary argument expression.
            if info.Uses[id]==types.Universe.Lookup("nil"){
                t:=sig.Params().At(i).Type()
                if !types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))||
                    !c.zero(actual,arg,t,a.point.Block){return fail("actual checked literal nil byte-slice argument")}
                continue
            }
        }
        // The current source boundary needs one explicit checked boolean
        // append-mode argument, not arbitrary expressions or substitutions.
        tv:=info.Types[arg]
        if tv.Value==nil||tv.Value.Kind()!=constant.Bool||!types.Identical(sig.Params().At(i).Type(),types.Typ[types.Bool]){return fail("actual checked boolean constant argument")}
        if producer.op.Op==IRConvert{
            if producer.op.Span!=source.SpanNode(call)||len(producer.op.Inputs)!=1||len(producer.op.Results)!=1||!c.mark(producer){return fail("actual contextual boolean conversion")}
            initial:=producer.op.Inputs[0]
            raw,ok:=c.producers[initial]
            if !ok||uses[initial]!=1||raw.point.Block!=producer.point.Block||raw.point.Instruction>=producer.point.Instruction||
                !types.Identical(c.typeOf(initial),types.Typ[types.UntypedBool]){return fail("actual untyped checked boolean constant")}
            producer=raw
        }
        if producer.op.Op!=IRConst||producer.op.Span!=source.SpanNode(arg)||producer.op.Constant==nil||
            producer.op.Constant.Kind()!=constant.Bool||constant.BoolVal(producer.op.Constant)!=constant.BoolVal(tv.Value)||
            len(producer.op.Inputs)!=0||len(producer.op.Results)!=1||!c.mark(producer){return fail("actual checked boolean constant producer")}
    }
    out:=&typedIRCheckedTupleMethodSite{Caller:f.Instance,Target:ref.Instance,Call:a.point,Method:mb.point,
        Receiver:mb.op.Inputs[0],MethodValue:a.op.Callee,Arguments:append([]IRValueID(nil),a.op.Inputs...),Results:append([]IRValueID(nil),a.op.Results...),
        source:source,p:p,bindings:b,frame:f,method:method,call:call,neutral:neutral,generatedPointer:generatedPointer}
    for i,v:=range a.op.Results{
        if v==0||int(v)>=len(f.Values)||!types.Identical(c.typeOf(v),tuple.At(i).Type()){
            return fail("actual result preserves exact checked Go type and position")
        }
        out.ResultTypes=append(out.ResultTypes,f.Values[v].Type)
    }
    return out,c,nil
}

func typedIRCheckedTupleBlankAssignmentIRFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    assignment *ast.AssignStmt,method *types.Func,blankIndex int,neutral bool)(*typedIRCheckedTupleBlankAssignmentIR,error){
    fail:=func(detail string)(*typedIRCheckedTupleBlankAssignmentIR,error){return nil,fmt.Errorf("unproved actual checked tuple blank assignment IR: %s",detail)}
    if f==nil||f.Decl==nil||f.Decl.Body==nil||len(f.Decl.Body.List)==0||f.Decl.Body.List[0]!=assignment||
        assignment==nil||assignment.Tok!=token.DEFINE||len(assignment.Rhs)!=1||blankIndex<0||blankIndex>=len(assignment.Lhs){return fail("exact actual entry short assignment with selected blank position")}
    call,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.CallExpr)
    if !ok{return fail("actual checked tuple method expression")}
    site,c,e:=typedIRCheckedTupleCallFor(source,p,b,f,call,method,neutral)
    if e!=nil{return nil,e}
    if site.Call.Block!=f.Entry||len(site.Results)!=len(assignment.Lhs){return fail("actual entry ordered tuple result arity")}
    info:=b.Graph.Instance(f.Instance).Package.Info
    uses:=typedIRCheckedTupleUseCounts(f)
    out:=&typedIRCheckedTupleBlankAssignmentIR{Status:"checked_actual_evaluated_tuple_blank_assignment_ir_no_provider_authority",Method:*site,
        Slots:make([]IRSymbolID,len(site.Results)),BlankIndex:blankIndex,BlankValue:site.Results[blankIndex],assignment:assignment}
    seen:=map[IRSymbolID]bool{}
    for i,expr:=range assignment.Lhs{
        id,ok:=ast.Unparen(expr).(*ast.Ident)
        if !ok{return fail("actual checked fresh identifier or blank")}
        value:=site.Results[i]
        if i==blankIndex{
            if id.Name!="_"||uses[value]!=0{return fail("actual evaluated blank result has no IR consumer")}
            continue
        }
        v,ok:=info.Defs[id].(*types.Var)
        if !ok||id.Name=="_"||!types.Identical(v.Type(),c.typeOf(value))||uses[value]!=1{return fail("actual unique nonblank checked result slot and sole value use")}
        slot:=typedIRCheckedTupleSymbolFor(p,f,v,f.Locals)
        if slot==0||seen[slot]||!c.declareStore(assignment,expr,slot,value,site.Call.Block,site.Call.Instruction){return fail("exact actual fresh tuple result declaration and store")}
        seen[slot]=true
        out.Slots[i]=slot
    }
    return out,nil
}

func typedIRCheckedTupleDirectReturnIRFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    r *ast.ReturnStmt,method *types.Func,neutral bool,generated ...*typedIRArchivedProjectedPointerAppendPlan)(*typedIRCheckedTupleDirectReturnIR,error){
    fail:=func(detail string)(*typedIRCheckedTupleDirectReturnIR,error){return nil,fmt.Errorf("unproved actual checked direct tuple return IR: %s",detail)}
    if r==nil||len(r.Results)!=1{return fail("exact one actual checked tuple return expression")}
    call,ok:=ast.Unparen(r.Results[0]).(*ast.CallExpr)
    if !ok{return fail("actual checked tuple method return")}
    site,_,e:=typedIRCheckedTupleCallFor(source,p,b,f,call,method,neutral,generated...)
    if e!=nil{return nil,e}
    sig:=b.Graph.Instance(f.Instance).Signature
    if sig.Results().Len()!=len(site.Results){return fail("same actual caller result arity")}
    term:=f.Blocks[site.Call.Block].Term
    if term.Kind!=IRReturn||term.UseResultSlots||term.Span!=source.SpanNode(r)||len(term.Targets)!=0||len(term.Inputs)!=len(site.Results){return fail("actual checked explicit tuple return terminator")}
    uses:=typedIRCheckedTupleUseCounts(f)
    for i,v:=range site.Results{
        if sig.Results().At(i).Name()!=""||term.Inputs[i]!=v||uses[v]!=1||
            !types.Identical(p.Types[site.ResultTypes[i]].Go,sig.Results().At(i).Type()){return fail("same actual ordered result value directly returned without conversion")}
    }
    return &typedIRCheckedTupleDirectReturnIR{Status:"checked_actual_direct_tuple_return_ir_no_provider_authority",Method:*site,Return:site.Call.Block,statement:r},nil
}

type typedIRCheckedTupleForwardedRecordIR struct{
    Status string
    Slot IRSymbolID
    ResultIndex,ArgumentIndex int
    Type IRTypeID
    FieldTypes []types.BasicKind
    Store,Load typedIRArchivedNilAppendGetIRPoint
    SourceAuthority bool
}

// Rejoin a direct by-value named record result to a later checked method
// argument, without extracting/rebuilding fields or granting alias changes.
func typedIRCheckedTupleForwardedRecordIRFor(assignment *typedIRCheckedTupleBlankAssignmentIR,ret *typedIRCheckedTupleDirectReturnIR,
    resultIndex,argumentIndex int,nominal *types.Named,fields []types.BasicKind)(*typedIRCheckedTupleForwardedRecordIR,error){
    fail:=func(detail string)(*typedIRCheckedTupleForwardedRecordIR,error){return nil,fmt.Errorf("unproved actual checked tuple record forwarding IR: %s",detail)}
    if assignment==nil||ret==nil||assignment.SourceAuthority||ret.SourceAuthority||nominal==nil||len(fields)==0||
        assignment.Status!="checked_actual_evaluated_tuple_blank_assignment_ir_no_provider_authority"||
        ret.Status!="checked_actual_direct_tuple_return_ir_no_provider_authority"{return fail("exact checked tuple assignment and direct return")}
    a,r:=&assignment.Method,&ret.Method
    if a.source!=r.source||a.p!=r.p||a.bindings!=r.bindings||a.frame!=r.frame||a.frame==nil||
        resultIndex<0||resultIndex>=len(a.Results)||resultIndex==assignment.BlankIndex||
        argumentIndex<0||argumentIndex>=len(r.Arguments)||len(assignment.Slots)!=len(a.Results){return fail("same actual source/frame and selected result/argument positions")}
    if a.neutral!=r.neutral||assignment.assignment==nil||ret.statement==nil{return fail("same exact source proof scope")}
    recheckedAssignment,e:=typedIRCheckedTupleBlankAssignmentIRFor(a.source,a.p,a.bindings,a.frame,assignment.assignment,a.method,assignment.BlankIndex,a.neutral)
    if e!=nil||!reflect.DeepEqual(recheckedAssignment,assignment){return fail("rejoin current actual tuple assignment proof")}
    var generated []*typedIRArchivedProjectedPointerAppendPlan
    if r.generatedPointer!=nil{generated=append(generated,r.generatedPointer)}
    recheckedReturn,e:=typedIRCheckedTupleDirectReturnIRFor(r.source,r.p,r.bindings,r.frame,ret.statement,r.method,r.neutral,generated...)
    if e!=nil||!reflect.DeepEqual(recheckedReturn,ret){return fail("rejoin current actual direct tuple return proof")}
    p,f:=a.p,a.frame
    id:=a.ResultTypes[resultIndex]
    if id==0||int(id)>=len(p.Types)||p.Types[id].Go!=nominal{return fail("exact original named record result identity")}
    record,ok:=nominal.Underlying().(*types.Struct)
    if !ok||record.NumFields()!=len(fields){return fail("actual named record field arity")}
    for i,k:=range fields{
        if int(k)<0||int(k)>=len(types.Typ)||types.Typ[k]==nil||!types.Identical(record.Field(i).Type(),types.Typ[k]){return fail("actual checked ordered record field types")}
    }
    slot:=assignment.Slots[resultIndex]
    if slot==0||int(slot)>=len(p.Symbols){return fail("actual checked record slot")}
    obj,ok:=p.Symbols[slot].Object.(*types.Var)
    if !ok||obj.Type()!=nominal{return fail("same actual original record local")}
    info:=a.bindings.Graph.Instance(f.Instance).Package.Info
    arg,ok:=ast.Unparen(r.call.Args[argumentIndex]).(*ast.Ident)
    if !ok||info.Uses[arg]!=obj{return fail("actual downstream original record argument")}
    uses:=0
    invalid:=false
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
        if invalid{return false}
        if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==obj{
            uses++
            if id!=arg{invalid=true;return false}
        }
        return true
    })
    if invalid||uses!=1{return fail("sole original source record use is by-value forwarding")}
    // Full actual place/instruction census for this local: one initial
    // store and one later load, with no derived place or second access.
    selected:=map[IRPlaceID]bool{}
    for _,place:=range f.Places[1:]{
        if place.Symbol==slot{
            if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type!=id{return fail("actual unprojected record local place")}
            selected[place.ID]=true
        }
    }
    if len(selected)!=2{return fail("actual record store and load places only")}
    seen:=map[IRPlaceID]bool{}
    var store,load typedIRArchivedNilAppendGetIRPoint
    for _,place:=range f.Places[1:]{if selected[place.Parent]{return fail("unproved derived record place")}}
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        for _,place:=range i.Places{
            if !selected[place]{continue}
            if seen[place]||len(i.Places)!=1{return fail("unique actual record local place use")}
            seen[place]=true
            point:=typedIRArchivedNilAppendGetIRPoint{block.ID,j,i.Span}
            switch i.Op{
            case IRStore:
                if store.Block!=0||len(i.Inputs)!=1||i.Inputs[0]!=a.Results[resultIndex]||len(i.Results)!=0||
                    point.Block!=a.Call.Block||point.Instruction<=a.Call.Instruction||point.Span!=a.source.SpanNode(assignment.assignment){return fail("exact completed tuple record store")}
                store=point
            case IRLoad:
                if load.Block!=0||len(i.Results)!=1||i.Results[0]!=r.Arguments[argumentIndex]||len(i.Inputs)!=0||
                    point.Block!=r.Call.Block||point.Instruction>=r.Call.Instruction||point.Span!=r.source.SpanNode(r.call.Args[argumentIndex]){return fail("exact downstream record load")}
                load=point
            default:return fail("unproved record local operation")
            }
        }
    }}
    if len(seen)!=2||store.Block==0||load.Block==0||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{store.Block,store.Instruction},typedIRStaticCallablePosition{load.Block,load.Instruction}){
        return fail("actual record store dominates sole forwarded load")
    }
    return &typedIRCheckedTupleForwardedRecordIR{Status:"checked_actual_nominal_record_result_forwarded_by_value_ir_no_provider_authority",Slot:slot,
        ResultIndex:resultIndex,ArgumentIndex:argumentIndex,Type:id,FieldTypes:append([]types.BasicKind(nil),fields...),Store:store,Load:load},nil
}
