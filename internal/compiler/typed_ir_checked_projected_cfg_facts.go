package compiler

// Conditional facts for an actual verified projected CFG, not an
// optimization or authority to omit operations. A caller must separately
// prove the supplied checked input/field facts from its exact source and
// provider contract, and rejoin this receipt before rendering any path.
// Only scalar booleans/integers and nil slice/interface headers are
// tracked. Unknown joins retain both branches; arbitrary calls/effects
// invalidate all projected field facts.
import(
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRCheckedProjectedFactKind uint8
const(
    typedIRProjectedUnknown typedIRCheckedProjectedFactKind=iota
    typedIRProjectedNilSlice
    typedIRProjectedNilInterface
    typedIRProjectedNonNilInterface
    typedIRProjectedInt
    typedIRProjectedBool
)
type typedIRCheckedProjectedFact struct{
    Kind typedIRCheckedProjectedFactKind
    Int int64
    Bool bool
}
type typedIRCheckedProjectedInterfaceFieldInput struct{
    Field *types.Var
    Nil bool
}
type typedIRCheckedProjectedCFGFactsInput struct{
    NilSliceParams []*types.Var
    InterfaceFields []typedIRCheckedProjectedInterfaceFieldInput
    SequentialOwnerLease bool // conditional premise, not a proved resource lease
}
type typedIRCheckedProjectedCFGBranch struct{
    Block IRBlockID
    Condition IRValueID
    True bool
    Target IRBlockID
}
type typedIRCheckedProjectedCFGInstructionFacts struct{
    Block IRBlockID
    Instruction int
    Inputs []typedIRCheckedProjectedFact
}
type typedIRCheckedProjectedCFGFacts struct{
    Status string
    Instance IRInstanceID
    Reachable,Infeasible []IRBlockID
    KnownBranches []typedIRCheckedProjectedCFGBranch
    Instructions []typedIRCheckedProjectedCFGInstructionFacts
    ConditionalOnly bool
    SourceAuthority bool
    source,p *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    input typedIRCheckedProjectedCFGFactsInput
    neutral bool
}

type typedIRCheckedProjectedCFGState struct{
    slots map[IRSymbolID]typedIRCheckedProjectedFact
    values map[IRValueID]typedIRCheckedProjectedFact
    fieldsValid bool
}
func typedIRCheckedProjectedCFGStateNew()typedIRCheckedProjectedCFGState{
    return typedIRCheckedProjectedCFGState{slots:map[IRSymbolID]typedIRCheckedProjectedFact{},values:map[IRValueID]typedIRCheckedProjectedFact{},fieldsValid:true}
}
func(s typedIRCheckedProjectedCFGState)clone()typedIRCheckedProjectedCFGState{
    x:=typedIRCheckedProjectedCFGStateNew()
    x.fieldsValid=s.fieldsValid
    for k,v:=range s.slots{x.slots[k]=v}
    for k,v:=range s.values{x.values[k]=v}
    return x
}
// Must-fact intersection, never union: disagreement or absence loses
// knowledge, including on later-discovered loop/predecessor edges.
func(s *typedIRCheckedProjectedCFGState)merge(in typedIRCheckedProjectedCFGState)bool{
    changed:=false
    if s.fieldsValid&&!in.fieldsValid{s.fieldsValid=false;changed=true}
    for k,v:=range s.slots{if in.slots[k]!=v{delete(s.slots,k);changed=true}}
    for k,v:=range s.values{if in.values[k]!=v{delete(s.values,k);changed=true}}
    return changed
}

type typedIRCheckedProjectedCFGEval struct{
    source,p *IRProgram
    frame *IRFunction
    producers map[IRValueID]IRInstr
    tracked map[IRSymbolID]bool
    fieldPlaces map[IRPlaceID]typedIRCheckedProjectedFact
}
func(c *typedIRCheckedProjectedCFGEval)valueType(id IRValueID)types.Type{
    if id==0||int(id)>=len(c.frame.Values){return nil}
    t:=c.frame.Values[id].Type
    if t==0||int(t)>=len(c.p.Types){return nil}
    return c.p.Types[t].Go
}
func(c *typedIRCheckedProjectedCFGEval)placeType(id IRPlaceID)types.Type{
    if id==0||int(id)>=len(c.frame.Places){return nil}
    t:=c.frame.Places[id].Type
    if t==0||int(t)>=len(c.p.Types){return nil}
    return c.p.Types[t].Go
}
func typedIRCheckedProjectedFactFits(t types.Type,f typedIRCheckedProjectedFact)bool{
    if t==nil{return false}
    switch f.Kind{
    case typedIRProjectedNilSlice:
        _,ok:=t.Underlying().(*types.Slice);return ok
    case typedIRProjectedNilInterface,typedIRProjectedNonNilInterface:
        _,ok:=t.Underlying().(*types.Interface);return ok
    case typedIRProjectedInt:
        b,ok:=types.Unalias(t).(*types.Basic);return ok&&(b.Kind()==types.Int||b.Kind()==types.UntypedInt)
    case typedIRProjectedBool:
        b,ok:=types.Unalias(t).(*types.Basic);return ok&&(b.Kind()==types.Bool||b.Kind()==types.UntypedBool)
    }
    return false
}
func(c *typedIRCheckedProjectedCFGEval)putValue(s *typedIRCheckedProjectedCFGState,id IRValueID,f typedIRCheckedProjectedFact){
    delete(s.values,id)
    if typedIRCheckedProjectedFactFits(c.valueType(id),f){s.values[id]=f}
}
func(c *typedIRCheckedProjectedCFGEval)directSlot(place IRPlaceID)IRSymbolID{
    if place==0||int(place)>=len(c.frame.Places){return 0}
    p:=c.frame.Places[place]
    if p.Kind!=IRPlaceSymbol||p.Symbol==0||int(p.Symbol)>=len(c.p.Symbols)||p.Parent!=0||p.Base!=0||p.Index!=0||len(p.Field)!=0{return 0}
    row:=c.p.Symbols[p.Symbol]
    if row.Global||row.External||row.Object==nil||!types.Identical(row.Object.Type(),c.placeType(place)){return 0}
    return p.Symbol
}

// An input field fact is conditional on the exact provider contract. It
// may be sampled only through the actual checked direct receiver field
// selection and native IR symbol-load/deref/field-place chain.
func(c *typedIRCheckedProjectedCFGEval)fieldPlace(info *types.Info,receiver *types.Var,owner *types.Named,
    seed map[*types.Var]typedIRCheckedProjectedFact,id IRPlaceID)typedIRCheckedProjectedFact{
    none:=typedIRCheckedProjectedFact{}
    if id==0||int(id)>=len(c.frame.Places){return none}
    field:=c.frame.Places[id]
    st,ok:=owner.Underlying().(*types.Struct)
    if !ok||field.Kind!=IRPlaceField||field.Parent==0||int(field.Parent)>=len(c.frame.Places)||field.Base!=0||field.Index!=0||field.Symbol!=0||
        len(field.Field)!=1||field.Field[0]<0||field.Field[0]>=st.NumFields(){return none}
    obj:=st.Field(field.Field[0])
    fact:=seed[obj]
    if fact.Kind==typedIRProjectedUnknown||!types.Identical(c.placeType(id),obj.Type()){return none}
    deref:=c.frame.Places[field.Parent]
    if deref.Kind!=IRPlaceDeref||deref.Base==0||deref.Parent!=0||deref.Index!=0||deref.Symbol!=0||len(deref.Field)!=0||
        deref.Span!=field.Span||!types.Identical(c.placeType(field.Parent),owner){return none}
    load,ok:=c.producers[deref.Base]
    if !ok||load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=deref.Base||len(load.Places)!=1||
        c.directSlot(load.Places[0])!=c.frame.Receiver||c.frame.Places[load.Places[0]].Span!=load.Span||!types.Identical(c.valueType(deref.Base),receiver.Type()){return none}
    matched:=0
    ast.Inspect(c.frame.Decl.Body,func(n ast.Node)bool{
        sel,ok:=n.(*ast.SelectorExpr)
        if !ok||c.source.SpanNode(sel)!=field.Span{return true}
        id,ok:=ast.Unparen(sel.X).(*ast.Ident)
        selection:=info.Selections[sel]
        if !ok||info.Uses[id]!=receiver||selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=obj||
            len(selection.Index())!=1||selection.Index()[0]!=field.Field[0]||load.Span!=c.source.SpanNode(sel.X){return true}
        matched++
        return true
    })
    if matched!=1{return none}
    return fact
}

func(c *typedIRCheckedProjectedCFGEval)transfer(s *typedIRCheckedProjectedCFGState,i IRInstr){
    in:=func(n int)typedIRCheckedProjectedFact{if n<0||n>=len(i.Inputs){return typedIRCheckedProjectedFact{}};return s.values[i.Inputs[n]]}
    out:=typedIRCheckedProjectedFact{}
    switch i.Op{
    case IRDeclare:
        delete(s.slots,i.Symbol)
    case IRConst:
        if i.Constant!=nil{
            switch i.Constant.Kind(){
            case constant.Int:if v,ok:=constant.Int64Val(i.Constant);ok{out=typedIRCheckedProjectedFact{Kind:typedIRProjectedInt,Int:v}}
            case constant.Bool:out=typedIRCheckedProjectedFact{Kind:typedIRProjectedBool,Bool:constant.BoolVal(i.Constant)}
            }
        }
    case IRZero:
        if len(i.Results)==1{
            t:=c.valueType(i.Results[0])
            if t!=nil{
                switch v:=t.Underlying().(type){
                case *types.Slice:out.Kind=typedIRProjectedNilSlice
                case *types.Interface:out.Kind=typedIRProjectedNilInterface
                case *types.Basic:
                    if v.Kind()==types.Int||v.Kind()==types.UntypedInt{out.Kind=typedIRProjectedInt}
                    if v.Kind()==types.Bool||v.Kind()==types.UntypedBool{out.Kind=typedIRProjectedBool}
                }
            }
        }
    case IRLoad:
        if len(i.Places)==1{
            slot:=c.directSlot(i.Places[0])
            if c.tracked[slot]{out=s.slots[slot]}else if s.fieldsValid{out=c.fieldPlaces[i.Places[0]]}
        }
    case IRStore:
        if len(i.Places)==1&&len(i.Inputs)==1{
            slot:=c.directSlot(i.Places[0])
            if c.tracked[slot]{
                delete(s.slots,slot)
                if typedIRCheckedProjectedFactFits(c.placeType(i.Places[0]),in(0)){s.slots[slot]=in(0)}
                break
            }
        }
        // Any untracked/aliased or projected write can change owner state.
        s.fieldsValid=false
    case IRIsNil:
        fact:=in(0)
        if len(i.Inputs)==1&&(i.Token==token.EQL||i.Token==token.NEQ){
            if fact.Kind==typedIRProjectedNilInterface||fact.Kind==typedIRProjectedNilSlice||fact.Kind==typedIRProjectedNonNilInterface{
                equal:=fact.Kind!=typedIRProjectedNonNilInterface
                if i.Token==token.NEQ{equal=!equal}
                out=typedIRCheckedProjectedFact{Kind:typedIRProjectedBool,Bool:equal}
            }
        }
    case IRLen,IRCap:
        if len(i.Inputs)==1&&in(0).Kind==typedIRProjectedNilSlice{out.Kind=typedIRProjectedInt}
    case IRUnary:
        if len(i.Inputs)==1&&i.Token==token.NOT&&in(0).Kind==typedIRProjectedBool{out=typedIRCheckedProjectedFact{Kind:typedIRProjectedBool,Bool:!in(0).Bool}}
    case IRBinary:
        if len(i.Inputs)==2{
            a,b:=in(0),in(1)
            known,truth:=false,false
            if a.Kind==typedIRProjectedInt&&b.Kind==typedIRProjectedInt{
                known=true
                switch i.Token{
                case token.EQL:truth=a.Int==b.Int
                case token.NEQ:truth=a.Int!=b.Int
                case token.LSS:truth=a.Int<b.Int
                case token.LEQ:truth=a.Int<=b.Int
                case token.GTR:truth=a.Int>b.Int
                case token.GEQ:truth=a.Int>=b.Int
                default:known=false
                }
            }else if a.Kind==typedIRProjectedBool&&b.Kind==typedIRProjectedBool&&(i.Token==token.EQL||i.Token==token.NEQ){
                known=true;truth=a.Bool==b.Bool;if i.Token==token.NEQ{truth=!truth}
            }
            if known{out=typedIRCheckedProjectedFact{Kind:typedIRProjectedBool,Bool:truth}}
        }
    case IRConvert:
        // No narrowing, dynamic boxing or reference conversion facts.
        // Only the checked untyped/typed int or bool comparison operands.
        if len(i.Inputs)==1&&len(i.Results)==1{
            a:=in(0);from,to:=c.valueType(i.Inputs[0]),c.valueType(i.Results[0])
            if (a.Kind==typedIRProjectedBool||a.Kind==typedIRProjectedInt&&c.p.IntBits==64)&&
                typedIRCheckedProjectedFactFits(from,a)&&typedIRCheckedProjectedFactFits(to,a){out=a}
        }
    case IRSliceView:
        // Slicing a nil slice at zero (or omitted) bounds retains its
        // nil header. No result fact is inferred from other bounds.
        if len(i.Inputs)>=1&&len(i.Places)==0&&i.BoundMask&^uint8(7)==0&&in(0).Kind==typedIRProjectedNilSlice{
            count:=1
            for bit:=uint8(1);bit<=4;bit<<=1{if i.BoundMask&bit!=0{count++}}
            valid:=count==len(i.Inputs)
            for n:=1;n<len(i.Inputs);n++{v:=in(n);valid=valid&&v.Kind==typedIRProjectedInt&&v.Int==0}
            if valid{out.Kind=typedIRProjectedNilSlice}
        }
    default:
        // Unknown effects include direct/interface calls, addresses,
        // manual operations, append, closures and concurrency.
        s.fieldsValid=false
    }
    // Each actual produced value is replaced, not inherited through a
    // loop merely because the previous transfer happened to know it.
    for _,id:=range i.Results{delete(s.values,id)}
    if len(i.Results)==1{c.putValue(s,i.Results[0],out)}
}

func typedIRCheckedProjectedCFGFactsFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    input typedIRCheckedProjectedCFGFactsInput,neutral bool)(*typedIRCheckedProjectedCFGFacts,error){
    fail:=func(detail string)(*typedIRCheckedProjectedCFGFacts,error){return nil,fmt.Errorf("unproved conditional checked projected CFG facts: %s",detail)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||f.Decl==nil||f.Body!=f.Decl.Body||
        f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Receiver==0||
        len(f.Blocks)<2||len(f.Blocks)>2048||len(f.Values)>32768||len(input.NilSliceParams)+len(input.InterfaceFields)==0||len(input.InterfaceFields)!=0&&!input.SequentialOwnerLease{return fail("actual bounded generated method frame")}
    q:=b.Graph
    x:=q.Instance(f.Instance)
    if q.expanded!=len(q.instances)||x==nil||x.Decl!=f.Decl||x.External||x.Signature==nil||x.Signature.Recv()==nil||
        x.Package==nil||x.Package.Info==nil||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return fail("same actual checked graph/frame")}
    if neutral{
        if source!=p||q.archiveCutObservation!=nil||q.manualPlan!=nil||(q.selectedSourceProgram!=nil&&q.selectedSourceProgram!=source)||
            p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil{return fail("distinct ordinary neutral source/IR")}
        if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    }else if q.selectedSourceProgram!=source||q.archiveCutObservation==nil||q.archiveCutObservation.seen[f.Instance]!=""||
        !typedIROwnedArchivedCombinedIRScope(p,b,source){return fail("exact actual archived generated graph/frame")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    info:=x.Package.Info
    receiver:=x.Signature.Recv()
    if int(f.Receiver)>=len(p.Symbols)||p.Symbols[f.Receiver].Object!=receiver{return fail("actual original receiver symbol")}
    ptr,ok:=types.Unalias(receiver.Type()).(*types.Pointer)
    if !ok{return fail("actual direct pointer receiver")}
    owner,ok:=types.Unalias(ptr.Elem()).(*types.Named)
    if !ok{return fail("actual direct named receiver record")}
    st,ok:=owner.Underlying().(*types.Struct)
    if !ok{return fail("actual checked receiver record")}
    c:=&typedIRCheckedProjectedCFGEval{source:source,p:p,frame:f,producers:map[IRValueID]IRInstr{},
        tracked:map[IRSymbolID]bool{},fieldPlaces:map[IRPlaceID]typedIRCheckedProjectedFact{}}
    // Only exact local/formal symbols with all places consumed directly by
    // load/store may carry mutable slot facts. No address/derived place,
    // capture, global or returned alias is treated as a local header.
    possible:=map[IRSymbolID]bool{f.Receiver:true}
    for _,id:=range append(append([]IRSymbolID(nil),f.Params...),f.Locals...){
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Global||p.Symbols[id].External||p.Symbols[id].Object==nil{return fail("actual local symbol roster")}
        possible[id]=true
    }
    placeUse:=map[IRPlaceID]int{}
    for _,place:=range f.Places[1:]{
        if place.Parent!=0{
            if slot:=c.directSlot(place.Parent);slot!=0{delete(possible,slot)}
        }
    }
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        for _,v:=range i.Results{
            if v==0||int(v)>=len(f.Values){return fail("actual SSA result identity")}
            if _,exists:=c.producers[v];exists{return fail("actual unique SSA producer")}
            c.producers[v]=i
        }
        for _,place:=range i.Places{
            if place==0||int(place)>=len(f.Places){return fail("actual place identity")}
            slot:=c.directSlot(place)
            if slot==0{continue}
            placeUse[place]++
            if (i.Op!=IRLoad&&i.Op!=IRStore)||len(i.Places)!=1||slot==f.Receiver&&i.Op==IRStore{delete(possible,slot)}
        }
    }}
    if len(c.producers)!=len(f.Values)-1{return fail("actual complete SSA producer census")}
    for _,place:=range f.Places[1:]{if slot:=c.directSlot(place.ID);slot!=0&&placeUse[place.ID]!=1{delete(possible,slot)}}
    if !possible[f.Receiver]{return fail("unproved actual receiver pointer reassignment/address/alias")}
    c.tracked=possible
    entry:=typedIRCheckedProjectedCFGStateNew()
    for _,param:=range input.NilSliceParams{
        id:=typedIRCheckedTupleSymbolFor(p,f,param,f.Params)
        fact:=typedIRCheckedProjectedFact{Kind:typedIRProjectedNilSlice}
        if id==0||!c.tracked[id]||entry.slots[id].Kind!=typedIRProjectedUnknown||!typedIRCheckedProjectedFactFits(param.Type(),fact){return fail("exact unaliased checked nil slice input slot")}
        entry.slots[id]=fact
    }
    fields:=map[*types.Var]typedIRCheckedProjectedFact{}
    for _,seed:=range input.InterfaceFields{
        direct:=false
        for i:=0;i<st.NumFields();i++{if st.Field(i)==seed.Field{direct=true}}
        if !direct||fields[seed.Field].Kind!=typedIRProjectedUnknown{return fail("distinct actual direct interface field role")}
        fact:=typedIRCheckedProjectedFact{Kind:typedIRProjectedNonNilInterface}
        if seed.Nil{fact.Kind=typedIRProjectedNilInterface}
        if !typedIRCheckedProjectedFactFits(seed.Field.Type(),fact){return fail("actual checked interface header role")}
        fields[seed.Field]=fact
    }
    for _,place:=range f.Places[1:]{
        if fact:=c.fieldPlace(info,receiver,owner,fields,place.ID);fact.Kind!=typedIRProjectedUnknown{c.fieldPlaces[place.ID]=fact}
    }
    incoming:=map[IRBlockID]typedIRCheckedProjectedCFGState{f.Entry:entry}
    pending:=[]IRBlockID{f.Entry}
    queued:=map[IRBlockID]bool{f.Entry:true}
    steps:=0
    for len(pending)>0{
        steps++;if steps>100000{return fail("bounded conditional path fixed point")}
        id:=pending[0];pending=pending[1:];delete(queued,id)
        if id==0||int(id)>=len(f.Blocks){return fail("actual block identity")}
        s:=incoming[id].clone()
        block:=f.Blocks[id]
        for _,i:=range block.Instrs{c.transfer(&s,i)}
        targets:=block.Term.Targets
        if block.Term.Kind==IRBranch{
            if len(block.Term.Inputs)!=1||len(targets)!=2{return fail("actual checked branch arity")}
            fact:=s.values[block.Term.Inputs[0]]
            if fact.Kind==typedIRProjectedBool{
                if fact.Bool{targets=targets[:1]}else{targets=targets[1:]}
            }
        }
        for _,target:=range targets{
            if target==0||int(target)>=len(f.Blocks){return fail("actual checked successor")}
            prior,seen:=incoming[target]
            changed:=false
            if !seen{incoming[target]=s.clone();changed=true}else if prior.merge(s){incoming[target]=prior;changed=true}
            if changed&&!queued[target]{pending=append(pending,target);queued[target]=true}
        }
    }
    out:=&typedIRCheckedProjectedCFGFacts{Status:"checked_actual_projected_cfg_conditional_facts_no_provider_authority",Instance:f.Instance,
        ConditionalOnly:true,source:source,p:p,bindings:b,frame:f,input:typedIRCheckedProjectedCFGFactsInput{
            NilSliceParams:append([]*types.Var(nil),input.NilSliceParams...),InterfaceFields:append([]typedIRCheckedProjectedInterfaceFieldInput(nil),input.InterfaceFields...),SequentialOwnerLease:input.SequentialOwnerLease},neutral:neutral}
    // Derive final point receipts after the fixed point, never from a
    // transient stronger fact before other predecessors have arrived.
    for _,block:=range f.Blocks[1:]{
        s,seen:=incoming[block.ID]
        if !seen{out.Infeasible=append(out.Infeasible,block.ID);continue}
        out.Reachable=append(out.Reachable,block.ID)
        s=s.clone()
        for j,i:=range block.Instrs{
            row:=typedIRCheckedProjectedCFGInstructionFacts{Block:block.ID,Instruction:j}
            known:=false
            for _,v:=range i.Inputs{fact:=s.values[v];row.Inputs=append(row.Inputs,fact);known=known||fact.Kind!=typedIRProjectedUnknown}
            if known{out.Instructions=append(out.Instructions,row)}
            c.transfer(&s,i)
        }
        if block.Term.Kind==IRBranch{
            v:=block.Term.Inputs[0]
            if fact:=s.values[v];fact.Kind==typedIRProjectedBool{
                target:=block.Term.Targets[1];if fact.Bool{target=block.Term.Targets[0]}
                out.KnownBranches=append(out.KnownBranches,typedIRCheckedProjectedCFGBranch{Block:block.ID,Condition:v,True:fact.Bool,Target:target})
            }
        }
    }
    return out,nil
}
