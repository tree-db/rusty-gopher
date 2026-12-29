package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// A known static callable result edge does not recover a callee from
// the signature of an arbitrary function value. It certifies this
// actual sampled callable constructor and its one ordinary invocation
// in the same checked source frame. The family solver receives only
// that body and the ordinary argument tuple. Receiver and capture
// payloads are deliberately not proved by this receipt.
type typedIRStaticCallableEdge struct {
    bindings *typedIRInstanceBindings
    caller, target *IRFunction
    sourceCall *ast.CallExpr
    discardedResults bool
    ref typedIRCallableRef
    constructorBlock, callBlock IRBlockID
    constructorIndex, callIndex int
}

// Establish actual translated source-body ownership for a statically
// selected method or an original function literal. Synthetic range
// callbacks use their separate synchronous write/continuation proof.
func typedIRStaticCallableFamilyBody(b *typedIRInstanceBindings,f *IRFunction) bool {
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.Symbol==0||
        int(f.Symbol)>=len(b.Program.Symbols)||f.Instance==0||f.InitOwner||f.Body==nil||f.RangeDeferOwner!=0||
        f.Entry==0||int(f.Entry)>=len(f.Blocks)||b.Program.Function(f.Symbol)!=f {
        return false
    }
    p:=b.Program
    row:=p.Symbols[f.Symbol]
    if row.ID!=f.Symbol||row.Kind!=IRSymbolFunc||row.External||row.Package!=f.Package||
        row.Type!=f.Signature{return false}
    inst:=b.Graph.Instance(f.Instance)
    source:=p.SourcePackage(f.Package)
    if inst==nil||inst.External||inst.Package==nil||source!=inst.Package||
        source.Type==nil||p.packageIDs[source.Type]!=f.Package||
        f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Package!=f.Package||
        b.sourceFile(source,f.Body)!=f.File{return false}
    sig:=directFamilySignature(p,f.Signature)
    if sig==nil||sig.Params().Len()!=len(f.Params)||sig.Results().Len()!=len(f.Results){
        return false
    }
    // All ordinary formals/results retain actual concrete Go identity.
    for j,id:=range f.Params{
        if id==0||int(id)>=len(p.Symbols)||!typedIRMethodSiteIdentical(
            typedIRMethodSiteType(p,p.Symbols[id].Type),sig.Params().At(j).Type()){return false}
    }
    for j,id:=range f.Results{
        if id==0||int(id)>=len(p.Symbols)||!typedIRMethodSiteIdentical(
            typedIRMethodSiteType(p,p.Symbols[id].Type),sig.Results().At(j).Type()){return false}
    }
    if f.Closure!=0{
        c:=b.Graph.Closure(f.Closure)
        if c==nil||c.Range!=nil||c.Literal==nil||c.Instance!=f.Instance||c.Package!=source||
            c.Signature==nil||f.Decl!=nil||f.Body!=c.Literal.Body||f.Receiver!=0||
            b.closures[f.Closure]!=f.Symbol||b.Graph.closureIDs[f.Instance][c.Literal]!=f.Closure||
            !types.Identical(sig,typedIRSignatureWithoutReceiver(c.Signature)){return false}
        if len(c.Captures)!=len(f.Captures){return false}
        for j,capture:=range c.Captures{
            id:=b.locals[c.Instance][capture.Var]
            if id==0||int(id)>=len(p.Symbols)||f.Captures[j]!=id||
                !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[id].Type),capture.Type){return false}
        }
        return true
    }
    if inst.InitOwner||inst.Origin==nil||inst.Decl==nil||inst.Decl.Body==nil||f.Decl!=inst.Decl||
        f.Body!=inst.Decl.Body||row.Object!=inst.Origin||b.functions[f.Instance]!=f.Symbol||
        len(f.Captures)!=0||inst.Signature==nil||
        !types.Identical(sig,typedIRSignatureWithoutReceiver(inst.Signature)){return false}
    if inst.Signature.Recv()==nil{return f.Receiver==0}
    if f.Receiver==0||int(f.Receiver)>=len(p.Symbols){return false}
    sourceSig,_:=inst.Origin.Type().(*types.Signature)
    receiver:=p.Symbols[f.Receiver]
    return sourceSig!=nil&&sourceSig.Recv()!=nil&&receiver.ID==f.Receiver&&
        receiver.Object==sourceSig.Recv()&&receiver.Kind==IRSymbolVar&&!receiver.Global&&
        typedIRMethodSiteIdentical(typedIRMethodSiteType(p,receiver.Type),inst.Signature.Recv().Type())
}

