package compiler

// Nonemitting actual typed IR rejoin for the exact checked nil-append
// source method. Proves one evaluated receiver/key/literal nil lower call,
// exact paired stores, original error and empty/capacity edges, and the
// actual fresh make/copy result. No lower implementation, capacity
// profile, provider, renderer or execution authority is installed.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRArchivedNilAppendGetIRPoint struct{
    Block IRBlockID
    Instruction int
    Span IRSpan
}
type typedIRArchivedNilAppendGetIR struct{
    Status string
    Caller,Lower IRInstanceID
    Call,Method typedIRArchivedNilAppendGetIRPoint
    Receiver,Key,NilDestination,MethodValue IRValueID
    LowerBytes,LowerError IRValueID
    ByteSlot,ErrorSlot,OwnedSlot IRSymbolID
    ErrorGuard,EmptyGuard,CapacityGuard IRBlockID
    ErrorReturn,EmptyReturn,CapacityReturn,OwnedReturn IRBlockID
    Make,Copy typedIRArchivedNilAppendGetIRPoint
    SourceAuthority bool
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    checked *typedIRArchivedNilAppendGetSource
    generatedLower *typedIRArchivedProjectedGetAppendPlan
}

type typedIRArchivedNilAppendGetActualInstr struct{
    point typedIRArchivedNilAppendGetIRPoint
    op IRInstr
}
type typedIRArchivedNilAppendGetCensus struct{
    source,p *IRProgram
    f *IRFunction
    producers map[IRValueID]typedIRArchivedNilAppendGetActualInstr
    consumed map[typedIRStaticCallablePosition]bool
    places map[IRPlaceID]bool
    blocks map[IRBlockID]bool
    stores map[IRSymbolID]typedIRStaticCallablePosition
}
func(c *typedIRArchivedNilAppendGetCensus)typeOf(id IRValueID)types.Type{
    return typedIRMethodSiteValueType(c.p,c.f,id)
}
func(c *typedIRArchivedNilAppendGetCensus)mark(a typedIRArchivedNilAppendGetActualInstr)bool{
    key:=typedIRStaticCallablePosition{a.point.Block,a.point.Instruction}
    if a.point.Block==0||c.consumed[key]{return false}
    c.consumed[key]=true
    return true
}
func(c *typedIRArchivedNilAppendGetCensus)find(n ast.Node,op IROp)(typedIRArchivedNilAppendGetActualInstr,bool){
    var out typedIRArchivedNilAppendGetActualInstr
    if n==nil{return out,false}
    span:=c.source.SpanNode(n)
    if span.File==0||span.End<=span.Start{return out,false}
    count:=0
    for _,block:=range c.f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op==op&&i.Span==span{out=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{block.ID,j,i.Span},i};count++}
    }}
    return out,count==1
}
func(c *typedIRArchivedNilAppendGetCensus)producer(v IRValueID,n ast.Node,op IROp,t types.Type)(typedIRArchivedNilAppendGetActualInstr,bool){
    a,ok:=c.producers[v]
    if !ok||n==nil||t==nil||a.op.Op!=op||a.op.Span!=c.source.SpanNode(n)||len(a.op.Results)!=1||a.op.Results[0]!=v||
        !types.Identical(c.typeOf(v),t){return a,false}
    return a,true
}
func(c *typedIRArchivedNilAppendGetCensus)place(id IRPlaceID,symbol IRSymbolID,n ast.Node)bool{
    if id==0||int(id)>=len(c.f.Places)||symbol==0||int(symbol)>=len(c.p.Symbols)||n==nil||c.places[id]{return false}
    p:=c.f.Places[id]
    if p.ID!=id||p.Kind!=IRPlaceSymbol||p.Symbol!=symbol||p.Parent!=0||p.Base!=0||p.Index!=0||len(p.Field)!=0||
        p.Span!=c.source.SpanNode(n)||p.Type==0||int(p.Type)>=len(c.p.Types)||
        c.p.Symbols[symbol].Object==nil||!types.Identical(c.p.Types[p.Type].Go,c.p.Symbols[symbol].Object.Type()){return false}
    c.places[id]=true
    return true
}
func(c *typedIRArchivedNilAppendGetCensus)load(v IRValueID,n ast.Expr,symbol IRSymbolID,block IRBlockID)bool{
    return c.loadAt(v,n,n,symbol,block)
}
func(c *typedIRArchivedNilAppendGetCensus)loadAt(v IRValueID,loadNode,placeNode ast.Expr,symbol IRSymbolID,block IRBlockID)bool{
    if symbol==0||int(symbol)>=len(c.p.Symbols)||c.p.Symbols[symbol].Object==nil{return false}
    a,ok:=c.producer(v,loadNode,IRLoad,c.p.Symbols[symbol].Object.Type())
    return ok&&a.point.Block==block&&len(a.op.Inputs)==0&&len(a.op.Places)==1&&a.op.Symbol==0&&a.op.Callee==0&&a.op.Instance==0&&
        c.place(a.op.Places[0],symbol,placeNode)&&c.mark(a)
}
func(c *typedIRArchivedNilAppendGetCensus)zero(v IRValueID,n ast.Expr,t types.Type,block IRBlockID)bool{
    a,ok:=c.producer(v,n,IRZero,t)
    return ok&&a.point.Block==block&&len(a.op.Inputs)==0&&len(a.op.Places)==0&&a.op.Callee==0&&a.op.Symbol==0&&a.op.Instance==0&&c.mark(a)
}
func(c *typedIRArchivedNilAppendGetCensus)declareStore(assign *ast.AssignStmt,lhs ast.Expr,symbol IRSymbolID,from IRValueID,block IRBlockID,after int)bool{
    if assign==nil||lhs==nil||symbol==0{return false}
    span:=c.source.SpanNode(assign)
    decls,stores:=0,0
    declarationIndex,storeIndex:=-1,-1
    for _,bb:=range c.f.Blocks[1:]{for j,i:=range bb.Instrs{
        if i.Span!=span{continue}
        a:=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span},i}
        if i.Op==IRDeclare&&i.Symbol==symbol{
            if bb.ID!=block||j<=after||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||
                i.Type==0||int(i.Type)>=len(c.p.Types)||c.p.Symbols[symbol].Object==nil||
                !types.Identical(c.p.Types[i.Type].Go,c.p.Symbols[symbol].Object.Type())||!c.mark(a){return false}
            decls++;declarationIndex=j
        }
        if i.Op==IRStore&&len(i.Places)==1&&i.Places[0]!=0&&int(i.Places[0])<len(c.f.Places)&&c.f.Places[i.Places[0]].Symbol==symbol{
            if bb.ID!=block||j<=after||len(i.Inputs)!=1||i.Inputs[0]!=from||len(i.Results)!=0||
                !c.place(i.Places[0],symbol,lhs)||!c.mark(a){return false}
            stores++;storeIndex=j
        }
    }}
    if decls!=1||stores!=1||declarationIndex>=storeIndex||c.stores[symbol].block!=0{return false}
    c.stores[symbol]=typedIRStaticCallablePosition{block,storeIndex}
    return true
}
func(c *typedIRArchivedNilAppendGetCensus)builtin(a typedIRArchivedNilAppendGetActualInstr,name string,inputs,results int)bool{
    i:=a.op
    return i.Symbol!=0&&int(i.Symbol)<len(c.p.Symbols)&&c.p.Symbols[i.Symbol].Object==types.Universe.Lookup(name)&&
        len(i.Inputs)==inputs&&len(i.Results)==results&&len(i.Places)==0&&i.Callee==0&&i.Instance==0&&!i.Spread&&!i.Ellipsis&&c.mark(a)
}
func(c *typedIRArchivedNilAppendGetCensus)length(v IRValueID,n *ast.CallExpr,name string,op IROp,symbol IRSymbolID,block IRBlockID)bool{
    a,ok:=c.producer(v,n,op,types.Typ[types.Int])
    return ok&&a.point.Block==block&&c.builtin(a,name,1,1)&&c.load(a.op.Inputs[0],n.Args[0],symbol,block)
}
func(c *typedIRArchivedNilAppendGetCensus)zeroInt(v IRValueID,n ast.Expr,block IRBlockID)bool{
    a,ok:=c.producer(v,n,IRConst,types.Typ[types.Int])
    if ok{return a.point.Block==block&&len(a.op.Inputs)==0&&a.op.Constant!=nil&&a.op.Constant.Kind()==constant.Int&&constant.Sign(a.op.Constant)==0&&c.mark(a)}
    // The common lowerer may materialize the original untyped zero and
    // convert it to the checked comparison operand type.
    converted,ok:=c.producer(v,n,IRConvert,types.Typ[types.Int])
    if !ok||converted.point.Block!=block||len(converted.op.Inputs)!=1||!c.mark(converted){return false}
    a,ok=c.producer(converted.op.Inputs[0],n,IRConst,types.Typ[types.UntypedInt])
    return ok&&a.point.Block==block&&a.point.Instruction<converted.point.Instruction&&len(a.op.Inputs)==0&&
        a.op.Constant!=nil&&a.op.Constant.Kind()==constant.Int&&constant.Sign(a.op.Constant)==0&&c.mark(a)
}
func(c *typedIRArchivedNilAppendGetCensus)branch(q *ast.IfStmt,a typedIRArchivedNilAppendGetActualInstr)(IRBlockID,IRBlockID,bool){
    block:=a.point.Block
    if q==nil||block==0||int(block)>=len(c.f.Blocks)||c.blocks[block]||len(a.op.Results)!=1{return 0,0,false}
    term:=c.f.Blocks[block].Term
    if term.Kind!=IRBranch||term.UseResultSlots||term.Span!=c.source.SpanNode(q)||len(term.Inputs)!=1||term.Inputs[0]!=a.op.Results[0]||
        len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{return 0,0,false}
    c.blocks[block]=true
    return term.Targets[0],term.Targets[1],true
}
func(c *typedIRArchivedNilAppendGetCensus)falseContinuation(q *ast.IfStmt,start,target IRBlockID)bool{
    // The common If lowerer creates one false block containing only the
    // exact jump to the next original source condition or final copy.
    if q==nil||start==0||int(start)>=len(c.f.Blocks)||target==0||start==target||c.blocks[start]{return false}
    b:=c.f.Blocks[start]
    if b.ID!=start||len(b.Instrs)!=0||b.Term.Kind!=IRJump||b.Term.UseResultSlots||len(b.Term.Inputs)!=0||len(b.Term.Targets)!=1||
        b.Term.Targets[0]!=target||b.Term.Span!=c.source.SpanNode(q){return false}
    c.blocks[start]=true
    return true
}
func(c *typedIRArchivedNilAppendGetCensus)returnAt(r *ast.ReturnStmt,block IRBlockID)([]IRValueID,bool){
    if r==nil||block==0||int(block)>=len(c.f.Blocks)||c.blocks[block]{return nil,false}
    term:=c.f.Blocks[block].Term
    if term.Kind!=IRReturn||term.UseResultSlots||term.Span!=c.source.SpanNode(r)||len(term.Inputs)!=2||len(term.Targets)!=0{return nil,false}
    c.blocks[block]=true
    return term.Inputs,true
}
func(c *typedIRArchivedNilAppendGetCensus)complete()bool{
    instrs:=0
    uses:=map[IRValueID]int{}
    for _,b:=range c.f.Blocks[1:]{
        if !c.blocks[b.ID]{return false}
        for j,i:=range b.Instrs{
            instrs++
            if !c.consumed[typedIRStaticCallablePosition{b.ID,j}]||len(i.SelectCases)!=0||i.SelectDefault||i.Closure!=0||
                i.Spread||i.Ellipsis||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.BoundMask!=0||
                i.Op!=IRMethodRef&&(i.Receiver!=IRReceiverNone||i.Instance!=0)||len(i.CompositeKeys)!=0||i.Index!=0{return false}
            if i.Op==IRLoad&&len(i.Places)==1{
                slot:=c.f.Places[i.Places[0]].Symbol
                if store,ok:=c.stores[slot];ok&&!typedIRStaticCallableDominates(c.f,store,typedIRStaticCallablePosition{b.ID,j}){return false}
            }
            for _,v:=range i.Inputs{uses[v]++}
            if i.Callee!=0{uses[i.Callee]++}
        }
        for _,v:=range b.Term.Inputs{uses[v]++}
    }
    if instrs!=len(c.consumed)||len(c.blocks)!=len(c.f.Blocks)-1||len(c.places)!=len(c.f.Places)-1||
        len(c.producers)!=len(c.f.Values)-1||len(c.stores)!=3{return false}
    for id:=range c.producers{if uses[id]!=1{return false}}
    for id:=range uses{if _,ok:=c.producers[id];!ok{return false}}
    return true
}

