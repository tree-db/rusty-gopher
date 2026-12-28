package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "sort"
)

type typedIRArchiveRootObservationIRCall struct{
    Source typedIRArchiveDiagnosticSourceCall `json:"source"`
    Cut *typedIRArchiveDiagnosticSourceDeclaration `json:"cut,omitempty"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    MethodValue IRValueID `json:"method_value,omitempty"`
    ReceiverValue IRValueID `json:"receiver_value,omitempty"`
    DiscardedResults bool `json:"discarded_results,omitempty"`
    CrossBlockMethod bool `json:"cross_block_method,omitempty"`
    Inputs []IRValueID `json:"inputs"`
    Results []IRValueID `json:"results"`
}
type typedIRArchiveRootObservationIRGlobal struct{
    Name string `json:"name"`
    Kind string `json:"kind"`
    Type string `json:"type"`
    GoFile string `json:"go_file"`
    Start int `json:"start"`
    End int `json:"end"`
    SHA256 string `json:"sha256"`
}
type typedIRArchiveRootObservationIRInstruction struct{
    typedIRArchiveLocalIRInstruction
    Receiver IRReceiverMode `json:"receiver"`
    DeclaringReceiver IRTypeID `json:"declaring_receiver,omitempty"`
    ExtractIndex int `json:"index_operand"`
    CompositeKeys [][]int `json:"composite_keys,omitempty"`
    Ellipsis bool `json:"ellipsis"`
    ConstantKind int `json:"constant_kind,omitempty"`
}
type typedIRArchiveRootObservationIRTerm struct{
    Block IRBlockID `json:"block"`
    Kind IRTermKind `json:"kind"`
    Inputs []IRValueID `json:"inputs"`
    Targets []IRBlockID `json:"targets"`
    UseResultSlots bool `json:"use_result_slots"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveRootObservationIRReport struct{
    Schema string `json:"schema"`
    Root string `json:"root"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Declaration *typedIRArchiveDiagnosticSourceDeclaration `json:"declaration,omitempty"`
    StartupExpanded bool `json:"startup_expanded"`
    EmissionAuthority bool `json:"emission_authority"`
    ProviderAuthority bool `json:"provider_authority"`
    CutImplementationAuthority bool `json:"cut_implementation_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
    Entry IRBlockID `json:"entry"`
    MutableFormal IRSymbolID `json:"mutable_formal"`
    RootCallback *typedIRArchiveRootCallbackReceipt `json:"root_callback,omitempty"`
    RootCallbackBroad *typedIRArchiveRootCallbackBroadReceipt `json:"root_callback_broad,omitempty"`
    ReadOnlyTuple *typedIRArchiveReadOnlyTupleReceipt `json:"read_only_tuple,omitempty"`
    ReadOnlyScalar *typedIRArchiveReadOnlyScalarReceipt `json:"read_only_scalar,omitempty"`
    ReadOnlyLexical *typedIRArchiveReadOnlyLexicalReceipt `json:"read_only_lexical,omitempty"`
    ReadOnlyScalarSwitch *typedIRFocusedScalarSwitchProof `json:"read_only_scalar_switch,omitempty"`
    TypeRows int `json:"type_rows"`
    Blocks int `json:"blocks"`
    Instructions int `json:"instructions"`
    Values int `json:"values"`
    Places int `json:"places"`
    Operations map[string]int `json:"operations"`
    Calls []typedIRArchiveRootObservationIRCall `json:"calls"`
    Globals []typedIRArchiveRootObservationIRGlobal `json:"source_globals"`
    FormalRows []typedIRArchiveLocalIRFormal `json:"formal_rows"`
    ValueRows []typedIRArchiveLocalIRValue `json:"value_rows"`
    PlaceRows []typedIRArchiveLocalIRPlace `json:"place_rows"`
    InstructionRows []typedIRArchiveRootObservationIRInstruction `json:"instruction_rows"`
    Terminators []typedIRArchiveRootObservationIRTerm `json:"terminators"`
    Fragment *typedIRFocusedRootObservationFragmentObservation `json:"fragment,omitempty"`
}

// The independently checked AST role is the only authority to omit
// result IDs. A genuine result-bearing expression statement has no
// physical result IDs; all other typed calls retain exact result arity.
func typedIRRootObservationResultArity(declared,actual int,discarded bool)bool{
    if declared<0||actual<0{return false}
    if discarded{return declared>0&&actual==0}
    return actual==declared
}

// The ordinary verifier already checks SSA dominance. For this separate
// source/receiver rejoin, independently require a bounded actual CFG
// path from entry to both producer and use and no path that bypasses
// the producer block. A same-block use retains exact instruction order.
func typedIRRootObservationProducerDominates(f *IRFunction,producer typedIRArchiveRootCutProducer,block IRBlockID,index int)bool{
    if f==nil||len(f.Blocks)<=1||len(f.Blocks)>257{return false}
    valid:=func(id IRBlockID)bool{return id>0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    if !valid(f.Entry)||!valid(producer.block)||!valid(block)||producer.index<0||producer.index>=len(f.Blocks[producer.block].Instrs)||
        index<0||index>=len(f.Blocks[block].Instrs){return false}
    if producer.block==block{return producer.index<index}
    for n:=1;n<len(f.Blocks);n++{
        b:=f.Blocks[n]
        if b.ID!=IRBlockID(n)||len(b.Term.Targets)>2{return false}
        for _,to:=range b.Term.Targets{if !valid(to){return false}}
    }
    reaches:=func(target,omit IRBlockID)bool{
        visited:=make([]bool,len(f.Blocks));work:=[]IRBlockID{f.Entry}
        for len(work)>0{
            next:=work[len(work)-1];work=work[:len(work)-1]
            if next==omit||visited[next]{continue}
            if next==target{return true}
            visited[next]=true
            work=append(work,f.Blocks[next].Term.Targets...)
        }
        return false
    }
    return reaches(producer.block,0)&&reaches(block,0)&&!reaches(block,producer.block)
}

func(s *typedIRArchiveFocusRootObservationPlan) verifiedIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootObservationIRReport,error){
    fail:=func(reason string)(*typedIRArchiveRootObservationIRReport,error){return nil,fmt.Errorf("focused root observation physical IR: %s",reason)}
    if s==nil||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!s.matchesGraph(b.Graph,s.root)||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||p.Functions[0]!=f||p.Function(f.Symbol)!=f||
        f.Decl!=s.root.decl||f.Body!=s.root.decl.Body||f.Receiver!=0||f.InitOwner||f.Closure!=0||
        len(p.Types)>4097||len(p.Symbols)>8193||typedIRFocusedLocalExtent(f)!=nil{return fail("exact bounded private verified root")}
    goType:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    same:=func(id IRTypeID,want types.Type)bool{actual:=goType(id);return actual!=nil&&want!=nil&&types.Identical(actual,want)}
    value:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return goType(f.Values[id].Type)}
    spanRow:=func(sp IRSpan)(typedIRArchiveLocalIRSpan,error){
        if sp.File==0{return typedIRArchiveLocalIRSpan{},nil}
        if sp.File!=f.File||sp.Start<s.root.row.Start||sp.End<sp.Start||sp.End>s.root.row.End{return typedIRArchiveLocalIRSpan{},fmt.Errorf("different physical root observation source span")}
        return typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},nil
    }
    typeName:=func(id IRTypeID)(string,error){
        t:=goType(id);if t==nil{return "",fmt.Errorf("different physical root observation Go type")}
        return budget.typeText(t)
    }
    out:=&typedIRArchiveRootObservationIRReport{Schema:"go2rust-archive-diagnostic-root-observation/v1",Root:s.root.row.ID,Status:"local_ir_observed",Declaration:&s.root.row,
        Entry:f.Entry,TypeRows:len(p.Types)-1,Blocks:len(f.Blocks)-1,Values:len(f.Values)-1,Places:len(f.Places)-1,Operations:map[string]int{},
        Calls:[]typedIRArchiveRootObservationIRCall{},Globals:[]typedIRArchiveRootObservationIRGlobal{},FormalRows:[]typedIRArchiveLocalIRFormal{},
        ValueRows:[]typedIRArchiveLocalIRValue{},PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveRootObservationIRInstruction{},Terminators:[]typedIRArchiveRootObservationIRTerm{}}
    sig:=s.root.origin.Type().(*types.Signature)
    if len(f.Params)!=sig.Params().Len()||len(f.Results)!=sig.Results().Len()||s.formalIndex>=len(f.Params)||f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail("exact physical root formal and entry roster")}
    for j,id:=range f.Params{
        if id==0||int(id)>=len(p.Symbols){return fail("missing exact physical root formal")}
        row:=p.Symbols[id];formal:=sig.Params().At(j)
        if row.Object!=formal||row.Global||row.External||row.Kind!=IRSymbolVar||!same(row.Type,formal.Type()){return fail("different physical checked root formal object")}
        if j==s.formalIndex{if formal!=s.formal{return fail("different actual mutable formal")};out.MutableFormal=id}
        display,e:=typeName(row.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(row.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,row.Name,display);e!=nil{return fail(e.Error())}
        out.FormalRows=append(out.FormalRows,typedIRArchiveLocalIRFormal{Index:j,Symbol:id,Name:row.Name,Type:display,Span:span})
    }
    if out.MutableFormal==0&&s.readOnlyTuple==nil&&s.readOnlyScalar==nil&&s.readOnlyLexical==nil&&s.readOnlyScalarSwitch==nil{return fail("missing actual mutable formal symbol")}
    if out.MutableFormal!=0&&s.readOnlyTuple!=nil{return fail("read-only tuple unexpectedly has mutable formal authority")}
    if out.MutableFormal!=0&&s.readOnlyScalar!=nil{return fail("read-only scalar unexpectedly has mutable formal authority")}
    if out.MutableFormal!=0&&s.readOnlyLexical!=nil{return fail("read-only lexical unexpectedly has mutable formal authority")}
    if out.MutableFormal!=0&&s.readOnlyScalarSwitch!=nil{return fail("read-only scalar switch unexpectedly has mutable formal authority")}
    for _,g:=range s.globals{
        display,e:=budget.typeText(g.object.Type());if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,g.object.Name(),g.kind,display,g.logical,g.hash);e!=nil{return fail(e.Error())}
        out.Globals=append(out.Globals,typedIRArchiveRootObservationIRGlobal{Name:g.object.Name(),Kind:g.kind,Type:display,GoFile:g.logical,Start:g.span[0],End:g.span[1],SHA256:g.hash})
    }
    sort.Slice(out.Globals,func(i,j int)bool{return out.Globals[i].Name<out.Globals[j].Name})
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,id:=range op.Results{
        if _,exists:=points[id];exists{return fail("duplicate actual root value producer")}
        points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}
    }}}
    var scalarPlaces map[IRPlaceID]bool
    var scalarReads []typedIRRootCutImportedScalarReceipt
    if s.readOnlyScalar!=nil{
        var e error;scalarPlaces,scalarReads,e=typedIRArchiveRootCutScalarReadPhysical(p,f,s.root.owner.Info,s.scalarReads,points,budget)
        if e!=nil{return fail(e.Error())}
    }
    sourceCalls:=map[IRSpan]typedIRArchiveRootObservationCall{}
    for call,row:=range s.calls{sp:=p.SpanNode(call);if sourceCalls[sp].source!=nil{return fail("duplicate actual source call span")};sourceCalls[sp]=row}
    symbols:=map[*types.Func]IRSymbolID{}
    instances:=map[*types.Func]IRInstanceID{}
    for fn:=range s.targets{
        id,ok:=b.Graph.concreteOrigin(fn,nil);if !ok{return fail("missing actual unexpanded instance")}
        symbol,e:=b.FunctionSymbol(id);if e!=nil{return fail(e.Error())}
        if symbol==0||int(symbol)>=len(p.Symbols)||p.Function(symbol)!=nil||p.Symbols[symbol].Object!=fn||
            p.Symbols[symbol].Kind!=IRSymbolFunc||!same(p.Symbols[symbol].Type,fn.Type())||p.Symbols[symbol].External!=(p.packageIDs[fn.Pkg()]==0){return fail("different actual unexpanded callable symbol")}
        symbols[fn]=symbol;instances[fn]=id
    }
    usedCalls:=map[*ast.CallExpr]bool{}
    usedMethods:=map[IRValueID]bool{}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        if op.Op!=IRCall{continue}
        row,ok:=sourceCalls[op.Span]
        if !ok||row.origin==nil||usedCalls[row.source]{return fail("unproved physical root call")}
        fn:=row.origin;ref,ok:=b.Graph.Resolve(f.Instance,row.source.Fun)
        if !ok||ref.Origin!=fn||ref.Instance!=instances[fn]||ref.Signature==nil||ref.DynamicInterface||
            !types.Identical(ref.Signature,fn.Type())||!same(op.Type,ref.Signature)||op.Ellipsis||op.Spread||
            len(op.Places)!=0||len(op.Inputs)!=ref.Signature.Params().Len(){return fail("different actual root call signature")}
        if !typedIRRootObservationResultArity(ref.Signature.Results().Len(),len(op.Results),row.discardedResults){return fail("different actual root call result arity/source role")}
        for j,id:=range op.Inputs{if !types.Identical(value(id),ref.Signature.Params().At(j).Type()){return fail("different actual root call input ABI")}}
        for j,id:=range op.Results{if !types.Identical(value(id),ref.Signature.Results().At(j).Type()){return fail("different actual root call result ABI")}}
        receipt:=typedIRArchiveRootObservationIRCall{Source:row.edge.Site,Instance:ref.Instance,Symbol:symbols[fn],Block:block.ID,Instruction:i,
            Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),DiscardedResults:row.discardedResults}
        if cut:=s.targets[fn];cut!=nil{declaration:=cut.row;receipt.Cut=&declaration}
        if ref.Kind==typedIRDirectFunction{
            if op.Symbol!=symbols[fn]||op.Instance!=ref.Instance||op.Callee!=0||row.selection!=nil{return fail("different exact direct root call")}
        }else if ref.Kind==typedIRBoundMethod{
            if op.Symbol!=0||op.Instance!=0||op.Callee==0||usedMethods[op.Callee]||ref.Selection!=row.selection||ref.Selection==nil||
                !typedIRArchiveClosureSelectionMatches(ref.Selection,row.edge.Site)||len(ref.ReceiverPath)!=0{return fail("different exact bound root call")}
            method,ok:=points[op.Callee]
            if !ok||!typedIRRootObservationProducerDominates(f,method,block.ID,i)||method.op.Op!=IRMethodRef||method.op.Symbol!=symbols[fn]||method.op.Instance!=ref.Instance||
                method.op.Span!=p.SpanNode(row.source.Fun)||len(method.op.FieldPath)!=0||len(method.op.Inputs)!=1||len(method.op.Results)!=1||
                method.op.Results[0]!=op.Callee||!same(method.op.Type,ref.Signature){return fail("different actual sampled bound callable")}
            receiver:=method.op.Inputs[0];sample,ok:=points[receiver]
            actual:=fn.Type().(*types.Signature).Recv()
            if !ok||sample.block!=method.block||sample.index>=method.index||actual==nil||
                !types.Identical(ref.DeclaredReceiver,actual.Type())||!types.Identical(value(receiver),actual.Type())||
                sample.op.Op!=IRLoad||len(sample.op.Places)!=1||sample.op.Places[0]==0||int(sample.op.Places[0])>=len(f.Places){return fail("different actual sampled bound receiver")}
            place:=f.Places[sample.op.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return fail("different actual sampled receiver storage")}
            if s.targets[fn]==nil{
                if ref.ReceiverMode!=typedIRCopyReceiver||method.op.Receiver!=IRReceiverCopy||!s.stockReceivers[p.Symbols[place.Symbol].Object]{return fail("different actual opaque value receiver")}
                astReceiver,ok:=ast.Unparen(ref.ReceiverBase).(*ast.SelectorExpr)
                if !ok||s.root.owner.Info.Uses[astReceiver.Sel]!=p.Symbols[place.Symbol].Object{return fail("different checked SDK receiver source")}
            }else{
                if ref.ReceiverMode!=typedIRPointerReceiver||method.op.Receiver!=IRReceiverPointer||place.Symbol!=out.MutableFormal||
                    p.Symbols[place.Symbol].Object!=s.formal{return fail("different actual sampled pointer formal cut receiver")}
                source,ok:=ast.Unparen(ref.ReceiverBase).(*ast.Ident)
                if !ok||s.root.owner.Info.Uses[source]!=s.formal{return fail("different checked pointer formal receiver source")}
            }
            usedMethods[op.Callee]=true;receipt.MethodValue=op.Callee;receipt.ReceiverValue=receiver;receipt.CrossBlockMethod=method.block!=block.ID
        }else{return fail("unproved actual root callable kind")}
        usedCalls[row.source]=true
        if e:=budget.spendReceipt(len(op.Inputs)+len(op.Results),row.edge.Site.SHA256);e!=nil{return fail(e.Error())}
        out.Calls=append(out.Calls,receipt)
    }}
    for call,row:=range s.calls{if row.origin!=nil&&!usedCalls[call]{return fail("missing actual checked source call")}}
    for _,v:=range f.Values[1:]{
        display,e:=typeName(v.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(v.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,display);e!=nil{return fail(e.Error())}
        out.ValueRows=append(out.ValueRows,typedIRArchiveLocalIRValue{ID:v.ID,Type:display,Span:span})
    }
    for _,pl:=range f.Places[1:]{
        display,e:=typeName(pl.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(pl.Span);if e!=nil{return fail(e.Error())}
        name:=""
        switch pl.Kind{
        case IRPlaceSymbol:
            if pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){return fail("missing actual symbol place")}
            symbol:=p.Symbols[pl.Symbol];name=symbol.Name
            if symbol.Global||symbol.External{
                if !s.stockReceivers[symbol.Object]&&!scalarPlaces[pl.ID]{
                    g:=s.globals[symbol.Object]
                    if g.object==nil||g.kind!="caller_owned_error_source_cut"{return fail("unproved physical nonlocal storage")}
                }
            }else if symbol.Object!=nil&&!s.locals[symbol.Object]{return fail("unproved physical source local slot")}
        case IRPlaceBlank,IRPlaceIndex,IRPlaceField,IRPlaceDeref:
        default:return fail("unproved physical place kind")
        }
        kind:=typedIRArchiveLocalPlaceName(pl.Kind)
        if e=budget.spendReceipt(len(pl.Field),kind,display,name);e!=nil{return fail(e.Error())}
        out.PlaceRows=append(out.PlaceRows,typedIRArchiveLocalIRPlace{ID:pl.ID,Kind:kind,Type:display,Symbol:pl.Symbol,Name:name,Parent:pl.Parent,Base:pl.Base,Index:pl.Index,Field:append([]int(nil),pl.Field...),Span:span})
    }
    for _,block:=range f.Blocks[1:]{
        for i,op:=range block.Instrs{
            switch op.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRCall,IRTuple,IRExtract,IRSliceView,IRLen,IRCap,IRMake,IRBox,IRComposite,IRIsNil:
            case IRMethodRef:
                if len(op.Results)!=1||!usedMethods[op.Results[0]]{return fail("unproved physical bound callable")}
            default:return fail(fmt.Sprintf("unproved root observation operation %d",op.Op))
            }
            if op.Closure!=0||len(op.SelectCases)!=0||op.SelectDefault{return fail("unproved physical callback or selection metadata")}
            if op.Op==IRStore{for _,id:=range op.Places{
                place:=f.Places[id]
                if place.Kind==IRPlaceSymbol&&(p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External){return fail("unproved physical nonlocal scalar write")}
            }}
            out.Instructions++
            kind:=typedIRArchiveLocalOpName(op.Op);switch op.Op{case IRMethodRef:kind="method_ref";case IRComposite:kind="composite";case IRMake:kind="make"}
            out.Operations[kind]++
            display,name:="","";var e error
            if op.Type!=0{display,e=typeName(op.Type);if e!=nil{return fail(e.Error())}}
            if op.Symbol!=0{name=p.Symbols[op.Symbol].Name}
            span,e:=spanRow(op.Span);if e!=nil{return fail(e.Error())}
            tokenText,valueText:="","";constantKind:=0
            if op.Token!=token.ILLEGAL{tokenText=op.Token.String()};if op.Constant!=nil{valueText=op.Constant.ExactString();constantKind=int(op.Constant.Kind())}
            keys:=make([][]int,len(op.CompositeKeys));keyCount:=0
            for j,k:=range op.CompositeKeys{keys[j]=append([]int(nil),k...);keyCount+=len(k)}
            if e=budget.spendReceipt(len(op.Inputs)+len(op.Results)+len(op.Places)+len(op.FieldPath)+keyCount,kind,display,name,tokenText,valueText);e!=nil{return fail(e.Error())}
            out.InstructionRows=append(out.InstructionRows,typedIRArchiveRootObservationIRInstruction{
                typedIRArchiveLocalIRInstruction:typedIRArchiveLocalIRInstruction{Block:block.ID,Index:i,Op:kind,Type:display,Symbol:op.Symbol,Name:name,
                    Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),Places:append([]IRPlaceID{},op.Places...),BoundMask:op.BoundMask,Token:tokenText,
                    ScalarConstant:valueText,Instance:op.Instance,Callee:op.Callee,Spread:op.Spread,FieldPath:append([]int(nil),op.FieldPath...),Span:span},
                Receiver:op.Receiver,DeclaringReceiver:op.DeclaringReceiver,ExtractIndex:op.Index,CompositeKeys:keys,Ellipsis:op.Ellipsis,ConstantKind:constantKind})
        }
        if block.Term.Kind!=IRReturn&&block.Term.Kind!=IRJump&&block.Term.Kind!=IRBranch&&block.Term.Kind!=IRUnreachable{return fail("unproved actual terminator")}
        span,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(len(block.Term.Inputs)+len(block.Term.Targets));e!=nil{return fail(e.Error())}
        out.Terminators=append(out.Terminators,typedIRArchiveRootObservationIRTerm{Block:block.ID,Kind:block.Term.Kind,Inputs:append([]IRValueID{},block.Term.Inputs...),Targets:append([]IRBlockID{},block.Term.Targets...),UseResultSlots:block.Term.UseResultSlots,Span:span})
    }
    if s.readOnlyScalar!=nil{
        scalar,err:=typedIRArchiveVerifiedReadOnlyScalarIR(p,f,s.readOnlyScalar,s.root.owner.Info,points,scalarPlaces,scalarReads);if err!=nil{return fail(err.Error())}
        if err=budget.spendReceipt(len(scalar.LocalSymbols)+len(scalar.GuardBlocks)+len(scalar.ReturnBlocks));err!=nil{return fail(err.Error())}
        out.ReadOnlyScalar=scalar
    }else if s.readOnlyLexical!=nil{
        lexical,err:=typedIRArchiveVerifiedReadOnlyLexicalIR(p,f,s.readOnlyLexical,s.root.owner.Info,points);if err!=nil{return fail(err.Error())}
        if err=budget.spendReceipt(len(lexical.LocalSymbols)+len(lexical.LogicalTemps)+len(lexical.GuardBlocks)+len(lexical.ShortCircuit)+len(lexical.StringIndexes)+len(lexical.StringViews)+len(lexical.ReturnBlocks));err!=nil{return fail(err.Error())}
        out.ReadOnlyLexical=lexical
    }else if s.readOnlyScalarSwitch!=nil{
        sw,err:=typedIRFocusedScalarSwitchPhysical(p,b,f,s.root.owner.Info,s.readOnlyScalarSwitch);if err!=nil{return fail(err.Error())}
        if err=budget.spendReceipt(len(sw.Cases)+len(sw.Cuts)+len(sw.Reads));err!=nil{return fail(err.Error())}
        for _,row:=range sw.Cases{if err=budget.spendReceipt(0,row.Constant);err!=nil{return fail(err.Error())}}
        for _,row:=range sw.Cuts{if err=budget.spendReceipt(len(row.Inputs));err!=nil{return fail(err.Error())}}
        out.ReadOnlyScalarSwitch=sw
    }else if s.readOnlyTuple!=nil{
        tuple,err:=verifiedReadOnlyTupleIR(p,f,s.readOnlyTuple,out);if err!=nil{return fail(err.Error())}
        if err=budget.spendReceipt(len(tuple.InvalidValues)+len(tuple.ReturnedValues)+len(tuple.ResultSlots));err!=nil{return fail(err.Error())}
        out.ReadOnlyTuple=tuple
    }
    return out,nil
}

