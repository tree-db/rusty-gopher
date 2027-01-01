package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// The actual direct interface invocation, before any receiver-family
// candidates are resolved. Its ordinary parameter tuple excludes the
// sampled interface receiver. No function value or promoted receiver
// route acquires a result-family edge by matching its signature.
type typedIRDynamicFamilyCall struct{
    planner *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    caller *IRFunction
    source *ast.CallExpr
    receiver IRValueID
    receiverType types.Type
    method typedIRMethodID
    signature *types.Signature
    args []IRValueID
    instruction IRInstr
}

func typedIRCheckedDynamicFamilyCall(q *typedIRInterfacePlanner,caller *IRFunction,i IRInstr)(*typedIRDynamicFamilyCall,error){
    return typedIRCheckedDynamicFamilyInvocation(q,caller,i,0,false)
}

// Import-owner receipts may supply their independently authenticated
// demanded key and permit a standalone result-discarding call. The
// ordinary result-family proof retains its original strict result arity.
func typedIRCheckedDynamicFamilyInvocation(q *typedIRInterfacePlanner,caller *IRFunction,i IRInstr,expectedKey typedIRMethodID,allowDiscard bool)(*typedIRDynamicFamilyCall,error){
    fail:=func()(*typedIRDynamicFamilyCall,error){return nil,fmt.Errorf("unproved actual direct interface result edge")}
    if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||
        q.familyBindings.Graph==nil||caller==nil||caller.Instance==0||q.program.Function(caller.Symbol)!=caller||
        i.Op!=IRCallInterface||i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||i.Callee!=0||
        i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverInterface||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Inputs)==0||i.Spread||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||
        i.Span.File==0||int(i.Span.File)>=len(q.program.Files){return fail()}
    p,b:=q.program,q.familyBindings
    if p.Compiler==nil||p.Compiler.fs==nil{return fail()}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.Package!=caller.Package||file.AST==nil||file.Source==nil||
        p.fileIDs[file.AST]!=i.Span.File{return fail()}
    sym:=p.Symbols[i.Symbol]
    origin,_:=sym.Object.(*types.Func)
    if origin==nil||sym.ID!=i.Symbol||sym.Kind!=IRSymbolFunc||p.Function(i.Symbol)!=nil{return fail()}

    var loc typedIRStaticCallablePosition
    calls:=0
    definitions:=map[IRValueID]int{}
    positions:=map[IRValueID]typedIRStaticCallablePosition{}
    producers:=map[IRValueID]IRInstr{}
    for j:=1;j<len(caller.Blocks);j++{
        block:=caller.Blocks[j]
        if block.ID!=IRBlockID(j){return fail()}
        for k,op:=range block.Instrs{
            pos:=typedIRStaticCallablePosition{block.ID,k}
            if op.Op==IRCallInterface&&reflect.DeepEqual(op,i){loc=pos;calls++}
            for _,id:=range op.Results{definitions[id]++;positions[id]=pos;producers[id]=op}
        }
    }
    if calls!=1{return fail()}
    var call *ast.CallExpr
    count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        x,ok:=n.(*ast.CallExpr)
        if !ok||p.SpanNode(x)!=i.Span{return true}
        source,_:=typedIRMethodSiteSourceOwner(b,caller,x)
        if source!=nil{call=x;count++}
        return true
    })
    if count!=1||call==nil{return fail()}
    source,_:=typedIRMethodSiteSourceOwner(b,caller,call)
    selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    ref,ok:=b.Graph.Resolve(caller.Instance,call.Fun)
    if source==nil||source.Info==nil||selector==nil||!ok||
        ref.Kind!=typedIRBoundMethod||!ref.DynamicInterface||ref.Instance!=0||ref.Closure!=0||
        ref.Origin==nil||ref.Selection==nil||ref.Selection!=source.Info.Selections[selector]||
        ref.Selection.Kind()!=types.MethodVal||ref.ReceiverBase!=selector.X||
        ref.ReceiverMode!=typedIRInterfaceReceiver||len(ref.ReceiverPath)!=0||
        !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver)||
        b.Graph.interfaceMethodOrigin(ref.Origin)!=origin||ref.Signature==nil{return fail()}
    recvType:=typedIRMethodSiteValueType(p,caller,i.Inputs[0])
    if !typedIRMethodSiteIdentical(recvType,ref.DeclaredReceiver){return fail()}
    if _,runtimeInterface:=typedIRRuntimeInterface(recvType);!runtimeInterface{return fail()}
    selected:=types.NewMethodSet(recvType).Lookup(origin.Pkg(),origin.Name())
    if selected==nil||selected.Kind()!=types.MethodVal||!types.Identical(selected.Recv(),recvType){return fail()}
    actualMethod,_:=selected.Obj().(*types.Func)
    if actualMethod==nil||b.Graph.interfaceMethodOrigin(actualMethod)!=origin||
        actualMethod.Pkg()!=origin.Pkg()||actualMethod.Name()!=origin.Name(){return fail()}
    signature:=typedIRSignatureWithoutReceiver(selected.Type())
    if signature==nil||!types.Identical(signature,ref.Signature)||
        !types.Identical(signature,directFamilySignature(p,sym.Type))||
        !types.Identical(signature,directFamilySignature(p,i.Type))||
        len(i.Inputs)!=signature.Params().Len()+1||
        (len(i.Results)!=signature.Results().Len()&&!(allowDiscard&&expectedKey!=0&&len(i.Results)==0))||
        (i.Ellipsis&&!signature.Variadic()){return fail()}

    // Authenticate the already-bound original checked method symbol.
    // Do not intern a new symbol or narrow it by spelling alone.
    bound:=0
    for _,m:=range b.interfaceMethods{
        if m.symbol!=i.Symbol{continue}
        if m.origin!=origin||!types.Identical(m.receiver,recvType)||
            !types.Identical(m.signature,signature){return fail()}
        bound++
    }
    if bound!=1{return fail()}
    // The actual demand inventory has already recorded the exact
    // package-aware MethodKey and selected concrete callable ABI.
    key:=typedIRMethodID(0)
    identity:=types.Id(actualMethod.Pkg(),actualMethod.Name())
    for _,m:=range q.methods{
        if expectedKey!=0&&m.ID!=expectedKey{continue}
        if m.IDName!=identity||!types.Identical(m.Signature,signature){continue}
        if key!=0||m.ID==0{return fail()}
        key=m.ID
    }
    if key==0||(expectedKey!=0&&key!=expectedKey)||!q.demanded[key]{return fail()}

    receiver:=i.Inputs[0]
    recvPos:=positions[receiver]
    sample:=producers[receiver]
    if definitions[receiver]!=1||!typedIRStaticCallableDominates(caller,recvPos,loc){return fail()}
    span:=p.SpanNode(ref.ReceiverBase);unparenSpan:=p.SpanNode(ast.Unparen(ref.ReceiverBase))
    if source.Info.Types[ast.Unparen(ref.ReceiverBase)].Addressable(){
        if sample.Op!=IRLoad||len(sample.Places)!=1{return fail()}
        id:=sample.Places[0]
        if id==0||int(id)>=len(caller.Places){return fail()}
        place:=caller.Places[id]
        if place.ID!=id||(place.Span!=span&&place.Span!=unparenSpan)||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,place.Type),recvType){return fail()}
    }else if sample.Span!=span&&sample.Span!=unparenSpan{return fail()}
    for j,id:=range i.Inputs[1:]{
        if definitions[id]!=1||!typedIRStaticCallableDominates(caller,positions[id],loc)||
            !typedIRStaticCallableDominates(caller,recvPos,positions[id])||
            !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,caller,id),signature.Params().At(j).Type()){return fail()}
    }
    for j,id:=range i.Results{
        if definitions[id]!=1||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,caller,id),signature.Results().At(j).Type()){return fail()}
    }
    return &typedIRDynamicFamilyCall{planner:q,bindings:b,caller:caller,source:call,receiver:receiver,
        receiverType:recvType,method:key,signature:signature,args:append([]IRValueID(nil),i.Inputs[1:]...),
        instruction:typedIRMethodSiteCloneInstruction(i)},nil
}

