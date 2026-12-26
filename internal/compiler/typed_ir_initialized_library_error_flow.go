package compiler

// A bounded compositional ordinary byte/error result provenance. This
// is a proof over actual verified typed IR, not a replacement error
// interpreter or a source rewriting rule. First domain: acyclic local
// call chains and reachable CFGs, direct unaliased error local slots,
// nil or the existing original initialized text-error singleton roots.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "sort"
)

type typedIRInitializedLibraryErrorFlowReturn struct {
    Source IRSpan
    Block IRBlockID
    ErrorValue IRValueID
    PossibleRoots []IRSymbolID // zero denotes canonical nil
}
type typedIRInitializedLibraryErrorFlowFrame struct {
    Name string
    Symbol IRSymbolID
    Instance IRInstanceID
    Source IRSpan
    ErrorOrdinal int
    Returns []typedIRInitializedLibraryErrorFlowReturn
}
type typedIRInitializedLibraryErrorFlowCall struct {
    Caller,Callee IRSymbolID
    Instance IRInstanceID
    Block IRBlockID
    Instruction,ResultOrdinal int
    Source IRSpan
    PossibleRoots []IRSymbolID
}
type typedIRInitializedLibraryErrorFlow struct {
    selected map[IRSymbolID][]typedIRInitializedLibraryErrorFlowReturn
    frames []typedIRInitializedLibraryErrorFlowFrame
    calls []typedIRInitializedLibraryErrorFlowCall
}

func typedIRInitializedLibraryErrorTupleFor(p *IRProgram,b *typedIRInstanceBindings,roots []typedIRInitializedLibraryRoot,constructors *typedIRSelectedTextErrorCalls)(*typedIRInitializedLibraryErrorTupleScope,error){
    // Retain the already-qualified direct result path and v1 receipt
    // exactly. Choose the compositional path only for an actual checked
    // non-direct result expression in a selected source root.
    if p==nil{return typedIRInitializedLibraryDirectErrorTupleFor(p,roots,constructors)}
    globals:=map[types.Object]bool{}
    if constructors!=nil{for _,site:=range constructors.sites{if site.initializer!=nil{globals[site.initializer.variable]=true}}}
    var directRows,flowRows []typedIRInitializedLibraryRoot
    selected:=map[IRSymbolID]bool{}
    for _,row:=range roots{
        if !row.ByteErrorTuple{continue}
        if row.Symbol==0||selected[row.Symbol]{return nil,typedIRInitializedLibraryErrorFlowFailure("distinct actual selected byte/error result roots")}
        selected[row.Symbol]=true
        if row.frame==nil||row.frame.Body==nil{return typedIRInitializedLibraryDirectErrorTupleFor(p,roots,constructors)}
        source:=p.SourcePackage(row.frame.Package)
        if source==nil||source.Info==nil{return typedIRInitializedLibraryDirectErrorTupleFor(p,roots,constructors)}
        flow:=false
        ast.Inspect(row.frame.Body,func(n ast.Node)bool{
            stmt,ok:=n.(*ast.ReturnStmt)
            if !ok{return true}
            if len(stmt.Results)!=2{flow=true;return true}
            obj:=typedIRInitializedLibraryErrorReturnObject(stmt.Results[1],source.Info)
            if obj!=types.Universe.Lookup("nil")&&!globals[obj]{flow=true}
            return true
        })
        if flow{flowRows=append(flowRows,row)}else{directRows=append(directRows,row)}
    }
    if len(flowRows)==0{return typedIRInitializedLibraryDirectErrorTupleFor(p,roots,constructors)}
    if len(directRows)==0{return typedIRInitializedLibraryErrorFlowFor(p,b,roots,constructors)}
    // Each selected frame uses its own original source/IR proof. A
    // direct loop need not qualify the unrelated acyclic flow analyzer.
    // Both subproofs examine the complete actual lowered program for
    // mutable singleton roots; combining them does not weaken that
    // census or let either subproof invent an origin.
    direct,err:=typedIRInitializedLibraryDirectErrorTupleFor(p,directRows,constructors)
    if err!=nil{return nil,err}
    flow,err:=typedIRInitializedLibraryErrorFlowFor(p,b,flowRows,constructors)
    if err!=nil{return nil,err}
    if direct==nil||flow==nil||direct.flow!=nil||flow.flow==nil||
        len(direct.returns)!=len(directRows)||len(flow.flow.selected)!=len(flowRows){
        return nil,typedIRInitializedLibraryErrorFlowFailure("complete distinct actual direct and flow export proofs")
    }
    for _,row:=range directRows{
        if len(direct.returns[row.Symbol])==0||flow.flow.selected[row.Symbol]!=nil{
            return nil,typedIRInitializedLibraryErrorFlowFailure("same actual direct selected export")
        }
    }
    for _,row:=range flowRows{
        if len(flow.flow.selected[row.Symbol])==0||direct.returns[row.Symbol]!=nil{
            return nil,typedIRInitializedLibraryErrorFlowFailure("same actual flow selected export")
        }
    }
    bySymbol:=map[IRSymbolID]typedIRInitializedLibraryErrorRoot{}
    for _,scope:=range []*typedIRInitializedLibraryErrorTupleScope{direct,flow}{
        for _,root:=range scope.roots{
            if previous,ok:=bySymbol[root.Symbol];ok&&previous!=root{
                return nil,typedIRInitializedLibraryErrorFlowFailure("same actual immutable singleton root identity")
            }
            bySymbol[root.Symbol]=root
        }
    }
    combined:=&typedIRInitializedLibraryErrorTupleScope{roots:[]typedIRInitializedLibraryErrorRoot{},returns:direct.returns,flow:flow.flow}
    for _,root:=range bySymbol{combined.roots=append(combined.roots,root)}
    sort.Slice(combined.roots,func(i,j int)bool{
        a,b:=combined.roots[i],combined.roots[j]
        if a.Package!=b.Package{return a.Package<b.Package}
        return a.Variable<b.Variable
    })
    return combined,nil
}

