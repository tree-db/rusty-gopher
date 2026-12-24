package compiler

import (
    "fmt"
    "go/types"
)

// This is a source/IR custody receipt for one actual original named
// interface result, not a general escape-analysis exemption. The
// dynamic-family solver may join the actual callback write RHS values,
// but must not infer a definite invocation, write, or concrete result.
type typedIRRangeResultStore struct {
    Function *IRFunction
    Block IRBlockID
    InstructionIndex int
    InputOrdinal int
    Place IRPlaceID
    Value IRValueID
}
type typedIRRangeResultCall struct {
    Parent,Body *IRFunction
    Block IRBlockID
    ConstructorIndex,InstructionIndex int
    Value IRValueID
}
type typedIRRangeResultWrites struct {
    Owner *IRFunction
    Slot IRSymbolID
    ResultOrdinal int
    Frames []*IRFunction // actual synthetic callbacks, in graph order
    Writes []typedIRRangeResultStore
    Calls []typedIRRangeResultCall
}

func typedIRRangeResultCount(ids []IRSymbolID,want IRSymbolID) int {
    n:=0
    for _,id:=range ids{if id==want{n++}}
    return n
}
func typedIRRangeResultLowered(p *IRProgram,f *IRFunction) bool {
    if p==nil||f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||
        f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Values)==0||len(f.Places)==0{return false}
    for j,block:=range f.Blocks[1:]{
        if block.ID!=IRBlockID(j+1)||block.Term.Kind==IRTermInvalid{return false}
    }
    return true
}
// Keep all physical instructions in the escape census, but transfer
// only actual CFG-reachable stores to the same solver's may-family.
func typedIRRangeResultReachable(f *IRFunction) (map[IRBlockID]bool,error) {
    seen:=map[IRBlockID]bool{}
    todo:=[]IRBlockID{f.Entry}
    for len(todo)!=0{
        id:=todo[0];todo=todo[1:]
        if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil,fmt.Errorf("invalid actual range write flow")}
        if seen[id]{continue}
        seen[id]=true
        term:=f.Blocks[id].Term
        switch term.Kind{
        case IRJump:if len(term.Targets)!=1{return nil,fmt.Errorf("invalid range write branch")}
        case IRBranch:if len(term.Targets)!=2{return nil,fmt.Errorf("invalid range write branch")}
        case IRReturn,IRUnreachable:if len(term.Targets)!=0{return nil,fmt.Errorf("invalid range write terminator")}
        default:return nil,fmt.Errorf("missing actual range write terminator")
        }
        todo=append(todo,term.Targets...)
    }
    return seen,nil
}
func typedIRRangeResultValueType(p *IRProgram,f *IRFunction,id IRValueID) types.Type {
    if f==nil||id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
    return typedIRMethodSiteType(p,f.Values[id].Type)
}
func typedIRRangeResultSame(a,b types.Type) bool {return a!=nil&&b!=nil&&types.Identical(a,b)}

// Recheck the exact original source capture prefix and previously
// prepared hidden range-return result/flag suffix without allocating
// a symbol, changing a type or changing the original capture plan.
func typedIRRangeResultCaptures(b *typedIRInstanceBindings,c *typedIRClosure,plan *typedIRRangeReturnPlan,f *IRFunction) bool {
    if c==nil||plan==nil||f==nil||b.actualRangeReturnShell(c)!=f{return false}
    frame:=b.rangeReturnFrames[c.ID]
    if frame==nil||frame.plan!=plan||frame.closure!=c||frame.function!=f{return false}
    p:=b.Program
    var original []IRSymbolID
    seen:=map[IRSymbolID]bool{}
    for _,capture:=range c.Captures{
        if capture.Var==nil||!capture.SharedCell{return false}
        id:=b.locals[c.Instance][capture.Var]
        if id==0||int(id)>=len(p.Symbols)||seen[id]{return false}
        row:=p.Symbols[id]
        if row.ID!=id||row.Object!=capture.Var||row.Kind!=IRSymbolVar||row.Global||
            !typedIRRangeResultSame(typedIRMethodSiteType(p,row.Type),capture.Type){return false}
        seen[id]=true
        original=append(original,id)
    }
    var hidden []IRSymbolID
    for _,id:=range append([]IRSymbolID{plan.Flag},plan.Results...){
        if !seen[id]{seen[id]=true;hidden=append(hidden,id)}
    }
    expected:=append(append([]IRSymbolID(nil),original...),hidden...)
    return typedIRRangeReturnIDsSame(hidden,frame.hidden)&&typedIRRangeReturnIDsSame(expected,f.Captures)
}