func typedIRArchiveDiagnosticRootObservationIR(l *typedIRLoader, rows map[string]typedIRSelectedListPackage, entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,root *typedIRArchiveFocusDecl, idx *typedIRArchiveFocusIndex, focus *typedIRArchiveDiagnosticFocusedCalls,
    cutRefs map[string]*typedIRArchiveFocusDecl, budget *typedIRArchiveFocusBudget,fragment bool,profile *typedIRStockProfile,appendProfile string)(out *typedIRArchiveRootObservationIRReport){
    out=&typedIRArchiveRootObservationIRReport{Schema:"go2rust-archive-diagnostic-root-observation/v1",Status:"refused"}
    if root!=nil{out.Root=root.row.ID}
    fail:=func(reason string)*typedIRArchiveRootObservationIRReport{
        return &typedIRArchiveRootObservationIRReport{Schema:out.Schema,Root:out.Root,Declaration:out.Declaration,Status:"refused",Failure:reason}
    }
    defer func(){if recover()!=nil{out=fail("independent root observation typed IR diagnostic interrupted")}}()
    if l==nil||l.c==nil||l.sizes==nil||root==nil||idx==nil||budget==nil||idx.byID[root.row.ID]!=root||idx.byOrigin[root.origin]!=root{return fail("different checked root observation root")}
    decl:=root.row;out.Declaration=&decl
    var plan *typedIRArchiveFocusRootObservationPlan
    var callback *typedIRArchiveFocusRootCallbackPlan
    var broad *typedIRArchiveFocusRootCallbackBroadPlan
    var err error
    if typedIRArchiveRootCallbackBroadRequested(root,focus){
        if fragment&&(appendProfile!=heapMode||profile==nil)||!fragment&&appendProfile!=""{return fail("broader focus requires explicit authenticated heap fragment profile")}
        broad,err=typedIRArchiveRootCallbackBroadSource(l,rows,entries,root,focus,cutRefs,budget)
    }else if typedIRArchiveRootCallbackRequested(focus){
        if fragment&&appendProfile==""{return fail("focused root callback is source-only; no fragment authority")}
        if appendProfile!=""&&(!fragment||appendProfile!=heapMode||profile==nil){return fail("focused root callback requires exact explicit private heap fragment profile")}
        callback,err=typedIRArchiveRootCallbackSource(l,root,focus,cutRefs,budget)
    }else{if appendProfile!=""{return fail("explicit private heap profile requires checked root callback")};plan,err=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget)}
    if err!=nil{return fail(err.Error())}
    width:=l.sizes.Sizeof(types.Typ[types.Int])*8
    if width!=32&&width!=64{return fail("different local checker target width")}
    p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},fileIDs:map[*ast.File]IRFileID{},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    if len(root.owner.Info.InitOrder)>4096{return fail("focused root observation checked initializer metadata exceeds bound")}
    p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,
        InitOrder:append([]*types.Initializer(nil),root.owner.Info.InitOrder...)}
    file,ok:=idx.files[root.file]
    if !ok||root.file==nil||file.raw.logical!=root.raw.logical||file.sha!=root.fileSHA||
        len(file.raw.raw)>8<<20||!bytes.Equal(file.raw.raw,root.raw.raw){return fail("different actual focused root observation checked source file")}
    p.fileIDs[root.file]=1
    p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:file.raw.logical,
        Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(file.raw.raw),AST:root.file})
    p.Packages[1].Files=[]IRFileID{1}
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root,rootObservation:plan,rootCallback:callback,rootCallbackBroad:broad}
    graph,err:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{root.owner},[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
    if err!=nil{return fail("focused root observation checked instance graph: "+err.Error())}
    if (callback==nil&&broad==nil&&!plan.matchesGraph(graph,root))||(callback!=nil&&!callback.matchesGraph(graph,root))||
        (broad!=nil&&!broad.matchesGraph(graph,root)){return fail("different actual root and cut instance graph")}
    bindings,err:=newTypedIRInstanceBindings(p,graph);if err!=nil{return fail(err.Error())}
    if err=bindings.AddConcreteBodies();err!=nil{return fail(err.Error())}
    expectedFrames:=1;if callback!=nil||broad!=nil{expectedFrames=2}
    if len(p.Functions)!=expectedFrames||p.Functions[0].Decl!=root.decl||p.Functions[0].Body!=root.decl.Body||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0{return fail("different actual one-body root observation shell")}
    scratch:=&typedIRBodyDiagnosticScratch{p:p,b:bindings,focusedExtent:scope}
    result,err:=scratch.probe(root.origin)
    if err!=nil{return fail(err.Error())}
    if result.failure!=nil{return fail(result.stage+": "+result.failure.Error())}
    frame:=result.function
    if result.stage!="local_ir_checked"||result.bindings!=bindings||len(result.frames)!=expectedFrames||frame!=p.Functions[0]||
        result.frames[0]!=frame||frame.Decl!=root.decl||frame.Body!=root.decl.Body||frame.Receiver!=0||frame.InitOwner||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0{return fail("different actual locally verified root observation body")}
    if broad!=nil{
        r,e:=broad.verifiedIR(p,bindings,result,budget);if e!=nil{return fail(e.Error())}
        if fragment{r.Fragment=typedIRObserveFocusedBroadCallbackFragment(l,rows,entries,root,focus,cutRefs,p,bindings,result,broad,r,profile,appendProfile,budget)}
        return r
    }
    if callback!=nil{
        r,e:=callback.verifiedIR(p,bindings,result,budget);if e!=nil{return fail(e.Error())}
        if fragment{r.Fragment=typedIRObserveFocusedRootCallbackFragment(l,root,focus,cutRefs,p,bindings,result,callback,r,profile,appendProfile,budget)}
        return r
    }
    r,err:=plan.verifiedIR(p,bindings,frame,budget)
    if err!=nil{return fail(err.Error())}
    if fragment{r.Fragment=typedIRObserveFocusedRootObservationFragment(l,rows,entries,physical,p,bindings,frame,plan,focus,cutRefs,r,profile,budget)}
    return r
}