func typedIRInitializedLibraryIsErrorType(p *IRProgram,id IRTypeID)bool{
    return p!=nil&&id!=0&&int(id)<len(p.Types)&&types.Identical(p.Types[id].Go,types.Universe.Lookup("error").Type())
}
func typedIRInitializedLibraryIsErrorValue(p *IRProgram,f *IRFunction,id IRValueID)bool{
    return f!=nil&&id!=0&&int(id)<len(f.Values)&&typedIRInitializedLibraryIsErrorType(p,f.Values[id].Type)
}
func typedIRInitializedLibraryErrorFactUnion(a,b []IRSymbolID)[]IRSymbolID{
    // nil slice is unknown; {0} is known canonical nil. Never drop an
    // unknown incoming arm or mistake it for the nil-interface value.
    if len(a)==0||len(b)==0{return nil}
    seen:=map[IRSymbolID]bool{}
    for _,v:=range a{seen[v]=true};for _,v:=range b{seen[v]=true}
    out:=make([]IRSymbolID,0,len(seen))
    for v:=range seen{out=append(out,v)}
    sort.Slice(out,func(i,j int)bool{return out[i]<out[j]})
    return out
}
type typedIRInitializedLibraryErrorFlowAnalyzer struct {
    p *IRProgram
    b *typedIRInstanceBindings
    globals map[IRSymbolID]*typedIRSelectedTextErrorInitStore
    active map[IRSymbolID]bool
    summarized map[IRSymbolID]typedIRInitializedLibraryErrorFlowFrame
    calls []typedIRInitializedLibraryErrorFlowCall
}
func typedIRInitializedLibraryErrorFlowFailure(detail string)error{
    return fmt.Errorf("unproved actual initialized library compositional error result: %s",detail)
}