// Authenticate the only construction and use of this actual synthetic
// closure, not merely an arbitrary callback with a similar type. C
// stages the iterator, constructs the exact range body, and immediately
// emits its IRRangeFuncCall in the same block. The shared range runtime
// owns its synchronous continuation and returned-state guard.
func typedIRRangeResultCallSite(b *typedIRInstanceBindings,parent,body *IRFunction,c *typedIRClosure) (typedIRRangeResultCall,error) {
    var out typedIRRangeResultCall
    fail:=func()(typedIRRangeResultCall,error){return out,fmt.Errorf("unproved synchronous synthetic range callback construction/use")}
    p:=b.Program
    if p.Compiler==nil||p.Compiler.fs==nil||c==nil||c.Range==nil||c.Signature==nil||
        !typedIRRangeResultLowered(p,parent)||!typedIRRangeResultLowered(p,body)||
        parent==body||body.Closure!=c.ID||parent.Instance!=c.Instance||body.Instance!=c.Instance||
        parent.Package!=body.Package||b.actualRangeReturnShell(c)!=body{return fail()}
    span:=p.SpanNode(c.Range)
    if span.File==0{return fail()}
    count:=0
    // No direct call, alternate FuncRef or other symbolic use of an
    // actual synthetic callback function is permitted.
    for _,f:=range p.Functions{
        if !typedIRRangeResultLowered(p,f){return fail()}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Symbol!=body.Symbol{continue}
        count++
        if count!=1||f!=parent||i.Op!=IRMakeClosure||i.Closure!=c.ID||i.Instance!=c.Instance||
            i.Span!=span||i.Callee!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
            len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=len(body.Captures)||
            i.Spread||i.Ellipsis||j+1>=len(block.Instrs){return fail()}
        value:=i.Results[0]
        if !typedIRRangeResultSame(typedIRRangeResultValueType(p,parent,value),c.Signature)||
            !typedIRRangeResultSame(typedIRMethodSiteType(p,body.Signature),c.Signature){return fail()}
        for k,id:=range i.Places{
            if id==0||int(id)>=len(parent.Places){return fail()}
            place:=parent.Places[id]
            symbol:=body.Captures[k]
            if symbol==0||int(symbol)>=len(p.Symbols)||place.ID!=id||place.Kind!=IRPlaceSymbol||
                place.Symbol!=symbol||place.Base!=0||place.Parent!=0||place.Index!=0||len(place.Field)!=0||
                !typedIRRangeResultSame(typedIRMethodSiteType(p,place.Type),typedIRMethodSiteType(p,p.Symbols[symbol].Type)){
                return fail()
            }
        }
        call:=block.Instrs[j+1]
        if call.Op!=IRRangeFuncCall||call.Span!=span||call.Closure!=c.ID||call.Instance!=c.Instance||
            call.Symbol!=0||call.Callee!=0||call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||
            len(call.Inputs)!=2||call.Inputs[1]!=value||len(call.Results)!=0||len(call.Places)!=0||
            call.Spread||call.Ellipsis{return fail()}
        iterator:=typedIRRangeResultValueType(p,parent,call.Inputs[0])
        if iterator==nil{return fail()}
        sig,_:=iterator.Underlying().(*types.Signature)
        if sig==nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0{return fail()}
        yield,_:=sig.Params().At(0).Type().Underlying().(*types.Signature)
        if yield==nil||!types.Identical(yield,c.Signature){return fail()}
        out=typedIRRangeResultCall{Parent:parent,Body:body,Block:block.ID,ConstructorIndex:j,InstructionIndex:j+1,Value:value}
    }}}
    if count!=1||out.Value==0{return fail()}
    // Exhaust the actual SSA use channels, including all Place operands,
    // not merely IRCall instructions. Even a second reader of this Func
    // value would defeat the synchronous callback-only proof.
    for _,place:=range parent.Places[1:]{
        if place.Base==out.Value||place.Index==out.Value{return fail()}
    }
    defs,uses:=0,0
    for _,block:=range parent.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Callee==out.Value{return fail()}
            for _,v:=range i.Results{
                if v==out.Value{
                    if block.ID!=out.Block||j!=out.ConstructorIndex{return fail()}
                    defs++
                }
            }
            for k,v:=range i.Inputs{
                if v==out.Value{
                    if block.ID!=out.Block||j!=out.InstructionIndex||k!=1{return fail()}
                    uses++
                }
            }
        }
        for _,v:=range block.Term.Inputs{if v==out.Value{return fail()}}
    }
    if defs!=1||uses!=1{return fail()}
    return out,nil
}