// Resolve only a receiver-family atom actually produced by a checked
// concrete box. All other native, nil, unknown and formal atoms are
// handled conservatively by the family solver. This checks the exact
// selected local concrete method body, independently of the final
// emitter's ordinary dynamic method table binding.
func(c *typedIRDynamicFamilyCall) target(id IRTypeID)*IRFunction{
    if c==nil||c.planner==nil||c.bindings==nil||c.bindings.Program!=c.planner.program||
        c.bindings.Graph==nil||id==0{return nil}
    q,b:=c.planner,c.bindings
    p:=q.program
    if int(id)>=len(p.Types)||p.Types[id].Go==nil||!q.boxed[id]{return nil}
    actual:=p.Types[id].Go
    iface,ok:=typedIRRuntimeInterface(c.receiverType)
    if !ok||!types.Implements(actual,iface){return nil}
    var concrete *typedIRDynamicType
    for _,d:=range q.dynamic{
        if d==nil{return nil}
        if d.ID!=id{continue}
        if concrete!=nil||d.Go==nil||!types.Identical(d.Go,actual){return nil}
        concrete=d
    }
    if concrete==nil{return nil}
    var method *typedIRMethodBinding
    for j:=range concrete.Methods{
        m:=&concrete.Methods[j]
        if m.ID!=c.method{continue}
        if method!=nil{return nil}
        method=m
    }
    if method==nil||method.Method==nil||method.Selection==nil||method.Signature==nil||
        method.Selection.Kind()!=types.MethodVal||method.Selection.Obj()!=method.Method||
        !types.Identical(method.Selection.Recv(),actual)||
        len(method.Index)!=1||!types.Identical(method.Signature,c.signature){return nil}
    root,declaring,fields,dynamic,err:=typedIRRootForSelection(method.Selection)
    if err!=nil||dynamic||len(fields)!=0||!typedIRMethodSiteIdentical(declaring,actual)||
        root.Func==nil||root.Func.Pkg()==nil||p.packageIDs[root.Func.Pkg()]==0{return nil}
    instance,ok:=b.Graph.concreteOrigin(root.Func,root.TypeArgs)
    if !ok||instance==0{return nil}
    inst:=b.Graph.Instance(instance)
    f:=p.Function(b.functions[instance])
    if inst==nil||inst.Origin!=root.Func||inst.Signature==nil||inst.Signature.Recv()==nil||
        !typedIRSameArgs(inst.Args,root.TypeArgs)||!types.Identical(inst.Signature.Recv().Type(),declaring)||
        !types.Identical(typedIRSignatureWithoutReceiver(inst.Signature),c.signature)||
        !typedIRStaticCallableFamilyBody(b,f)||f.Instance!=instance||f.Receiver==0||
        !types.Identical(directFamilySignature(p,f.Signature),c.signature){return nil}
    return f
}