type typedIRStaticCallablePosition struct{
    block IRBlockID
    index int
}

// The common verifier runs after the interface prepass. Independently
// prove a real definition dominates the actual call (including calls
// whose ordinary argument evaluation introduces additional blocks).
func typedIRStaticCallableReach(f *IRFunction,skip IRBlockID)(map[IRBlockID]bool,bool){
    if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil,false}
    seen:=map[IRBlockID]bool{}
        todo:=[]IRBlockID{f.Entry}
        for len(todo)!=0{
            id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
            if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil,false}
            if id==skip||seen[id]{continue}
            seen[id]=true
            term:=f.Blocks[id].Term
            switch term.Kind{
            case IRJump:if len(term.Targets)!=1{return nil,false}
            case IRBranch:if len(term.Targets)!=2{return nil,false}
            case IRReturn,IRUnreachable:if len(term.Targets)!=0{return nil,false}
            default:return nil,false
            }
            todo=append(todo,term.Targets...)
        }
    return seen,true
}
func typedIRStaticCallableDominates(f *IRFunction,def,use typedIRStaticCallablePosition)bool{
    if f==nil||def.block==0||use.block==0||f.Entry==0||
        int(def.block)>=len(f.Blocks)||int(use.block)>=len(f.Blocks)||int(f.Entry)>=len(f.Blocks){return false}
    all,ok:=typedIRStaticCallableReach(f,0)
    if !ok||!all[def.block]||!all[use.block]{return false}
    if def.block==use.block{return def.index<use.index}
    without,ok:=typedIRStaticCallableReach(f,def.block)
    return ok&&!without[use.block]
}