func typedIRArchivedNilAppendGetIRFor(source,p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedNilAppendGetSource,
    lowerID string,neutral bool)(*typedIRArchivedNilAppendGetIR,error){
    return typedIRArchivedNilAppendGetIRCore(source,p,b,checked,lowerID,neutral,nil)
}

// Distinct positive successor: the previous lower declaration is no longer
// a hand shell. Join the same exact selected original GetAppend source
// overlay, final actual graph and actual generated target frame.
func typedIRArchivedNilAppendGetGeneratedIRFor(source,p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedNilAppendGetSource,
    generated *typedIRArchivedProjectedGetAppendPlan)(*typedIRArchivedNilAppendGetIR,error){
    if generated==nil||generated.generated==nil{return nil,fmt.Errorf("missing actual selected generated GetAppend lower source")}
    return typedIRArchivedNilAppendGetIRCore(source,p,b,checked,generated.generated.ID,false,generated)
}
func typedIRArchivedNilAppendGetIRCore(source,p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedNilAppendGetSource,
    lowerID string,neutral bool,generated *typedIRArchivedProjectedGetAppendPlan)(*typedIRArchivedNilAppendGetIR,error){
    fail:=func(detail string)(*typedIRArchivedNilAppendGetIR,error){return nil,fmt.Errorf("unproved actual nil-append owned byte result IR: %s",detail)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||checked==nil||
        checked.Status!="checked_original_nil_append_owned_byte_result_source_only_no_provider_authority"||checked.SourceAuthority||
        checked.function==nil||checked.operation==nil||checked.origin==nil||lowerID==""{return fail("same exact original checked source and IR registry")}
    q:=b.Graph
    if q.expanded!=len(q.instances){return fail("complete actual graph registry")}
    if neutral{
        if source!=p||q.archiveCutObservation!=nil||q.manualPlan!=nil||(q.selectedSourceProgram!=nil&&q.selectedSourceProgram!=source)||
            p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil{return fail("distinct ordinary neutral source and IR registry")}
        if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    }else if q.selectedSourceProgram!=source||q.archiveCutObservation==nil||!typedIROwnedArchivedCombinedIRScope(p,b,source){return fail("same complete archived combined source and IR")}
    if generated!=nil{
        cut:=q.archiveCutObservation
        if neutral||generated.SourceAuthority||generated.source!=source||generated.get==nil||generated.get.source!=source||
            generated.get.ChildSource!=checked||generated.get.GetAppend!=generated||generated.generated==nil||
            generated.generated.ID!=lowerID||generated.generated.origin!=checked.operation||
            cut==nil||cut.combinedStartup==nil||cut.combinedStartup.projected==nil||cut.combinedStartup.projected.Get!=generated.get||
            cut.combinedStartup.projected.Get.GetAppend!=generated{return fail("same actual final generated GetAppend source overlay")}
    }
    ids:=q.byOrigin[checked.origin]
    if len(ids)!=1{return fail("unique actual generated original source instance")}
    id:=ids[0]
    inst:=q.Instance(id)
    f:=p.Function(b.functions[id])
    if inst==nil||inst.External||inst.Origin!=checked.origin||inst.Package==nil||inst.Package.Info==nil||
        f==nil||f.Instance!=id||f.Decl!=checked.function||f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||
        f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=1||
        !neutral&&q.archiveCutObservation.seen[id]!=""{return fail("actual generated child frame and checked source")}
    if inst.Signature==nil||inst.Signature.Results().Len()!=2||inst.Signature.Results().At(0).Name()!=""||
        inst.Signature.Results().At(1).Name()!=""{return fail("exact explicit unnamed original result carriers")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    info:=inst.Package.Info
    again,e:=typedIRArchivedNilAppendGetSourceFor(info,f.Decl,inst.Origin,checked.operation)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(again,checked){return fail("revalidated exact checked original source token")}
    symbolFor:=func(v *types.Var,ids []IRSymbolID)IRSymbolID{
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
    if symbolFor(checked.receiver,[]IRSymbolID{f.Receiver})!=f.Receiver||f.Receiver==0||
        symbolFor(checked.key,f.Params)!=f.Params[0]{return fail("same actual receiver and original byte-key symbol")}
    byteSlot,errorSlot,ownedSlot:=symbolFor(checked.appendLocal,f.Locals),symbolFor(checked.errorLocal,f.Locals),symbolFor(checked.ownedLocal,f.Locals)
    if byteSlot==0||errorSlot==0||ownedSlot==0||byteSlot==errorSlot||byteSlot==ownedSlot||errorSlot==ownedSlot{return fail("distinct actual fresh byte/error/owned local slots")}
    c:=&typedIRArchivedNilAppendGetCensus{source:source,p:p,f:f,producers:map[IRValueID]typedIRArchivedNilAppendGetActualInstr{},
        consumed:map[typedIRStaticCallablePosition]bool{},places:map[IRPlaceID]bool{},blocks:map[IRBlockID]bool{},stores:map[IRSymbolID]typedIRStaticCallablePosition{}}
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        for _,v:=range i.Results{
            if v==0||int(v)>=len(f.Values)||c.producers[v].point.Block!=0{return fail("unique actual SSA value producer")}
            c.producers[v]=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{block.ID,j,i.Span},i}
        }
    }}
    call,ok:=c.find(checked.appendCall,IRCall)
    ref,rok:=q.Resolve(f.Instance,checked.appendCall.Fun)
    if !ok||!rok||ref.Kind!=typedIRBoundMethod||ref.Origin!=checked.operation||ref.DynamicInterface||ref.Instance==0||
        ref.Signature==nil||!types.Identical(ref.Signature,checked.operation.Type())||
        call.point.Block!=f.Entry||call.op.Callee==0||call.op.Instance!=0||call.op.Symbol!=0||call.op.Receiver!=IRReceiverNone||
        call.op.Type==0||int(call.op.Type)>=len(p.Types)||!types.Identical(typedIRStockCallableSignature(p.Types[call.op.Type].Go),ref.Signature)||
        len(call.op.Inputs)!=2||len(call.op.Results)!=2||len(call.op.Places)!=0||call.op.Spread||call.op.Ellipsis||!c.mark(call){return fail("exact actual lower ordinary bound call shape")}
    target:=q.Instance(ref.Instance)
    targetSymbol:=b.functions[ref.Instance]
    if target==nil||target.External||target.Origin!=checked.operation||targetSymbol==0||int(targetSymbol)>=len(p.Symbols)||
        p.Symbols[targetSymbol].Object!=checked.operation{return fail("exact actual original lower instance")}
    if neutral{
        reached:=p.Function(targetSymbol)
        if reached==nil||reached.Decl!=target.Decl||target.Decl==nil||target.Decl.Body==nil||reached.Body!=target.Decl.Body||reached.ManualAdapter!=0{return fail("actual neutral lower source remains expanded")}
        span:=source.SpanNode(target.Decl)
        row,e:=typedIRDiagnosticDeclarationFor(source,span.File,target.Decl)
        if e!=nil||row.ID!=lowerID||row.origin!=checked.operation{return fail("exact neutral lower declaration identity")}
    }else if generated!=nil{
        reached:=p.Function(targetSymbol)
        if q.archiveCutObservation.seen[ref.Instance]!=""||len(q.byOrigin[checked.operation])!=1||
            target.Decl!=generated.generated.decl||reached==nil||target.Decl==nil||target.Decl.Body==nil||
            reached.Decl!=target.Decl||reached.Body!=target.Decl.Body||reached.ManualAdapter!=0||reached.InitOwner||reached.Closure!=0||
            reached.Instance!=ref.Instance{return fail("actual generated original GetAppend lower frame rather than hand shell")}
        span:=source.SpanNode(target.Decl)
        row,e:=typedIRDiagnosticDeclarationFor(source,span.File,target.Decl)
        if e!=nil||row.ID!=lowerID||row.origin!=checked.operation||row.GoSHA256!=generated.generated.GoSHA256||
            row.DeclarationSHA256!=generated.generated.DeclarationSHA256||row.BodySHA256!=generated.generated.BodySHA256{return fail("actual same physical generated original lower declaration")}
    }else if q.archiveCutObservation.seen[ref.Instance]!=lowerID{return fail("actual selected nil-only lower hand source identity")}
    mb,ok:=c.producers[call.op.Callee]
    methodExpr,mo:=ast.Unparen(checked.appendCall.Fun).(*ast.SelectorExpr)
    if !ok||!mo||ref.Selection!=info.Selections[methodExpr]||ref.ReceiverBase!=methodExpr.X||len(ref.ReceiverPath)!=0||
        !types.Identical(ref.ReceiverType,checked.receiver.Type())||!types.Identical(ref.DeclaredReceiver,checked.receiver.Type())||
        mb.point.Block!=call.point.Block||mb.point.Instruction>=call.point.Instruction||
        mb.op.Op!=IRMethodRef||mb.op.Symbol!=targetSymbol||mb.op.Instance!=ref.Instance||mb.op.Span!=source.SpanNode(checked.appendCall.Fun)||
        mb.op.Receiver!=irCallableReceiverMode(ref.ReceiverMode)||len(mb.op.Inputs)!=1||len(mb.op.Results)!=1||mb.op.Results[0]!=call.op.Callee||
        len(mb.op.Places)!=0||mb.op.Callee!=0||!c.mark(mb)||
        !c.loadAt(mb.op.Inputs[0],checked.appendCall.Fun,methodExpr.X,f.Receiver,call.point.Block)||!c.load(call.op.Inputs[0],checked.appendCall.Args[0],f.Params[0],call.point.Block)||
        !c.zero(call.op.Inputs[1],checked.appendCall.Args[1],checked.appendLocal.Type(),call.point.Block){return fail("exact actual receiver, key, literal typed nil and sole method reference")}
    rb,re:=call.op.Results[0],call.op.Results[1]
    if !types.Identical(c.typeOf(rb),checked.appendLocal.Type())||!types.Identical(c.typeOf(re),checked.errorLocal.Type())||
        !c.declareStore(checked.appendAssign,checked.appendAssign.Lhs[0],byteSlot,rb,call.point.Block,call.point.Instruction)||
        !c.declareStore(checked.appendAssign,checked.appendAssign.Lhs[1],errorSlot,re,call.point.Block,call.point.Instruction){return fail("exact original paired local stores")}
    eg:=ast.Unparen(checked.errorGuard.Cond).(*ast.BinaryExpr)
    errorTest,ok:=c.find(eg,IRIsNil)
    if !ok||errorTest.point.Block!=call.point.Block||errorTest.op.Token!=token.NEQ||len(errorTest.op.Inputs)!=1||len(errorTest.op.Results)!=1||
        !typedIRArchivedProjectedCheckedBooleanType(info.TypeOf(eg),c.typeOf(errorTest.op.Results[0]))||!c.mark(errorTest)||
        !c.load(errorTest.op.Inputs[0],eg.X,errorSlot,errorTest.point.Block){return fail("actual checked nonnil error test")}
    errorYes,errorNo,ok:=c.branch(checked.errorGuard,errorTest)
    if !ok{return fail("actual error branch edges")}
    values,ok:=c.returnAt(checked.errorReturn,errorYes)
    if !ok||!c.zero(values[0],checked.errorReturn.Results[0],checked.appendLocal.Type(),errorYes)||
        !c.load(values[1],checked.errorReturn.Results[1],errorSlot,errorYes){return fail("actual error return nil bytes and same original error local")}
    emptyCond:=ast.Unparen(checked.emptyGuard.Cond).(*ast.BinaryExpr)
    emptyTest,ok:=c.find(emptyCond,IRBinary)
    if !ok||emptyTest.op.Token!=token.EQL||len(emptyTest.op.Inputs)!=2||len(emptyTest.op.Results)!=1||
        !typedIRArchivedProjectedCheckedBooleanType(info.TypeOf(emptyCond),c.typeOf(emptyTest.op.Results[0]))||!c.mark(emptyTest)||
        !c.falseContinuation(checked.errorGuard,errorNo,emptyTest.point.Block)||
        !c.length(emptyTest.op.Inputs[0],checked.emptyLength,"len",IRLen,byteSlot,emptyTest.point.Block)||
        !c.zeroInt(emptyTest.op.Inputs[1],emptyCond.Y,emptyTest.point.Block){return fail("actual error false edge and exact local length zero test")}
    emptyYes,emptyNo,ok:=c.branch(checked.emptyGuard,emptyTest)
    if !ok{return fail("actual empty branch edges")}
    values,ok=c.returnAt(checked.emptyReturn,emptyYes)
    if !ok{return fail("actual nonnil empty source return")}
    empty,ok:=c.producer(values[0],checked.emptyLiteral,IRComposite,checked.appendLocal.Type())
    if !ok||empty.point.Block!=emptyYes||len(empty.op.Inputs)!=0||len(empty.op.CompositeKeys)!=0||empty.op.Index!=0||!c.mark(empty)||
        !c.zero(values[1],checked.emptyReturn.Results[1],checked.errorLocal.Type(),emptyYes){return fail("actual nonnil empty byte literal and nil error")}
    capCond:=ast.Unparen(checked.capacityGuard.Cond).(*ast.BinaryExpr)
    capTest,ok:=c.find(capCond,IRBinary)
    if !ok||capTest.op.Token!=token.EQL||len(capTest.op.Inputs)!=2||len(capTest.op.Results)!=1||
        !typedIRArchivedProjectedCheckedBooleanType(info.TypeOf(capCond),c.typeOf(capTest.op.Results[0]))||!c.mark(capTest)||
        !c.falseContinuation(checked.emptyGuard,emptyNo,capTest.point.Block)||
        !c.length(capTest.op.Inputs[0],checked.capacityValue,"cap",IRCap,byteSlot,capTest.point.Block)||
        !c.length(capTest.op.Inputs[1],checked.capacityLength,"len",IRLen,byteSlot,capTest.point.Block){return fail("actual empty false edge and exact same local cap/len equality")}
    capYes,capNo,ok:=c.branch(checked.capacityGuard,capTest)
    if !ok{return fail("actual equal-capacity branch edges")}
    values,ok=c.returnAt(checked.capacityReturn,capYes)
    if !ok||!c.load(values[0],checked.capacityReturn.Results[0],byteSlot,capYes)||
        !c.zero(values[1],checked.capacityReturn.Results[1],checked.errorLocal.Type(),capYes){return fail("actual equal-capacity return same original slice")}
    makeOp,ok:=c.find(checked.makeCall,IRMake)
    if !ok||!c.falseContinuation(checked.capacityGuard,capNo,makeOp.point.Block)||!c.builtin(makeOp,"make",1,1)||
        !types.Identical(c.typeOf(makeOp.op.Results[0]),checked.ownedLocal.Type())||
        !c.length(makeOp.op.Inputs[0],checked.ownedLength,"len",IRLen,byteSlot,makeOp.point.Block)||
        !c.declareStore(checked.ownedAssign,checked.ownedAssign.Lhs[0],ownedSlot,makeOp.op.Results[0],makeOp.point.Block,makeOp.point.Instruction){
        return fail("actual unequal-capacity false edge and exact fresh make length/store")}
    copyOp,ok:=c.find(checked.copyCall,IRCopy)
    if !ok||copyOp.point.Block!=makeOp.point.Block||copyOp.point.Instruction<=makeOp.point.Instruction||
        !c.builtin(copyOp,"copy",2,0)||!c.load(copyOp.op.Inputs[0],checked.copyCall.Args[0],ownedSlot,copyOp.point.Block)||
        !c.load(copyOp.op.Inputs[1],checked.copyCall.Args[1],byteSlot,copyOp.point.Block){return fail("actual exact fresh-destination original-source copy")}
    values,ok=c.returnAt(checked.ownedReturn,copyOp.point.Block)
    if !ok||!c.load(values[0],checked.ownedReturn.Results[0],ownedSlot,copyOp.point.Block)||
        c.producers[values[0]].point.Instruction<=copyOp.point.Instruction||
        !c.zero(values[1],checked.ownedReturn.Results[1],checked.errorLocal.Type(),copyOp.point.Block)||!c.complete(){
        return fail("actual fresh copied owned return and complete CFG/value/place census, no extra effects")}
    out:=&typedIRArchivedNilAppendGetIR{Status:"checked_actual_archived_nil_append_owned_byte_result_ir_only_no_provider_authority",
        Caller:id,Lower:ref.Instance,Call:call.point,Method:mb.point,Receiver:mb.op.Inputs[0],Key:call.op.Inputs[0],NilDestination:call.op.Inputs[1],
        MethodValue:call.op.Callee,LowerBytes:rb,LowerError:re,ByteSlot:byteSlot,ErrorSlot:errorSlot,OwnedSlot:ownedSlot,
        ErrorGuard:errorTest.point.Block,EmptyGuard:emptyTest.point.Block,CapacityGuard:capTest.point.Block,
        ErrorReturn:errorYes,EmptyReturn:emptyYes,CapacityReturn:capYes,OwnedReturn:copyOp.point.Block,Make:makeOp.point,Copy:copyOp.point,
        source:source,program:p,bindings:b,frame:f,checked:checked,generatedLower:generated}
    if neutral{out.Status="checked_actual_ordinary_neutral_nil_append_owned_byte_result_ir_only_no_provider_authority"}
    if generated!=nil{out.Status="checked_actual_archived_generated_nil_append_owned_byte_result_ir_only_no_provider_authority"}
    return out,nil
}