func (a *typedIRInitializedLibraryErrorFlowAnalyzer)frameFor(f *IRFunction)(typedIRInitializedLibraryErrorFlowFrame,error){
    fail:=func(detail string)(typedIRInitializedLibraryErrorFlowFrame,error){return typedIRInitializedLibraryErrorFlowFrame{},typedIRInitializedLibraryErrorFlowFailure(detail)}
    p,b:=a.p,a.b
    if f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||f.Instance==0||p.Function(f.Symbol)!=f||
        f.InitOwner||f.Decl==nil||f.Body!=f.Decl.Body||f.Receiver!=0||f.Closure!=0||f.RangeDeferOwner!=0{
        return fail("actual receiverless ordinary checked direct error-result frame")
    }
    if row,ok:=a.summarized[f.Symbol];ok{return row,nil}
    if a.active[f.Symbol]{return fail("acyclic direct local error-result call graph")}
    a.active[f.Symbol]=true
    defer delete(a.active,f.Symbol)
    origin,_:=p.Symbols[f.Symbol].Object.(*types.Func)
    source:=p.SourcePackage(f.Package)
    inst:=b.Graph.Instance(f.Instance)
    if origin==nil||origin.Origin()!=origin||source==nil||source.Info==nil||origin.Pkg()!=source.Type||inst==nil||inst.External||
        inst.Origin!=origin||inst.Package!=source||inst.Decl!=f.Decl||len(inst.Args)!=0||
        b.functions[f.Instance]!=f.Symbol||len(b.Graph.byOrigin[origin])!=1||b.Graph.byOrigin[origin][0]!=f.Instance{
        return fail("same actual unique checked local instance and source")
    }
    sig,_:=origin.Type().(*types.Signature)
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
        len(f.Results)!=sig.Results().Len()||len(f.Params)!=sig.Params().Len(){return fail("actual fixed checked signature")}
    for j,id:=range f.Params{
        param:=sig.Params().At(j)
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[p.Symbols[id].Type].Go,param.Type()){
            return fail("same actual checked local parameter slot type")
        }
        if irRuntimeInterface(param.Type()){return fail("no interface parameter in compositional error-result frame")}
    }
    errorOrdinal:=-1
    for j,id:=range f.Results{
        result:=sig.Results().At(j)
        if result.Name()!=""||id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[p.Symbols[id].Type].Go,result.Type()){
            return fail("same actual unnamed checked result slots")
        }
        if types.Identical(result.Type(),types.Universe.Lookup("error").Type()){
            if errorOrdinal>=0||!typedIRInitializedLibraryIsErrorType(p,p.Symbols[id].Type){
                return fail("exact one checked error result ordinal")
            }
            errorOrdinal=j
        }
    }
    if errorOrdinal<0{return fail("actual checked error result")}
    lexical:=map[IRSpan]*ast.ReturnStmt{}
    callSource:=map[IRSpan]*ast.CallExpr{}
    good:=true
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.FuncLit:good=false;return false
        case *ast.CallExpr:
            span:=p.SpanNode(x)
            if callSource[span]!=nil{good=false;return false}
            callSource[span]=x
        case *ast.ReturnStmt:
            if len(x.Results)!=sig.Results().Len(){
                if len(x.Results)!=1{good=false;return false}
                if _,ok:=ast.Unparen(x.Results[0]).(*ast.CallExpr);!ok{good=false;return false}
                t,_:=source.Info.TypeOf(x.Results[0]).(*types.Tuple)
                if t==nil||t.Len()!=sig.Results().Len(){good=false;return false}
                for j:=0;j<t.Len();j++{if !types.AssignableTo(t.At(j).Type(),sig.Results().At(j).Type()){good=false;return false}}
            }
            span:=p.SpanNode(x)
            if lexical[span]!=nil{good=false;return false}
            lexical[span]=x
        }
        return good
    })
    if !good||len(lexical)==0{return fail("actual explicit checked source return alternatives")}
    // Local storage is closed and direct. No pointer to the slot is
    // ever formed, passed or retained; values may be copied normally.
    locals:=map[IRSymbolID]bool{}
    for _,id:=range f.Locals{
        if id==0||int(id)>=len(p.Symbols){return fail("actual local symbol inventory")}
        row:=p.Symbols[id]
        if !typedIRInitializedLibraryIsErrorType(p,row.Type){continue}
        if row.Global||row.External||row.Kind!=IRSymbolVar{return fail("actual private error local")}
        if _,ok:=row.Object.(*types.Var);!ok{return fail("actual checked source error local variable")}
        locals[id]=true
    }
    localPlaces:=map[IRPlaceID]IRSymbolID{}
    for _,place:=range f.Places[1:]{
        if !locals[place.Symbol]{continue}
        if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{
            return fail("only direct error local places")
        }
        localPlaces[place.ID]=place.Symbol
    }
    for _,place:=range f.Places[1:]{if localPlaces[place.Parent]!=0{return fail("no derived error local places")}}
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if locals[i.Symbol]&&i.Op!=IRDeclare{return fail("unexpected error local symbol operation")}
        for _,place:=range i.Places{if localPlaces[place]!=0&&
            (i.Op!=IRLoad&&i.Op!=IRStore||len(i.Places)!=1){return fail("no error local address or unsupported access")}}
    }}
    // Process actual reachable CFG in topological order. No loop/unknown
    // fixpoint, named/deferred result, or omitted original return.
    if f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail("actual entry block")}
    reachable:=map[IRBlockID]bool{}
    pending:=[]IRBlockID{f.Entry}
    for len(pending)!=0{
        id:=pending[len(pending)-1];pending=pending[:len(pending)-1]
        if reachable[id]{continue}
        if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return fail("actual CFG target")}
        reachable[id]=true
        pending=append(pending,f.Blocks[id].Term.Targets...)
    }
    degree:=map[IRBlockID]int{}
    predecessors:=map[IRBlockID][]IRBlockID{}
    for id:=range reachable{
        for _,target:=range f.Blocks[id].Term.Targets{
            if !reachable[target]{return fail("complete reachable CFG")}
            degree[target]++
            predecessors[target]=append(predecessors[target],id)
        }
    }
    if degree[f.Entry]!=0{return fail("acyclic error-result CFG entry")}
    queue:=[]IRBlockID{f.Entry}
    actual:=typedIRInitializedLibraryErrorFlowFrame{Name:origin.Pkg().Path()+"."+origin.Name(),Symbol:f.Symbol,Instance:f.Instance,Source:p.SpanNode(f.Decl),ErrorOrdinal:errorOrdinal}
    facts:=map[IRValueID][]IRSymbolID{}
    states:=map[IRBlockID]map[IRSymbolID][]IRSymbolID{}
    processed:=0
    for len(queue)!=0{
        id:=queue[0];queue=queue[1:];processed++
        block:=f.Blocks[id]
        state:=map[IRSymbolID][]IRSymbolID{}
        for _,parent:=range predecessors[id]{
            previous,ok:=states[parent];if !ok{return fail("actual complete predecessor state")}
            for symbol:=range locals{
                if _,ok:=state[symbol];!ok{state[symbol]=previous[symbol]}else{
                    state[symbol]=typedIRInitializedLibraryErrorFactUnion(state[symbol],previous[symbol])
                }
            }
        }
        for index,i:=range block.Instrs{
            if i.Op==IRDeclare&&locals[i.Symbol]{
                if !typedIRInitializedLibraryIsErrorType(p,i.Type)||len(i.Results)!=0||len(i.Inputs)!=0||len(i.Places)!=0{
                    return fail("actual zero-valued local error declaration")
                }
                state[i.Symbol]=[]IRSymbolID{0}
            }
            if i.Op==IRStore&&len(i.Places)==1&&localPlaces[i.Places[0]]!=0{
                if len(i.Inputs)!=1||!typedIRInitializedLibraryIsErrorValue(p,f,i.Inputs[0]){return fail("actual typed local error store")}
                state[localPlaces[i.Places[0]]]=facts[i.Inputs[0]]
            }
            for ordinal,result:=range i.Results{
                if !typedIRInitializedLibraryIsErrorValue(p,f,result){continue}
                if _,ok:=facts[result];ok{return fail("unique actual error value producer")}
                var fact []IRSymbolID
                switch i.Op{
                case IRZero:
                    if len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1{return fail("actual typed zero error")}
                    fact=[]IRSymbolID{0}
                case IRLoad:
                    if len(i.Inputs)!=0||len(i.Places)!=1||len(i.Results)!=1{return fail("actual typed error load")}
                    placeID:=i.Places[0]
                    if placeID==0||int(placeID)>=len(f.Places){return fail("actual typed error place")}
                    place:=f.Places[placeID]
                    if place.Kind==IRPlaceSymbol&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0{
                        if a.globals[place.Symbol]!=nil{fact=[]IRSymbolID{place.Symbol}}else if localPlaces[placeID]!=0{fact=state[place.Symbol]}
                    }
                case IRCall:
                    if i.Callee!=0||i.Symbol==0||i.Instance==0||i.Receiver!=IRReceiverNone{return fail("exact direct local error-producing call")}
                    call:=callSource[i.Span]
                    if call==nil||int(i.Symbol)>=len(p.Symbols)||typedIRInitializedLibraryErrorReturnObject(call.Fun,source.Info)!=p.Symbols[i.Symbol].Object{
                        return fail("actual checked direct local error call source")
                    }
                    callee:=p.Function(i.Symbol)
                    if callee==nil||callee.Instance!=i.Instance||b.functions[i.Instance]!=i.Symbol||
                        len(callee.Results)!=len(i.Results){return fail("actual same local call result ABI")}
                    frame,err:=a.frameFor(callee);if err!=nil{return typedIRInitializedLibraryErrorFlowFrame{},err}
                    if frame.ErrorOrdinal!=ordinal{return fail("actual direct call error result ordinal")}
                    for j,ret:=range frame.Returns{
                        if j==0{fact=ret.PossibleRoots}else{fact=typedIRInitializedLibraryErrorFactUnion(fact,ret.PossibleRoots)}
                    }
                    a.calls=append(a.calls,typedIRInitializedLibraryErrorFlowCall{f.Symbol,callee.Symbol,i.Instance,id,index,ordinal,i.Span,append([]IRSymbolID(nil),fact...)})
                default:
                    // Interface boxing/assertion, external/error-return
                    // provider, and unknown producer have no authority.
                }
                facts[result]=fact
            }
        }
        if block.Term.Kind==IRReturn{
            stmt:=lexical[block.Term.Span]
            if stmt==nil||block.Term.UseResultSlots||len(block.Term.Inputs)!=sig.Results().Len(){
                return fail("same actual explicit source/return CFG")
            }
            delete(lexical,block.Term.Span)
            result:=block.Term.Inputs[errorOrdinal]
            fact:=facts[result]
            if !typedIRInitializedLibraryIsErrorValue(p,f,result)||len(fact)==0{return fail("unknown error return provenance")}
            actual.Returns=append(actual.Returns,typedIRInitializedLibraryErrorFlowReturn{block.Term.Span,id,result,append([]IRSymbolID(nil),fact...)})
        }
        states[id]=state
        for _,target:=range block.Term.Targets{
            degree[target]--;if degree[target]==0{queue=append(queue,target)}
        }
    }
    if processed!=len(reachable){return fail("acyclic reachable error-result CFG")}
    if len(lexical)!=0||len(actual.Returns)==0{return fail("complete actual source/CFG return census")}
    sort.Slice(actual.Returns,func(i,j int)bool{return actual.Returns[i].Block<actual.Returns[j].Block})
    a.summarized[f.Symbol]=actual
    return actual,nil
}