type typedIRRangeResultSiteKey struct {
    function *IRFunction
    block IRBlockID
    index int
}

// First bounded scope: a real original ordinary direct function with
// a named interface result in its checked nonlocal range-return plan.
// Everything that can address/capture/rebind the original storage is
// accounted for. No source store is inferred from a source spelling.
func typedIRCheckedRangeResultWrites(b *typedIRInstanceBindings,owner *IRFunction,slot IRSymbolID) (*typedIRRangeResultWrites,error) {
    fail:=func()(*typedIRRangeResultWrites,error){return nil,fmt.Errorf("unproved synchronous range write to actual named result")}
    if b==nil||b.Program==nil||b.Graph==nil||owner==nil||owner.Closure!=0||owner.Receiver!=0||
        owner.InitOwner||owner.RangeDeferOwner!=0||slot==0||!typedIRRangeResultLowered(b.Program,owner){return fail()}
    p:=b.Program
    plan:=b.RangeReturnOwner(owner)
    if plan==nil||plan.Owner!=owner||plan.Signature==nil||plan.instance==nil||
        !b.rangeReturnPlanFlagValid(plan)||!typedIRRangeReturnIDsSame(plan.Results,owner.Results)||
        typedIRRangeResultCount(owner.Results,slot)!=1||typedIRRangeResultCount(owner.CapturedCells,slot)!=1||
        int(slot)>=len(p.Symbols){return fail()}
    signature,err:=b.rangeReturnSignature(owner,plan.instance,plan.lexical)
    if err!=nil||signature!=plan.Signature{return fail()}
    ordinal:=-1
    for j,id:=range plan.Results{if id==slot{ordinal=j;break}}
    row:=p.Symbols[slot]
    if ordinal<0||ordinal>=signature.Results().Len()||row.ID!=slot||row.Kind!=IRSymbolVar||
        row.Object==nil||row.Name==""||row.Name=="_"||row.Global||row.External{return fail()}
    resultType:=signature.Results().At(ordinal).Type()
    if _,ok:=typedIRRuntimeInterface(resultType);!ok||
        !typedIRRangeResultSame(typedIRMethodSiteType(p,row.Type),resultType)||
        signature.Results().At(ordinal).Name()!=row.Name{return fail()}
    for _,id:=range owner.Results{if p.Symbols[id].Name==""{return fail()}} // actual named-slot return ABI

    result:=&typedIRRangeResultWrites{Owner:owner,Slot:slot,ResultOrdinal:ordinal}
    marked:=map[*IRFunction]*typedIRClosure{}
    for _,c:=range b.Graph.Closures(){
        if b.RangeReturnClosure(c.ID)!=plan{continue}
        lexical,inst,chain,err:=b.rangeReturnChain(c)
        if err!=nil||lexical!=owner||inst!=plan.instance||c.Range==nil||len(chain)==0{return fail()}
        for _,ancestor:=range chain{if b.RangeReturnClosure(ancestor.ID)!=plan{return fail()}}
        f:=b.actualRangeReturnShell(c)
        if f==nil||marked[f]!=nil||f.RangeDeferOwner!=0||!typedIRRangeResultLowered(p,f)||
            typedIRRangeResultCount(f.Captures,slot)!=1||!typedIRRangeResultCaptures(b,c,plan,f){return fail()}
        marked[f]=c
        result.Frames=append(result.Frames,f)
    }
    if len(result.Frames)==0{return fail()}
    constructors:=map[typedIRRangeResultSiteKey]typedIRRangeResultCall{}
    for _,body:=range result.Frames{
        c:=marked[body]
        parent:=owner
        if c.Parent!=0{
            parent=b.actualRangeReturnShell(b.Graph.Closure(c.Parent))
            if parent==nil||marked[parent]==nil{return fail()}
        }
        call,err:=typedIRRangeResultCallSite(b,parent,body,c)
        if err!=nil{return fail()}
        key:=typedIRRangeResultSiteKey{parent,call.Block,call.ConstructorIndex}
        if _,duplicate:=constructors[key];duplicate{return fail()}
        constructors[key]=call
        result.Calls=append(result.Calls,call)
    }

    // Census the complete current concrete program for this actual
    // storage identity. Interface values loaded from the slot are
    // copied headers; the slot itself may not be addressed or captured
    // by any other closure or placed inside an unknown projection.
    declares:=0
    for _,f:=range p.Functions{
        if !typedIRRangeResultLowered(p,f){return fail()}
        permitted:=f==owner||marked[f]!=nil
        reachable,err:=typedIRRangeResultReachable(f)
        if err!=nil{return fail()}
        if f==owner{
            if typedIRRangeResultCount(f.Params,slot)!=0||typedIRRangeResultCount(f.Captures,slot)!=0||
                typedIRRangeResultCount(f.Locals,slot)>1||f.Receiver==slot{return fail()}
        }else{
            count:=typedIRRangeResultCount(f.Captures,slot)
            want:=0
            if permitted{want=1}
            if count!=want||typedIRRangeResultCount(f.Params,slot)!=0||
                typedIRRangeResultCount(f.Results,slot)!=0||typedIRRangeResultCount(f.Locals,slot)!=0||
                typedIRRangeResultCount(f.CapturedCells,slot)!=0||f.Receiver==slot{return fail()}
        }
        places:=map[IRPlaceID]bool{}
        for j,place:=range f.Places[1:]{
            if place.Symbol!=slot{continue}
            if !permitted||place.ID!=IRPlaceID(j+1)||place.Kind!=IRPlaceSymbol||
                place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
                !typedIRRangeResultSame(typedIRMethodSiteType(p,place.Type),resultType){return fail()}
            places[place.ID]=true
        }
        for _,place:=range f.Places[1:]{if places[place.Parent]{return fail()}}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if permitted&&i.Op==IRDefer{return fail()}
            if i.Symbol==slot{
                if f!=owner||block.ID!=owner.Entry||i.Op!=IRDeclare||
                    len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||
                    !typedIRRangeResultSame(typedIRMethodSiteType(p,i.Type),resultType){return fail()}
                declares++
            }
            for k,id:=range i.Places{
                if !places[id]{continue}
                switch i.Op{
                case IRLoad:
                    if len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||
                        !typedIRRangeResultSame(typedIRRangeResultValueType(p,f,i.Results[0]),resultType){return fail()}
                case IRStore:
                    if len(i.Places)!=len(i.Inputs)||len(i.Results)!=0||
                        !typedIRRangeResultSame(typedIRRangeResultValueType(p,f,i.Inputs[k]),resultType){return fail()}
                    if reachable[block.ID]{
                        result.Writes=append(result.Writes,typedIRRangeResultStore{
                            Function:f,Block:block.ID,InstructionIndex:j,InputOrdinal:k,Place:id,Value:i.Inputs[k]})
                    }
                case IRMakeClosure:
                    call,ok:=constructors[typedIRRangeResultSiteKey{f,block.ID,j}]
                    if !ok||call.Body.Symbol!=i.Symbol||k>=len(call.Body.Captures)||
                        call.Body.Captures[k]!=slot{return fail()}
                default:
                    return fail()
                }
            }
        }}
    }
    if declares!=1{return fail()}
    return result,nil
}