// Both immediate and independently closed retained local method values
// require the actual selected receiver sample, exact concrete target, and
// the same no-adaptation proof. Retention never changes what was sampled.
func typedIRStaticCallableMethodFormation(b *typedIRInstanceBindings,caller,target *IRFunction,source *Package,parent *typedIRInstance,selector *ast.SelectorExpr,ref typedIRCallableRef,ctor IRInstr,producer typedIRStaticCallablePosition,definitionCount map[IRValueID]int,dominates func(typedIRStaticCallablePosition,typedIRStaticCallablePosition)bool,index *typedIRStaticCallableIndex)bool{
    return typedIRStaticCallableMethodFormationWithValidation(b,caller,target,source,parent,selector,ref,ctor,producer,definitionCount,dominates,index,nil)
}
func typedIRStaticCallableMethodFormationWithValidation(b *typedIRInstanceBindings,caller,target *IRFunction,source *Package,parent *typedIRInstance,selector *ast.SelectorExpr,ref typedIRCallableRef,ctor IRInstr,producer typedIRStaticCallablePosition,definitionCount map[IRValueID]int,dominates func(typedIRStaticCallablePosition,typedIRStaticCallablePosition)bool,index *typedIRStaticCallableIndex,validation *typedIRKnownReceiverCallValidation)bool{
    p:=b.Program
    if selector==nil||ref.Kind!=typedIRBoundMethod||ref.Instance!=ctor.Instance||
        ref.Origin==nil||ref.Selection==nil||ref.Selection!=source.Info.Selections[selector]||
        ref.Selection.Kind()!=types.MethodVal||ref.ReceiverBase!=selector.X||
        ref.Closure!=0||target.Closure!=0||target.Receiver==0||ctor.Closure!=0||
        len(ctor.Inputs)!=1||len(ctor.Places)!=0||len(ctor.FieldPath)!=0||len(ref.ReceiverPath)!=0||
        !(ctor.Receiver==IRReceiverCopy||ctor.Receiver==IRReceiverPointer)||
        ctor.Receiver!=irCallableReceiverMode(ref.ReceiverMode)||
        !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver){return false}
    chosen,method,actual,err:=typedIRConcreteMethodSelection(parent,ref.Selection)
    if err!=nil||chosen==nil||method==nil||method.Origin()!=ref.Origin||
        !typedIRMethodSiteIdentical(actual,ref.ReceiverType)||chosen.Indirect()!=ref.Indirect{return false}
    root,declaring,fields,dynamic,err:=typedIRRootForConcreteSelection(chosen,actual)
    inst:=b.Graph.Instance(target.Instance)
    if err!=nil||dynamic||inst==nil||root.Func!=inst.Origin||inst.Origin!=ref.Origin||
        !typedIRSameArgs(root.TypeArgs,inst.Args)||len(fields)!=0||
        !typedIRMethodSiteIdentical(declaring,ref.DeclaredReceiver)||inst.Signature==nil||
        inst.Signature.Recv()==nil||!typedIRMethodSiteIdentical(inst.Signature.Recv().Type(),declaring){
        return false
    }
    sample:=ctor.Inputs[0]
    if definitionCount[sample]!=1||!typedIRMethodSiteIdentical(
        typedIRMethodSiteValueType(p,caller,sample),declaring){return false}
    _,ptr:=declaring.Underlying().(*types.Pointer)
    if ptr!=(ctor.Receiver==IRReceiverPointer){return false}
    // The selected actual receiver must itself be the prior
    // sampled value of this source expression, or exact load of
    // its checked addressable place. It is NOT a family formal.
    var sampleOp IRInstr
    var samplePos typedIRStaticCallablePosition
    if index!=nil{
        var ok bool;sampleOp,ok=index.producer(sample);if !ok{return false}
        samplePos=index.positions[sample]
    }else{for j:=1;j<len(caller.Blocks);j++{for k,op:=range caller.Blocks[j].Instrs{
        for _,id:=range op.Results{if id==sample{sampleOp=op;samplePos=typedIRStaticCallablePosition{IRBlockID(j),k}}}
    }}}
    if !dominates(samplePos,producer){return false}
    recvSpan:=p.SpanNode(ref.ReceiverBase);recvUnparen:=p.SpanNode(ast.Unparen(ref.ReceiverBase))
    if source.Info.Types[ast.Unparen(ref.ReceiverBase)].Addressable(){
        if sampleOp.Op!=IRLoad||len(sampleOp.Places)!=1{return false}
        id:=sampleOp.Places[0]
        if id==0||int(id)>=len(caller.Places){return false}
        place:=caller.Places[id]
        if place.ID!=id||(place.Span!=recvSpan&&place.Span!=recvUnparen){return false}
    }else if sampleOp.Span!=recvSpan&&sampleOp.Span!=recvUnparen{return false}
    // Complete checked source receiver storage and its actual
    // evaluation window are common to immediate and retained paths.
    // The old unindexed edge may belong to a checked literal/range
    // or startup owner; reconstruct only that independently verified
    // actual source frame and physical producer index.
    if index==nil{index=newTypedIRBoundReceiverStaticCallableIndex(b,caller,source,parent,selector)}
    if validation!=nil{return typedIRBoundSampledReceiverSourceStorageWithValidation(index,ref,ctor,producer,validation)}
    return typedIRBoundSampledReceiverSourceStorage(index,ref,ctor,producer)
}

// The first scope deliberately requires a sole use of the actual
// constructor SSA, not a stored/returned/captured function value or
// a signature-compatible substitute. Any additional use is outside
// this receipt, even in a physically dead block.
func typedIRCheckedStaticCallableEdge(b *typedIRInstanceBindings,caller *IRFunction,call IRInstr)(*typedIRStaticCallableEdge,error){
    return typedIRCheckedStaticCallableEdgeWithIndex(b,caller,call,nil)
}
func typedIRCheckedStaticCallableEdgeWithIndex(b *typedIRInstanceBindings,caller *IRFunction,call IRInstr,index *typedIRStaticCallableIndex)(*typedIRStaticCallableEdge,error){
    return typedIRCheckedStaticCallableEdgeWithResultMode(b,caller,call,index,false)
}

// Only the ordinary capture-free closure receipt may request the checked
// statement-discard mode. The ordinary static result-family API above
// retains its complete materialized-result requirement for every caller.
func typedIRCheckedStaticCallableEdgeWithResultMode(b *typedIRInstanceBindings,caller *IRFunction,call IRInstr,index *typedIRStaticCallableIndex,allowClosureDiscard bool)(*typedIRStaticCallableEdge,error){
    return typedIRCheckedStaticCallableEdgeWithReceiverValidation(b,caller,call,index,allowClosureDiscard,nil)
}