func typedIRInitializedLibraryErrorFlowFor(p *IRProgram,b *typedIRInstanceBindings,roots []typedIRInitializedLibraryRoot,constructors *typedIRSelectedTextErrorCalls)(*typedIRInitializedLibraryErrorTupleScope,error){
    fail:=func(detail string)(*typedIRInitializedLibraryErrorTupleScope,error){return nil,typedIRInitializedLibraryErrorFlowFailure(detail)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil{return fail("same actual checked ordinary graph")}
    var sites []typedIRSelectedTextErrorCallReceipt
    if constructors!=nil{
        if constructors.stock==nil||constructors.stock.program!=p||constructors.stock.bindings!=b{return fail("same actual checked constructor proof")}
        if err:=constructors.revalidate(constructors.stock);err!=nil{return nil,err}
        sites=constructors.sites
    }
    a:=&typedIRInitializedLibraryErrorFlowAnalyzer{p:p,b:b,globals:map[IRSymbolID]*typedIRSelectedTextErrorInitStore{},active:map[IRSymbolID]bool{},
        summarized:map[IRSymbolID]typedIRInitializedLibraryErrorFlowFrame{}}
    for _,row:=range sites{
        init:=row.initializer
        if init==nil||init.variable==nil||init.symbol==0||a.globals[init.symbol]!=nil{return fail("actual distinct initialized singleton globals")}
        a.globals[init.symbol]=init
    }
    flow:=&typedIRInitializedLibraryErrorFlow{selected:map[IRSymbolID][]typedIRInitializedLibraryErrorFlowReturn{}}
    used:=map[IRSymbolID]bool{}
    for _,row:=range roots{
        if !row.ByteErrorTuple{continue}
        actual,err:=a.frameFor(row.frame);if err!=nil{return nil,err}
        if actual.Symbol!=row.Symbol||actual.ErrorOrdinal!=1||flow.selected[row.Symbol]!=nil{return fail("same actual selected byte/error frame")}
        flow.selected[row.Symbol]=actual.Returns
        for _,ret:=range actual.Returns{for _,id:=range ret.PossibleRoots{if id!=0{used[id]=true}}}
    }
    if len(flow.selected)==0{return fail("actual selected error alternatives")}
    for _,row:=range a.summarized{
        flow.frames=append(flow.frames,row)
        for _,ret:=range row.Returns{for _,id:=range ret.PossibleRoots{if id!=0{used[id]=true}}}
    }
    immutable,err:=typedIRInitializedLibraryImmutableErrorRoots(p,a.globals,used);if err!=nil{return nil,err}
    sort.Slice(flow.frames,func(i,j int)bool{return flow.frames[i].Symbol<flow.frames[j].Symbol})
    flow.calls=a.calls
    sort.Slice(flow.calls,func(i,j int)bool{
        x,y:=flow.calls[i],flow.calls[j]
        if x.Caller!=y.Caller{return x.Caller<y.Caller}
        if x.Block!=y.Block{return x.Block<y.Block}
        return x.Instruction<y.Instruction
    })
    return &typedIRInitializedLibraryErrorTupleScope{roots:immutable,flow:flow},nil
}

func typedIRInitializedLibraryErrorFlowReceipt(plan *typedIRInitializedLibraryPlan)([]byte,error){
    type exportRow struct{
        Name string
        InputParameters []int
        Returns []typedIRInitializedLibraryErrorFlowReturn
    }
    if plan==nil||plan.errorTupleScope==nil||plan.errorTupleScope.flow==nil{return nil,typedIRInitializedLibraryErrorFlowFailure("actual compositional receipt")}
    flow:=plan.errorTupleScope.flow
    exports:=[]exportRow{}
    for _,root:=range plan.roots{if root.ByteErrorTuple{
        exports=append(exports,exportRow{root.Name,append([]int{},root.byteInputParameters...),flow.selected[root.Symbol]})
    }}
    receipt:=struct{
        Schema,Status string
        Exports []exportRow
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        Frames []typedIRInitializedLibraryErrorFlowFrame
        Calls []typedIRInitializedLibraryErrorFlowCall
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PostInitializationSessionOnly,PublicRawGoErrors bool
    }{"go2rust-initialized-library-byte-error-results/v2","actual_checked_compositional_error_flow_and_byte_result_emission_not_executed",
        exports,plan.errorTupleScope.roots,flow.frames,flow.calls,true,true,true,true,true,false}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}

func typedIRInitializedLibraryMixedErrorReceipt(plan *typedIRInitializedLibraryPlan)([]byte,error){
    type exportRow struct{
        Name string
        InputParameters []int
        Proof string
        DirectReturns []typedIRInitializedLibraryErrorReturn `json:",omitempty"`
        FlowReturns []typedIRInitializedLibraryErrorFlowReturn `json:",omitempty"`
    }
    if plan==nil||plan.errorTupleScope==nil||plan.errorTupleScope.flow==nil||len(plan.errorTupleScope.returns)==0{
        return nil,typedIRInitializedLibraryErrorFlowFailure("actual mixed direct/compositional receipt")
    }
    scope:=plan.errorTupleScope
    exports:=[]exportRow{}
    directCount,flowCount:=0,0
    for _,root:=range plan.roots{
        if !root.ByteErrorTuple{continue}
        row:=exportRow{Name:root.Name,InputParameters:append([]int{},root.byteInputParameters...)}
        direct,flow:=scope.returns[root.Symbol],scope.flow.selected[root.Symbol]
        if len(direct)!=0&&len(flow)==0{
            row.Proof="direct";row.DirectReturns=direct;directCount++
        }else if len(flow)!=0&&len(direct)==0{
            row.Proof="compositional";row.FlowReturns=flow;flowCount++
        }else{return nil,typedIRInitializedLibraryErrorFlowFailure("distinct actual mixed selected proof receipt")}
        exports=append(exports,row)
    }
    if directCount!=len(scope.returns)||flowCount!=len(scope.flow.selected){return nil,typedIRInitializedLibraryErrorFlowFailure("complete actual mixed selected proof receipt")}
    receipt:=struct{
        Schema,Status string
        Exports []exportRow
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        Frames []typedIRInitializedLibraryErrorFlowFrame
        Calls []typedIRInitializedLibraryErrorFlowCall
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PostInitializationSessionOnly,PublicRawGoErrors bool
    }{"go2rust-initialized-library-byte-error-results/v3","actual_checked_mixed_direct_compositional_error_and_byte_result_emission_not_executed",
        exports,scope.roots,scope.flow.frames,scope.flow.calls,true,true,true,true,true,false}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}
