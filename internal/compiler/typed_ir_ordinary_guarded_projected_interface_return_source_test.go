package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Ordinary source-only guarded field delegation. A checked wider
// interface result is converted to a narrower one with an independent
// nil error. The lower factory retains two genuine concrete choices;
// no resource, root-class, runtime or hand-adapter grant is inferred.
func TestTypedIROrdinaryGuardedProjectedInterfaceReturnSource(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type Failure int
func (Failure) Error() string{return "closed"}
type Public interface { Value() int }
type Wide interface { Public; Extra() int }
type Factory struct { score int; alternate bool }
type First struct { owner *Factory; item int }
type Second struct { owner *Factory; item int }
func (x *First) Value() int{return x.owner.score+x.item}
func (x *First) Extra() int{return x.item}
func (x *Second) Value() int{return x.owner.score-x.item}
func (x *Second) Extra() int{return x.owner.score}
func (f *Factory) Make(v int) Wide {
    if f.alternate {return &Second{owner:f,item:v}}
    return &First{owner:f,item:v}
}
type Owner struct { closed bool; child *Factory }
func (o *Owner) Open(v int)(Public,error){
    if o==nil||o.closed{return nil,Failure(1)}
    return o.child.Make(v),nil
}
func main(){
    a:=&Owner{child:&Factory{score:12}}
    b:=&Owner{child:&Factory{score:40,alternate:true}}
    x,e:=a.Open(3)
    println(x!=nil,e==nil,x.Value())
    y,e:=b.Open(5)
    println(y!=nil,e==nil,y.Value())
    a.closed=true
    x,e=a.Open(7)
    println(x==nil,e!=nil)
    var absent *Owner
    x,e=absent.Open(8)
    println(x==nil,e!=nil)
}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/guardedprojectedinterface\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{
        t.Fatal("actual ordinary guarded projected interface source load",e)
    }
    // Reuse the existing production-equivalent ordinary graph fixed
    // point. This fixture intentionally demands actual interface method
    // roots, unlike the no-local-roots acyclic source helper.
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||q.familyBindings==nil||q.familyBindings.Graph==nil||
        q.familyBindings.Program!=p||q.familyBindings.Graph.archiveCutObservation!=nil||q.familyBindings.Graph.manualPlan!=nil{
        t.Fatal("actual ordinary guarded projected interface preparation",e)
    }
    b:=q.familyBindings
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual checked source owner")}
    info:=pkg.Info
    named:=func(name string)*types.Named{
        obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok{t.Fatal("actual checked named source type",name)}
        n,ok:=obj.Type().(*types.Named)
        if !ok||n.Origin()!=n{t.Fatal("actual exact named source type",name)}
        return n
    }
    public,wide,owner,factory,first,second:=named("Public"),named("Wide"),named("Owner"),named("Factory"),named("First"),named("Second")
    pi,ok:=public.Underlying().(*types.Interface)
    wi,ok2:=wide.Underlying().(*types.Interface)
    if !ok||!ok2||pi.NumMethods()!=1||wi.NumMethods()!=2||
        !types.AssignableTo(wide,public)||types.AssignableTo(public,wide)||types.Identical(wide,public)||
        !types.Implements(types.NewPointer(first),wi)||!types.Implements(types.NewPointer(second),wi)||
        !types.Implements(types.NewPointer(first),pi)||!types.Implements(types.NewPointer(second),pi){
        t.Fatal("actual independently checked narrower/wider method sets and two alternatives")
    }
    method:=func(typ *types.Named,name string)*types.Func{
        s:=types.NewMethodSet(types.NewPointer(typ)).Lookup(pkg.Type,name)
        if s==nil||s.Kind()!=types.MethodVal{t.Fatal("actual checked pointer method",name)}
        f,ok:=s.Obj().(*types.Func);if !ok{t.Fatal("actual checked function object")}
        return f
    }
    sourceOpen,sourceMake:=method(owner,"Open"),method(factory,"Make")
    openDecl,makeDecl:=b.Graph.decls[sourceOpen].decl,b.Graph.decls[sourceMake].decl
    if openDecl==nil||openDecl.Body==nil||len(openDecl.Body.List)!=2||
        makeDecl==nil||makeDecl.Body==nil||len(makeDecl.Body.List)!=2{
        t.Fatal("actual original guarded/factory source bodies")
    }
    errorType:=types.Universe.Lookup("error").Type()
    openSig:=sourceOpen.Type().(*types.Signature)
    makeSig:=sourceMake.Type().(*types.Signature)
    if openSig.Params().Len()!=1||openSig.Results().Len()!=2||makeSig.Params().Len()!=1||makeSig.Results().Len()!=1||
        !types.Identical(openSig.Params().At(0).Type(),makeSig.Params().At(0).Type())||
        !types.Identical(openSig.Results().At(0).Type(),public)||!types.Identical(openSig.Results().At(1).Type(),errorType)||
        !types.Identical(makeSig.Results().At(0).Type(),wide){
        t.Fatal("actual distinct checked single-result delegated interface and projected interface/error tuple")
    }
    frame:=func(decl *ast.FuncDecl,origin *types.Func)*IRFunction{
        var out *IRFunction
        for _,f:=range p.Functions{if f!=nil&&f.Decl==decl{
            if out!=nil{t.Fatal("duplicate selected checked source frame")};out=f
        }}
        if out==nil||out.Receiver==0||b.functions[out.Instance]!=out.Symbol||
            b.Graph.Instance(out.Instance)==nil||b.Graph.Instance(out.Instance).Origin!=origin{
            t.Fatal("actual selected pointer method frame")
        }
        return out
    }
    parent,lower:=frame(openDecl,sourceOpen),frame(makeDecl,sourceMake)
    guard,ok:=openDecl.Body.List[0].(*ast.IfStmt)
    ret,ok2:=openDecl.Body.List[1].(*ast.ReturnStmt)
    if !ok||!ok2||len(guard.Body.List)!=1||len(ret.Results)!=2{t.Fatal("actual closed guard and final source tuple")}
    or,ok:=guard.Cond.(*ast.BinaryExpr)
    if !ok||or.Op!=token.LOR{t.Fatal("actual short-circuit owner nil/closed guard")}
    nilCmp,ok:=or.X.(*ast.BinaryExpr)
    closedSel,ok2:=or.Y.(*ast.SelectorExpr)
    lowerCall,ok3:=ret.Results[0].(*ast.CallExpr)
    nilResult,ok4:=ret.Results[1].(*ast.Ident)
    if !ok||!ok2||!ok3||!ok4||nilCmp.Op!=token.EQL||info.Uses[nilResult]!=types.Universe.Lookup("nil")||
        len(lowerCall.Args)!=1{t.Fatal("actual original explicit nil-success error and forwarded call")}
    selector,ok:=lowerCall.Fun.(*ast.SelectorExpr)
    childSel,ok2:=selector.X.(*ast.SelectorExpr)
    ownerShape:=owner.Underlying().(*types.Struct)
    if !ok||!ok2||ownerShape.NumFields()!=2{t.Fatal("actual pointer interior owner field")}
    checkField:=func(s *ast.SelectorExpr,ordinal int){
        a:=info.Selections[s]
        if a==nil||a.Kind()!=types.FieldVal||a.Obj()!=ownerShape.Field(ordinal)||!a.Indirect()||
            len(a.Index())!=1||a.Index()[0]!=ordinal{
            t.Fatal("actual original selected owner field identity")
        }
        id,ok:=s.X.(*ast.Ident)
        if !ok||info.Uses[id]!=p.Symbols[parent.Receiver].Object{t.Fatal("actual original sampled receiver object")}
    }
    checkField(closedSel,0);checkField(childSel,1)
    if !types.Identical(ownerShape.Field(1).Type(),types.NewPointer(factory)){
        t.Fatal("actual concrete projected field pointer type")
    }
    instance:=b.Graph.Instance(parent.Instance)
    ref,ok:=b.Graph.Resolve(instance.ID,lowerCall.Fun)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.Origin!=sourceMake||ref.Instance!=lower.Instance||
        ref.ReceiverBase!=childSel||ref.DynamicInterface||!types.Identical(ref.ReceiverType,types.NewPointer(factory)){
        t.Fatal("actual direct selected factory method on sampled child receiver")
    }
    type located struct{op IRInstr; b IRBlockID; at int}
    find:=func(frame *IRFunction,kind IROp,n ast.Node)located{
        var out located;count:=0
        for _,bb:=range frame.Blocks[1:]{for at,i:=range bb.Instrs{
            if i.Op==kind&&i.Span==p.SpanNode(n){out=located{i,bb.ID,at};count++}
        }}
        if count!=1{
            candidates:=[]string{}
            for _,bb:=range frame.Blocks[1:]{for at,i:=range bb.Instrs{
                if i.Op==kind{candidates=append(candidates,fmt.Sprintf("block=%d instruction=%d span=%+v places=%v inputs=%v results=%v",bb.ID,at,i.Span,i.Places,i.Inputs,i.Results))}
            }}
            t.Fatalf("actual unique source operation %v for %T at %+v count %d; frame=%d candidates=%v",kind,n,p.SpanNode(n),count,frame.Symbol,candidates)
        }
        return out
    }
    producer:=func(frame *IRFunction,value IRValueID)located{
        var out located;count:=0
        for _,bb:=range frame.Blocks[1:]{for at,i:=range bb.Instrs{for _,v:=range i.Results{
            if v==value{out=located{i,bb.ID,at};count++}
        }}}
        if count!=1{t.Fatal("actual unique source result producer",value)}
        return out
    }
    load:=func(n ast.Expr,slot IRSymbolID)located{
        id,ok:=n.(*ast.Ident)
        if !ok||info.Uses[id]!=p.Symbols[slot].Object{t.Fatal("actual original local sampled input")}
        x:=find(parent,IRLoad,n)
        if len(x.op.Places)!=1||len(x.op.Results)!=1{t.Fatal("actual sampled slot operation")}
        pl:=parent.Places[x.op.Places[0]]
        if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0{
            t.Fatal("actual sampled original slot")
        }
        return x
    }
    fieldLoad:=func(s *ast.SelectorExpr,sampleNode ast.Node,x located,ordinal int)located{
        receiver:=load(s.X,parent.Receiver)
        if x.op.Op!=IRLoad||x.op.Span!=p.SpanNode(sampleNode)||len(x.op.Places)!=1||len(x.op.Results)!=1||receiver.b!=x.b||receiver.at>=x.at{
            t.Fatal("actual sampled field receiver")
        }
        place:=parent.Places[x.op.Places[0]]
        if place.Kind!=IRPlaceField||place.Parent==0||place.Base!=0||len(place.Field)!=1||place.Field[0]!=ordinal||place.Span!=p.SpanNode(s){
            t.Fatal("actual direct projected owner field")
        }
        deref:=parent.Places[place.Parent]
        if deref.Kind!=IRPlaceDeref||deref.Parent!=0||deref.Base!=receiver.op.Results[0]||deref.Span!=p.SpanNode(s)||
            !types.Identical(p.Types[deref.Type].Go,owner)||!types.Identical(p.Types[place.Type].Go,ownerShape.Field(ordinal).Type()){
            t.Fatal("actual exact owner receiver/field typed place")
        }
        return x
    }
    ctor:=find(parent,IRMethodRef,selector)
    if len(ctor.op.Inputs)!=1{t.Fatal("actual unique bound receiver operand",ctor)}
    closed:=fieldLoad(closedSel,closedSel,find(parent,IRLoad,closedSel),0)
    child:=fieldLoad(childSel,selector,producer(parent,ctor.op.Inputs[0]),1)
    nilName,ok:=nilCmp.Y.(*ast.Ident)
    if !ok||info.Uses[nilName]!=types.Universe.Lookup("nil"){t.Fatal("actual original pointer nil guard")}
    nilOwner:=load(nilCmp.X,parent.Receiver)
    nilTest:=find(parent,IRIsNil,nilCmp)
    if len(nilTest.op.Inputs)!=1||nilTest.op.Inputs[0]!=nilOwner.op.Results[0]||nilTest.op.Token!=token.EQL{
        t.Fatal("actual checked original pointer nil operation")
    }
    argument:=load(lowerCall.Args[0],parent.Params[0])
    call:=find(parent,IRCall,lowerCall)
    if ctor.op.Symbol!=lower.Symbol||ctor.op.Instance!=lower.Instance||len(ctor.op.Inputs)!=1||
        ctor.op.Inputs[0]!=child.op.Results[0]||len(ctor.op.Results)!=1||ctor.op.Receiver!=IRReceiverPointer||
        call.op.Symbol!=0||call.op.Instance!=0||call.op.Callee!=ctor.op.Results[0]||
        len(call.op.Inputs)!=1||call.op.Inputs[0]!=argument.op.Results[0]||len(call.op.Results)!=1||
        !types.Identical(p.Types[parent.Values[call.op.Results[0]].Type].Go,wide)||
        child.b!=ctor.b||ctor.b!=argument.b||argument.b!=call.b||!(child.at<ctor.at&&ctor.at<argument.at&&argument.at<call.at){
        t.Fatal("actual sampled interior field then method value then delegated interface result")
    }
    reaches:=func(f *IRFunction,from,to IRBlockID)bool{
        stack:=[]IRBlockID{from};seen:=map[IRBlockID]bool{}
        for len(stack)>0{
            id:=stack[len(stack)-1];stack=stack[:len(stack)-1]
            if id==to{return true};if id==0||int(id)>=len(f.Blocks)||seen[id]{continue}
            seen[id]=true;stack=append(stack,f.Blocks[id].Term.Targets...)
        }
        return false
    }
    nilBranch:=parent.Blocks[nilTest.b].Term
    if nilBranch.Kind!=IRBranch||len(nilBranch.Inputs)!=1||nilBranch.Inputs[0]!=nilTest.op.Results[0]||len(nilBranch.Targets)!=2||
        reaches(parent,nilBranch.Targets[0],closed.b)||!reaches(parent,nilBranch.Targets[1],closed.b){
        t.Fatal("actual short-circuit nil branch bypasses closed field dereference")
    }
    // Actual LOR branches store both sampled booleans into one local
    // temporary, whose joined load alone controls the original guard.
    skip,rhs:=nilBranch.Targets[0],nilBranch.Targets[1]
    if nilTest.b!=parent.Entry||nilBranch.Span!=p.SpanNode(or)||rhs!=closed.b||
        skip==0||rhs==0||skip==rhs{t.Fatal("actual LOR skip/RHS identities",skip,rhs,closed.b)}
    leftBlock,rightBlock:=parent.Blocks[skip],parent.Blocks[rhs]
    if leftBlock.Term.Kind!=IRJump||rightBlock.Term.Kind!=IRJump||
        len(leftBlock.Term.Targets)!=1||len(rightBlock.Term.Targets)!=1||
        leftBlock.Term.Targets[0]!=rightBlock.Term.Targets[0]||
        len(leftBlock.Instrs)!=1||len(rightBlock.Instrs)!=closed.at+2{
        t.Fatal("actual short-circuit path store/join roster",leftBlock.Term,rightBlock.Term)
    }
    leftStore,rightStore:=leftBlock.Instrs[0],rightBlock.Instrs[closed.at+1]
    if leftStore.Op!=IRStore||rightStore.Op!=IRStore||
        leftStore.Span!=p.SpanNode(or)||rightStore.Span!=p.SpanNode(or)||
        len(leftStore.Places)!=1||len(rightStore.Places)!=1||leftStore.Places[0]==0||
        leftStore.Places[0]!=rightStore.Places[0]||
        len(leftStore.Inputs)!=1||leftStore.Inputs[0]!=nilTest.op.Results[0]||
        len(rightStore.Inputs)!=1||rightStore.Inputs[0]!=closed.op.Results[0]{
        t.Fatal("actual OR temporary stores of sampled nil/closed booleans",leftStore,rightStore)
    }
    tempPlace:=parent.Places[leftStore.Places[0]]
    if tempPlace.Kind!=IRPlaceSymbol||tempPlace.Symbol==0||p.Symbols[tempPlace.Symbol].Global||
        !types.Identical(p.Types[tempPlace.Type].Go,types.Typ[types.Bool]){
        t.Fatal("actual local bool OR temporary",tempPlace)
    }
    initialized,declared:=0,0
    for _,i:=range parent.Blocks[parent.Entry].Instrs{
        if i.Op==IRDeclare&&i.Span==p.SpanNode(or)&&i.Symbol==tempPlace.Symbol{declared++}
        if i.Op==IRStore&&i.Span==p.SpanNode(or)&&len(i.Places)==1&&len(i.Inputs)==1{
            slot:=parent.Places[i.Places[0]]
            if slot.Kind!=IRPlaceSymbol||slot.Symbol!=tempPlace.Symbol{continue}
            z:=producer(parent,i.Inputs[0])
            if z.op.Op!=IRZero||z.b!=parent.Entry||z.op.Span!=p.SpanNode(or)||
                !types.Identical(p.Types[parent.Values[i.Inputs[0]].Type].Go,types.Typ[types.Bool]){
                t.Fatal("actual ordinary bool temporary zero initialization",i,z)
            }
            initialized++
        }
    }
    if declared!=1||initialized!=1{t.Fatal("actual unique OR temporary declaration/initialization",declared,initialized)}
    merged:=find(parent,IRLoad,or)
    if merged.b!=leftBlock.Term.Targets[0]||merged.at!=0||len(merged.op.Places)!=1||
        merged.op.Places[0]!=leftStore.Places[0]||len(merged.op.Results)!=1{
        t.Fatal("actual exact merged OR temporary load",merged)
    }
    var guardBranch IRBlockID
    for _,bb:=range parent.Blocks[1:]{if bb.Term.Kind==IRBranch&&bb.Term.Span==p.SpanNode(guard){
        if guardBranch!=0{t.Fatal("duplicate actual closed guard branch")};guardBranch=bb.ID
    }}
    if guardBranch==0{t.Fatal("missing actual closed guard branch")}
    gt:=parent.Blocks[guardBranch].Term
    if guardBranch!=merged.b||len(gt.Inputs)!=1||gt.Inputs[0]!=merged.op.Results[0]||len(gt.Targets)!=2||reaches(parent,gt.Targets[0],call.b)||!reaches(parent,gt.Targets[1],call.b){
        t.Fatal("actual closed guard success edge controls delegate")
    }
    final:=parent.Blocks[call.b].Term
    if final.Kind!=IRReturn||final.Span!=p.SpanNode(ret)||len(final.Inputs)!=2{
        t.Fatal("actual projected interface/error return")
    }
    rebox:=producer(parent,final.Inputs[0]);nilErr:=producer(parent,final.Inputs[1])
    if rebox.op.Op!=IRBox||len(rebox.op.Inputs)!=1||rebox.op.Inputs[0]!=call.op.Results[0]||
        !types.Identical(p.Types[parent.Values[final.Inputs[0]].Type].Go,public)||
        nilErr.op.Op!=IRZero||!types.Identical(p.Types[parent.Values[final.Inputs[1]].Type].Go,errorType)||
        rebox.b!=call.b||nilErr.b!=call.b||rebox.at<=call.at||nilErr.at<=call.at{
        t.Fatal("actual wider result rebox and independent explicit nil error")
    }
    guarded:=parent.Blocks[gt.Targets[0]].Term
    if guarded.Kind!=IRReturn||len(guarded.Inputs)!=2{t.Fatal("actual closed source return")}
    zeroResult:=producer(parent,guarded.Inputs[0]);errorResult:=producer(parent,guarded.Inputs[1])
    if zeroResult.op.Op!=IRZero||!types.Identical(p.Types[parent.Values[guarded.Inputs[0]].Type].Go,public)||
        errorResult.op.Op!=IRBox||!types.Identical(p.Types[parent.Values[guarded.Inputs[1]].Type].Go,errorType){
        t.Fatal("actual nil public result/distinct concrete source error on closed branch")
    }

    guardedSource,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(guardedSource.Results)!=2||guarded.Span!=p.SpanNode(guardedSource)||
        len(errorResult.op.Inputs)!=1||errorResult.b!=gt.Targets[0]||zeroResult.b!=gt.Targets[0]{
        t.Fatal("actual original guard return and concrete error box input")
    }
    sentinel,ok:=guardedSource.Results[1].(*ast.CallExpr)
    failure:=named("Failure")
    if !ok||len(sentinel.Args)!=1||!info.Types[sentinel.Fun].IsType()||
        !types.Identical(info.TypeOf(sentinel),failure)||
        info.Types[sentinel].Value==nil||info.Types[sentinel].Value.Kind()!=constant.Int||
        !constant.Compare(info.Types[sentinel].Value,token.EQL,constant.MakeInt64(1)){
        t.Fatal("actual exact checked Failure(1) sentinel source")
    }
    sentinelInput:=producer(parent,errorResult.op.Inputs[0])
    if sentinelInput.op.Op!=IRConst||sentinelInput.op.Span!=p.SpanNode(sentinel)||
        sentinelInput.b!=errorResult.b||sentinelInput.at>=errorResult.at||
        sentinelInput.op.Constant==nil||sentinelInput.op.Constant.Kind()!=constant.Int||
        !constant.Compare(sentinelInput.op.Constant,token.EQL,constant.MakeInt64(1))||
        !types.Identical(p.Types[parent.Values[errorResult.op.Inputs[0]].Type].Go,failure){
        t.Fatal("actual concrete Failure(1) sample boxed into error",sentinelInput,errorResult)
    }

    // Every successful lower alternative remains a genuine concrete
    // pointer box to Wide; preserve independent source choice/IR return.
    lowerGuard,ok:=makeDecl.Body.List[0].(*ast.IfStmt)
    if !ok||len(lowerGuard.Body.List)!=1||lowerGuard.Else!=nil||lowerGuard.Init!=nil{
        t.Fatal("actual lower alternative source branch")
    }
    alternateSel,ok:=lowerGuard.Cond.(*ast.SelectorExpr)
    if !ok{t.Fatal("actual alternate receiver field selector")}
    altSelection:=info.Selections[alternateSel]
    factoryShape:=factory.Underlying().(*types.Struct)
    if altSelection==nil||altSelection.Kind()!=types.FieldVal||len(altSelection.Index())!=1||
        altSelection.Index()[0]!=1||altSelection.Obj()!=factoryShape.Field(1)||
        !types.Identical(altSelection.Recv(),types.NewPointer(factory)){
        t.Fatal("actual checked alternate factory field")
    }
    altOwner,ok:=alternateSel.X.(*ast.Ident)
    if !ok||info.Uses[altOwner]!=p.Symbols[lower.Receiver].Object{t.Fatal("actual alternate receiver object")}
    altReceiver,altLoad:=find(lower,IRLoad,altOwner),find(lower,IRLoad,alternateSel)
    if len(altReceiver.op.Places)!=1||len(altReceiver.op.Results)!=1||len(altLoad.op.Places)!=1||
        len(altLoad.op.Results)!=1||altReceiver.b!=altLoad.b||altReceiver.at>=altLoad.at||
        lower.Places[altReceiver.op.Places[0]].Kind!=IRPlaceSymbol||
        lower.Places[altReceiver.op.Places[0]].Symbol!=lower.Receiver{
        t.Fatal("actual sampled alternate receiver/load",altReceiver,altLoad)
    }
    altPlace:=lower.Places[altLoad.op.Places[0]]
    if altPlace.Kind!=IRPlaceField||altPlace.Parent==0||len(altPlace.Field)!=1||altPlace.Field[0]!=1||
        altPlace.Span!=p.SpanNode(alternateSel)||!types.Identical(p.Types[altPlace.Type].Go,types.Typ[types.Bool]){
        t.Fatal("actual alternate bool field place",altPlace)
    }
    altDeref:=lower.Places[altPlace.Parent]
    if altDeref.Kind!=IRPlaceDeref||altDeref.Base!=altReceiver.op.Results[0]||
        !types.Identical(p.Types[altDeref.Type].Go,factory){t.Fatal("actual alternate receiver dereference",altDeref)}
    alternativeBranch:=lower.Blocks[altLoad.b].Term
    if alternativeBranch.Kind!=IRBranch||alternativeBranch.Span!=p.SpanNode(lowerGuard)||
        len(alternativeBranch.Inputs)!=1||alternativeBranch.Inputs[0]!=altLoad.op.Results[0]||
        len(alternativeBranch.Targets)!=2{t.Fatal("actual alternate field controls lower branch",alternativeBranch)}
    trueReturn,ok:=lowerGuard.Body.List[0].(*ast.ReturnStmt)
    falseReturn,ok2:=makeDecl.Body.List[1].(*ast.ReturnStmt)
    if !ok||!ok2{t.Fatal("actual original true/false lower returns")}
    alternatives:=map[*types.Named]IRValueID{}
    alternativeBlocks:=map[*types.Named]IRBlockID{}
    alternativeBoxes:=map[*types.Named]IRValueID{}
    for _,bb:=range lower.Blocks[1:]{
        term:=bb.Term
        if term.Kind!=IRReturn{continue}
        if len(term.Inputs)!=1{t.Fatal("actual lower interface result arity")}
        box:=producer(lower,term.Inputs[0])
        if box.op.Op!=IRBox||len(box.op.Inputs)!=1||box.b!=bb.ID||
            !types.Identical(p.Types[lower.Values[term.Inputs[0]].Type].Go,wide){
            t.Fatal("actual concrete alternative returned through original wide interface")
        }
        ptr,ok:=p.Types[lower.Values[box.op.Inputs[0]].Type].Go.(*types.Pointer)
        if !ok{t.Fatal("actual concrete pointer alternative")}
        concrete,ok:=ptr.Elem().(*types.Named)
        if !ok||concrete!=first&&concrete!=second||alternatives[concrete]!=0{t.Fatal("actual distinct source factory alternative")}
        ctor:=producer(lower,box.op.Inputs[0])
        if ctor.op.Op!=IRComposite||len(ctor.op.Inputs)!=2||len(ctor.op.CompositeKeys)!=2||
            len(ctor.op.CompositeKeys[0])!=1||ctor.op.CompositeKeys[0][0]!=0||
            len(ctor.op.CompositeKeys[1])!=1||ctor.op.CompositeKeys[1][0]!=1{
            t.Fatal("actual concrete source alternative stores its original parent and item")
        }
        capturedParent:=producer(lower,ctor.op.Inputs[0])
        if capturedParent.op.Op!=IRLoad||len(capturedParent.op.Places)!=1||
            !types.Identical(p.Types[lower.Values[ctor.op.Inputs[0]].Type].Go,types.NewPointer(factory)){
            t.Fatal("actual alternative captures sampled original factory receiver")
        }
        slot:=lower.Places[capturedParent.op.Places[0]]
        if slot.Kind!=IRPlaceSymbol||slot.Symbol!=lower.Receiver||slot.Parent!=0||slot.Base!=0||slot.Index!=0||
            capturedParent.b!=ctor.b||capturedParent.at>=ctor.at{
            t.Fatal("actual parent operand preserved in independently allocated concrete alternative")
        }
        sourceRet:=falseReturn
        if concrete==second{sourceRet=trueReturn}
        if term.Span!=p.SpanNode(sourceRet)||len(sourceRet.Results)!=1||
            len(lower.Params)!=1||ctor.b!=bb.ID||ctor.at>=box.at{
            t.Fatal("actual lower source return corresponding to concrete alternative",concrete,term)
        }
        address,ok:=sourceRet.Results[0].(*ast.UnaryExpr)
        if !ok||address.Op!=token.AND{t.Fatal("actual source pointer construction",concrete)}
        literal,ok:=address.X.(*ast.CompositeLit)
        if !ok||len(literal.Elts)!=2||ctor.op.Span!=p.SpanNode(address)||
            !types.Identical(info.TypeOf(address),types.NewPointer(concrete)){
            t.Fatal("actual checked alternative composite source",concrete,ctor)
        }
        shape:=concrete.Underlying().(*types.Struct)
        for i,el:=range literal.Elts{
            kv,ok:=el.(*ast.KeyValueExpr)
            if !ok{t.Fatal("actual keyed alternative composite field",concrete,i)}
            key,ok:=kv.Key.(*ast.Ident)
            value,vok:=kv.Value.(*ast.Ident)
            want:=lower.Receiver
            if i==1{want=lower.Params[0]}
            if !ok||!vok||info.Uses[key]!=shape.Field(i)||info.Uses[value]!=p.Symbols[want].Object{
                t.Fatal("actual original alternative constructor field/formal",concrete,i)
            }
            sample:=producer(lower,ctor.op.Inputs[i])
            if sample.op.Op!=IRLoad||sample.op.Span!=p.SpanNode(value)||len(sample.op.Places)!=1||
                sample.b!=ctor.b||sample.at>=ctor.at||
                !types.Identical(p.Types[lower.Values[ctor.op.Inputs[i]].Type].Go,shape.Field(i).Type()){
                t.Fatal("actual alternative input sampled before constructor",concrete,i,sample)
            }
            sampledSlot:=lower.Places[sample.op.Places[0]]
            if sampledSlot.Kind!=IRPlaceSymbol||sampledSlot.Symbol!=want||
                sampledSlot.Parent!=0||sampledSlot.Base!=0||sampledSlot.Index!=0{
                t.Fatal("actual alternative original receiver/formal slot",concrete,i,sampledSlot)
            }
        }
        alternatives[concrete]=box.op.Inputs[0]
        alternativeBlocks[concrete]=bb.ID
        alternativeBoxes[concrete]=term.Inputs[0]
    }
    if len(alternatives)!=2||alternatives[first]==0||alternatives[second]==0{
        t.Fatal("actual source both concrete alternatives, no selected-only flattening")
    }
    if !reaches(lower,alternativeBranch.Targets[0],alternativeBlocks[second])||
        reaches(lower,alternativeBranch.Targets[0],alternativeBlocks[first])||
        !reaches(lower,alternativeBranch.Targets[1],alternativeBlocks[first])||
        reaches(lower,alternativeBranch.Targets[1],alternativeBlocks[second]){
        t.Fatal("actual true edge returns Second, false returns First",alternativeBranch,alternativeBlocks)
    }
    dynamic:=map[*types.Named]IRTypeID{}
    for _,d:=range q.dynamic{
        ptr,ok:=d.Go.(*types.Pointer);if !ok{continue}
        n,ok:=ptr.Elem().(*types.Named);if !ok||n!=first&&n!=second{continue}
        if d.ID==0||!q.boxed[d.ID]||dynamic[n]!=0{t.Fatal("actual distinct prepared concrete interface dynamic identity")}
        dynamic[n]=d.ID
    }
    if len(dynamic)!=2||dynamic[first]==dynamic[second]{t.Fatal("actual separate prepared concrete type IDs")}
    // The actual caller demands Public.Value, and both concrete boxes
    // must bind that same canonical method key to their own source body.
    mainFrame:=p.Function(p.Entry)
    if mainFrame==nil{t.Fatal("actual main interface consumer frame")}
    var callMethodKey typedIRMethodID
    consumerValues:=[]IRValueID{}
    for _,bb:=range mainFrame.Blocks[1:]{for _,i:=range bb.Instrs{
        if i.Op!=IRCallInterface{continue}
        if len(i.Inputs)!=1||len(i.Results)!=1||
            !types.Identical(p.Types[mainFrame.Values[i.Inputs[0]].Type].Go,public){
            t.Fatal("actual Public.Value consumer shape",i)
        }
        m,err:=irInterfaceMethodObject(p,i.Symbol)
        if err!=nil||m!=pi.Method(0){t.Fatal("actual public declared Value method",err,m)}
        plan,err:=q.MethodFor(public,m)
        if err!=nil||plan.Method==0||callMethodKey!=0&&callMethodKey!=plan.Method{
            t.Fatal("actual two consumers share checked method key",err,plan)
        }
        callMethodKey=plan.Method
        consumerValues=append(consumerValues,i.Inputs[0])
    }}
    if callMethodKey==0||len(consumerValues)!=2||!q.demanded[callMethodKey]{
        t.Fatal("actual two Public.Value consumers demand the same method",callMethodKey,consumerValues)
    }
    adapterSymbols:=map[*types.Named]IRSymbolID{}
    for _,d:=range q.dynamic{
        ptr,ok:=d.Go.(*types.Pointer);if !ok{continue}
        n,ok:=ptr.Elem().(*types.Named);if !ok||n!=first&&n!=second{continue}
        wanted:=method(n,"Value")
        for _,m:=range d.Methods{
            if m.ID!=callMethodKey{continue}
            sym:=q.methodSymbols[m.Selection]
            f:=p.Function(sym)
            if adapterSymbols[n]!=0||m.Method!=wanted||sym==0||f==nil||
                b.Graph.Instance(f.Instance)==nil||b.Graph.Instance(f.Instance).Origin!=wanted{
                t.Fatal("actual concrete method adapter binds selected Value body",n,m,sym)
            }
            adapterSymbols[n]=sym
        }
    }
    if len(adapterSymbols)!=2||adapterSymbols[first]==adapterSymbols[second]{
        t.Fatal("actual distinct callable concrete adapters",adapterSymbols)
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary guarded projected interface source eligibility",e)}
    rust:=string(p.Compiler.files["src/go/main.rs"])
    body:=func(f *IRFunction)string{
        renderer:=irRustEmitter{p:p,interfaces:q,fn:f}
        marker:="pub fn "+renderer.unqualified(f.Symbol)+"("
        if strings.Count(rust,marker)!=1{t.Fatal("actual unique emitted selected function",marker)}
        text:=rust[strings.Index(rust,marker):]
        if i:=strings.Index(text[len(marker):],"\npub fn ");i>=0{text=text[:len(marker)+i]}
        return text
    }
    wrapper:=body(parent)
    want:=fmt.Sprintf("t_%d = (t_%d).rebox_interface();",final.Inputs[0],call.op.Results[0])
    if strings.Count(wrapper,want)!=1{
        t.Fatal("actual original interface success rebox preserves the dynamic value",want)
    }
    lowerBody:=body(lower)
    methodKeyText:=fmt.Sprintf("crate::go_interface::MethodKey(%d)",callMethodKey)
    for concrete,id:=range dynamic{
        key:=fmt.Sprintf("crate::go_interface::TypeKey(%d)",id)
        if strings.Count(lowerBody,key)!=1||strings.Contains(wrapper,key){
            t.Fatal("actual independently emitted distinct alternative type key",id)
        }
        renderer:=irRustEmitter{p:p,interfaces:q,fn:lower}
        prefix:=fmt.Sprintf("t_%d = crate::go_interface::BoxBuilder",alternativeBoxes[concrete])
        count:=0
        for _,line:=range strings.Split(lowerBody,"\n"){
            if !strings.Contains(line,prefix){continue}
            count++
            if !strings.Contains(line,key){t.Fatal("actual box matches selected concrete type key",line)}
            methodCount:=0
            for _,part:=range strings.Split(line,".method::<")[1:]{
                if strings.Contains(part,"("+methodKeyText+","){
                    methodCount++
                    if !strings.Contains(part,renderer.symbol(adapterSymbols[concrete])+"("){
                        t.Fatal("actual box registers matching concrete Value method adapter",part)
                    }
                }
            }
            if methodCount!=1{t.Fatal("actual single emitted Value adapter for concrete box",concrete,line)}
        }
        if count!=1{t.Fatal("actual unique emitted lower box assignment",concrete,prefix)}
    }
    mainBody:=body(mainFrame)
    for _,sample:=range consumerValues{
        prefix:=fmt.Sprintf("(t_%d).bind_method::<",sample)
        count:=0
        for _,line:=range strings.Split(mainBody,"\n"){
            if strings.Contains(line,prefix)&&strings.Contains(line,"("+methodKeyText+")"){count++}
        }
        if count!=1{t.Fatal("actual caller dispatches through same emitted method key",sample,methodKeyText,count)}
    }
}