// Nested source receiver validation shares only a single synchronous
// same-frame transaction. The exact existing static-callable checks
// (sole constructor use, checked source identity, target and ABI)
// remain unchanged for both ordinary and nested callers.
func typedIRCheckedStaticCallableEdgeWithReceiverValidation(b *typedIRInstanceBindings,caller *IRFunction,call IRInstr,index *typedIRStaticCallableIndex,allowClosureDiscard bool,validation *typedIRKnownReceiverCallValidation)(*typedIRStaticCallableEdge,error){
    return typedIRCheckedStaticCallableEdgeWithDiscardPolicy(b,caller,call,index,allowClosureDiscard,false,validation)
}

// Only the concrete instantiated value-record method proof requests this
// independent result-discard policy. Existing strict callable and
// capture-free closure callers keep their original wrappers.
func typedIRCheckedStaticConcreteValueMethodEdgeWithIndex(b *typedIRInstanceBindings,caller *IRFunction,call IRInstr,index *typedIRStaticCallableIndex)(*typedIRStaticCallableEdge,error){
    return typedIRCheckedStaticCallableEdgeWithDiscardPolicy(b,caller,call,index,false,true,nil)
}
func typedIRCheckedStaticCallableEdgeWithDiscardPolicy(b *typedIRInstanceBindings,caller *IRFunction,call IRInstr,index *typedIRStaticCallableIndex,allowClosureDiscard,allowValueMethodDiscard bool,validation *typedIRKnownReceiverCallValidation)(*typedIRStaticCallableEdge,error){
    fail:=func()(*typedIRStaticCallableEdge,error){return nil,fmt.Errorf("unproved actual static callable result edge")}
    if validation!=nil&&(index==nil||validation.index!=index||allowClosureDiscard||allowValueMethodDiscard){return fail()}
    if allowValueMethodDiscard&&(index==nil||allowClosureDiscard){return fail()}
    if b==nil||b.Program==nil||b.Graph==nil||caller==nil||caller.Instance==0||
        b.Program.Function(caller.Symbol)!=caller||call.Op!=IRCall||call.Callee==0||
        call.Symbol!=0||call.Instance!=0||call.Closure!=0||call.Receiver!=IRReceiverNone||
        call.DeclaringReceiver!=0||len(call.FieldPath)!=0||len(call.Places)!=0||
        call.Spread||call.BoundMask!=0||len(call.CompositeKeys)!=0||
        call.Token!=token.ILLEGAL||call.Constant!=nil||call.Index!=0||call.Span.File==0{
        return fail()
    }
    p:=b.Program
    if p.Compiler==nil||p.Compiler.fs==nil||int(call.Span.File)>=len(p.Files){return fail()}
    file:=p.Files[call.Span.File]
    if file.ID!=call.Span.File||file.Package!=caller.Package||file.AST==nil||file.Source==nil||
        p.fileIDs[file.AST]!=call.Span.File{return fail()}
    var ctor IRInstr
    var producer,invocation typedIRStaticCallablePosition
    defs,uses,calls:=0,0,0
    definitionCount:=map[IRValueID]int{}
    positions:=map[IRValueID]typedIRStaticCallablePosition{}
    dominates:=func(def,use typedIRStaticCallablePosition)bool{return typedIRStaticCallableDominates(caller,def,use)}
    if index!=nil{
        if !index.matches(b,caller){return fail()}
        u:=index.base.uses[call.Callee]
        if u.forbidden||u.calls!=1||!reflect.DeepEqual(u.consumer,call){return fail()}
        r:=index.base.producers[call.Callee]
        defs,uses,calls=r.count,u.calls,1
        ctor=r.instruction;producer=index.positions[call.Callee]
        invocation=typedIRStaticCallablePosition{u.block,u.index}
        if !index.instructionAt(producer,ctor)||!index.instructionAt(invocation,call){return fail()}
        definitionCount,positions=index.definitions,index.positions
        dominates=index.dominates
    }else{for j:=1;j<len(caller.Blocks);j++{
        block:=caller.Blocks[j]
        if block.ID!=IRBlockID(j){return fail()}
        for k,i:=range block.Instrs{
            if i.Op==IRCall&&i.Callee==call.Callee&&reflect.DeepEqual(i,call){
                invocation=typedIRStaticCallablePosition{block.ID,k};calls++
            }
            if i.Callee==call.Callee{uses++}
            for _,v:=range i.Inputs{if v==call.Callee{return fail()}}
            for _,v:=range i.Results{
                definitionCount[v]++
                positions[v]=typedIRStaticCallablePosition{block.ID,k}
                if v==call.Callee{defs++;ctor=i;producer=typedIRStaticCallablePosition{block.ID,k}}
            }
        }
        for _,v:=range block.Term.Inputs{if v==call.Callee{return fail()}}
    }
    for _,place:=range caller.Places{
        if place.Base==call.Callee||place.Index==call.Callee{return fail()}
    }}
    if defs!=1||uses!=1||calls!=1||!dominates(producer,invocation)||
        len(ctor.Results)!=1||ctor.Results[0]!=call.Callee||ctor.Symbol==0||
        ctor.Instance==0||ctor.Callee!=0||ctor.Type==0||
        ctor.DeclaringReceiver!=0||ctor.Spread||ctor.Ellipsis||ctor.BoundMask!=0||
        len(ctor.CompositeKeys)!=0||ctor.Token!=token.ILLEGAL||ctor.Constant!=nil||ctor.Index!=0||
        ctor.Span.File!=call.Span.File{return fail()}
    // Both instructions must belong to the same actual source call and
    // selected function expression, not just to equal Rust types.
    var sourceCall *ast.CallExpr
    var source *Package
    var parent *typedIRInstance
    count:=0
    if index!=nil{
        expr,owner,inst,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{
            c,ok:=e.(*ast.CallExpr);return ok&&p.SpanNode(c.Fun)==ctor.Span
        })
        if !ok{return fail()}
        sourceCall=expr.(*ast.CallExpr);source,parent=owner,inst;count=1
    }else{
    ast.Inspect(file.AST,func(n ast.Node)bool{
        x,ok:=n.(*ast.CallExpr)
        if !ok||p.SpanNode(x)!=call.Span||p.SpanNode(x.Fun)!=ctor.Span{return true}
        source,_:=typedIRMethodSiteSourceOwner(b,caller,x)
        if source!=nil{sourceCall=x;count++}
        return true
    })
    if count==1&&sourceCall!=nil{source,parent=typedIRMethodSiteSourceOwner(b,caller,sourceCall)}
    }
    if count!=1||sourceCall==nil||source==nil||parent==nil||source.Info==nil{return fail()}
    ref,ok:=b.Graph.Resolve(caller.Instance,sourceCall.Fun)
    if !ok||ref.DynamicInterface||ref.Signature==nil{return fail()}
    target:=p.Function(ctor.Symbol)
    if !typedIRStaticCallableFamilyBody(b,target)||target.Instance!=ctor.Instance{return fail()}
    sig:=directFamilySignature(p,target.Signature)
    callable:=directFamilySignature(p,ctor.Type)
    callSig:=directFamilySignature(p,call.Type)
    valueSig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteValueType(p,caller,call.Callee))
    if sig==nil||callable==nil||callSig==nil||valueSig==nil||
        !types.Identical(sig,ref.Signature)||!types.Identical(callable,sig)||
        !types.Identical(callSig,sig)||!types.Identical(valueSig,sig)||
        len(call.Inputs)!=sig.Params().Len()||(call.Ellipsis&&!sig.Variadic()){return fail()}
    discarded:=false
    valueMethodDiscard:=false
    if allowValueMethodDiscard&&sig.Results().Len()!=0{
        if index==nil||!index.matches(b,caller){return fail()}
        statementDiscard:=index.base.frame[sourceCall]&&index.base.discardedCalls[sourceCall]==1
        // The old materialized-result path remains untouched. A nonvoid
        // checked expression statement may neither invent an unused
        // result nor drop a result in a source expression that uses it.
        if statementDiscard!=(len(call.Results)==0){return fail()}
        if statementDiscard{
            // This special zero-result route is still the exact selected
            // concrete by-value record method, not an ordinary callable.
            if ctor.Op!=IRMethodRef||ref.Kind!=typedIRBoundMethod||ref.ReceiverMode!=typedIRCopyReceiver||
                ref.Indirect||ref.DynamicInterface||ctor.Receiver!=IRReceiverCopy||target.Receiver==0||
                len(ctor.Places)+len(target.Captures)+len(target.CapturedCells)!=0||
                !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver)||
                !typedIRProvedInstantiatedValueRecord(ref.DeclaredReceiver,p.GoSizes)||!typedIRProvedConcreteValueFrame(b,target){return fail()}
            valueMethodDiscard=true
        }
    }
    if len(call.Results)!=sig.Results().Len(){
        // A checked expression statement evaluates the complete callable
        // and arguments but the actual lowerer materializes no results.
        // Zero results in any other source context confer no exception.
        closureDiscard:=allowClosureDiscard&&ctor.Op==IRMakeClosure&&
            len(ctor.Places)+len(target.Captures)+len(target.CapturedCells)==0
        if (!closureDiscard&&!valueMethodDiscard)||len(call.Results)!=0||sig.Results().Len()==0||
            index==nil||!index.matches(b,caller)||!index.base.frame[sourceCall]||index.base.discardedCalls[sourceCall]!=1{
            return fail()
        }
        discarded=true
    }
    for j,id:=range call.Inputs{
        if definitionCount[id]!=1||!dominates(positions[id],invocation)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,caller,id),sig.Params().At(j).Type()){return fail()}
    }
    for j,id:=range call.Results{
        if definitionCount[id]!=1||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,caller,id),sig.Results().At(j).Type()){return fail()}
    }
    switch ctor.Op{
    case IRFuncRef:
        if ref.Kind!=typedIRDirectFunction||ref.Instance!=ctor.Instance||ref.Origin==nil||
            ref.Closure!=0||target.Closure!=0||target.Receiver!=0||ctor.Closure!=0||
            ctor.Receiver!=IRReceiverNone||len(ctor.Inputs)!=0||len(ctor.Places)!=0||len(ctor.FieldPath)!=0{
            return fail()
        }
        inst:=b.Graph.Instance(target.Instance)
        if inst==nil||inst.Origin!=ref.Origin{return fail()}
    case IRMethodRef:
        selector,_:=ast.Unparen(sourceCall.Fun).(*ast.SelectorExpr)
        if !typedIRStaticCallableMethodFormationWithValidation(b,caller,target,source,parent,selector,ref,ctor,producer,definitionCount,dominates,index,validation){return fail()}
    case IRMakeClosure:
        literal,_:=ast.Unparen(sourceCall.Fun).(*ast.FuncLit)
        closure:=b.Graph.Closure(ctor.Closure)
        if ref.Kind!=typedIRClosureValue||literal==nil||ctor.Closure==0||ref.Closure!=ctor.Closure||
            target.Closure!=ctor.Closure||ctor.Instance!=caller.Instance||target.Receiver!=0||
            ctor.Receiver!=IRReceiverNone||len(ctor.Inputs)!=0||len(ctor.FieldPath)!=0||
            closure==nil||closure.Range!=nil||closure.Literal!=literal||closure.Parent!=caller.Closure||
            closure.Instance!=caller.Instance||closure.Package!=source||
            len(ctor.Places)!=len(target.Captures){return fail()}
        // The source body proof above already compared the actual
        // original lexical capture objects with the existing bound IDs.
        for j,id:=range ctor.Places{
            if id==0||int(id)>=len(caller.Places){return fail()}
            place:=caller.Places[id]
            symbol:=target.Captures[j]
            if symbol==0||int(symbol)>=len(p.Symbols)||place.ID!=id||
                place.Kind!=IRPlaceSymbol||place.Symbol!=symbol||place.Type!=p.Symbols[symbol].Type||
                place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return fail()}
        }
    default:return fail()
    }
    return &typedIRStaticCallableEdge{bindings:b,caller:caller,target:target,sourceCall:sourceCall,discardedResults:discarded,
        ref:typedIRMethodSiteCloneRef(ref),constructorBlock:producer.block,callBlock:invocation.block,
        constructorIndex:producer.index,callIndex:invocation.index},nil
}
