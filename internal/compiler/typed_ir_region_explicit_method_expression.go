package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// A direct concrete method expression has no hidden receiver sample.
// Its first actual normal argument is evaluated at invocation and must
// be the original checked explicit receiver. Keep this proof separate
// from the bound-method and retained-callable receipts: neither a
// matching signature nor a fabricated captured receiver can substitute.
type typedIRRegionExplicitMethodEdge struct{
 target *IRFunction
 constructor,invocation typedIRStaticCallablePosition
 source *ast.CallExpr
}
func typedIRRegionImmediateExplicitMethod(b *typedIRInstanceBindings,f *IRFunction,call IRInstr,index *typedIRStaticCallableIndex)(*typedIRRegionExplicitMethodEdge,bool){
 fail:=func()(*typedIRRegionExplicitMethodEdge,bool){return nil,false}
 if b==nil||b.Program==nil||b.Graph==nil||f==nil||index==nil||!index.matches(b,f)||
    call.Op!=IRCall||call.Callee==0||call.Symbol!=0||call.Instance!=0||call.Closure!=0||
    call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.FieldPath)!=0||len(call.Places)!=0||
    call.Spread||call.Ellipsis||call.BoundMask!=0||len(call.CompositeKeys)!=0||
    call.Token!=token.ILLEGAL||call.Constant!=nil||call.Index!=0||len(call.SelectCases)!=0||call.SelectDefault{return fail()}
 p:=b.Program;v:=call.Callee;use:=index.base.uses[v]
 if use.forbidden||use.calls!=1||!reflect.DeepEqual(use.consumer,call){return fail()}
 invocation:=typedIRStaticCallablePosition{use.block,use.index}
 ctor,ok:=index.producer(v);position:=index.positions[v]
 if !ok||!index.instructionAt(invocation,call)||!index.instructionAt(position,ctor)||
    position.block!=invocation.block||!index.dominates(position,invocation)||
    ctor.Op!=IRMethodRef||ctor.Receiver!=IRReceiverExplicit||ctor.DeclaringReceiver!=0||
    ctor.Symbol==0||ctor.Instance==0||ctor.Type==0||ctor.Callee!=0||ctor.Closure!=0||
    len(ctor.Inputs)!=0||len(ctor.Results)!=1||ctor.Results[0]!=v||len(ctor.Places)!=0||len(ctor.FieldPath)!=0||
    ctor.Spread||ctor.Ellipsis||ctor.BoundMask!=0||len(ctor.CompositeKeys)!=0||
    ctor.Token!=token.ILLEGAL||ctor.Constant!=nil||ctor.Index!=0||len(ctor.SelectCases)!=0||ctor.SelectDefault||
    ctor.Span.File==0||ctor.Span.File!=call.Span.File{return fail()}
 expr,source,parent,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{
  x,yes:=e.(*ast.CallExpr);return yes&&p.SpanNode(x.Fun)==ctor.Span
 })
 if !ok||source==nil||source!=index.base.source||source.Info==nil||parent==nil{return fail()}
 ce:=expr.(*ast.CallExpr);selector,ok:=ast.Unparen(ce.Fun).(*ast.SelectorExpr)
 if !ok||len(ce.Args)==0||ce.Ellipsis.IsValid(){return fail()}
 selection:=source.Info.Selections[selector]
 ref,ok:=b.Graph.Resolve(f.Instance,selector)
 if !ok||selection==nil||selection.Kind()!=types.MethodExpr||ref.Selection!=selection||
    ref.Kind!=typedIRMethodExpression||ref.ReceiverMode!=typedIRExplicitReceiver||ref.ReceiverBase!=nil||
    ref.DynamicInterface||ref.Closure!=0||ref.Origin==nil||ref.Instance!=ctor.Instance||
    ref.Signature==nil||ref.Signature.Recv()!=nil||ref.Signature.Variadic()||
    len(ref.ReceiverPath)!=0||!typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver){return fail()}
 // No constraint, promoted field adaptation, native provider, or
 // implicit pointer-to-value projection belongs to this first scope.
 if _,param:=types.Unalias(selection.Recv()).(*types.TypeParam);param{return fail()}
 if _,native,e:=p.nativeMethodReceiver(ref);e!=nil||native{return fail()}
 target:=p.Function(ctor.Symbol)
 if !typedIRStaticCallableFamilyBody(b,target)||target.Package!=f.Package||target.Instance!=ref.Instance||
    target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||target.Closure!=0||
    len(target.Captures)+len(target.CapturedCells)!=0||target.Decl==nil{return fail()}
 chosen,method,actual,e:=typedIRConcreteMethodSelection(parent,selection)
 inst:=b.Graph.Instance(target.Instance)
 if e!=nil||chosen!=selection||method==nil||method.Origin()!=ref.Origin||chosen.Indirect()!=ref.Indirect||
    inst==nil||inst.Origin!=ref.Origin||inst.Signature==nil||inst.Signature.Recv()==nil||
    !typedIRMethodSiteIdentical(actual,ref.ReceiverType)||!typedIRMethodSiteIdentical(inst.Signature.Recv().Type(),ref.DeclaredReceiver)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type),ref.DeclaredReceiver){return fail()}
 root,declaring,fields,dynamic,e:=typedIRRootForConcreteSelection(chosen,actual)
 if e!=nil||dynamic||root.Func!=inst.Origin||!typedIRSameArgs(root.TypeArgs,inst.Args)||len(fields)!=0||
    !typedIRMethodSiteIdentical(declaring,ref.DeclaredReceiver)||!typedIRRegionImmediateMethodData(declaring){return fail()}
 sig,body:=ref.Signature,inst.Signature
 if body.Variadic()||sig.Params().Len()!=body.Params().Len()+1||sig.Results().Len()!=body.Results().Len()||
    len(ce.Args)!=sig.Params().Len()||len(call.Inputs)!=sig.Params().Len()||
    (len(call.Results)!=0&&len(call.Results)!=sig.Results().Len())||
    !typedIRMethodSiteIdentical(sig.Params().At(0).Type(),ref.ReceiverType)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,ctor.Type),sig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,call.Type),sig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig){return fail()}
 for k:=0;k<body.Params().Len();k++{
  t:=body.Params().At(k).Type()
  if !typedIRMethodSiteIdentical(t,sig.Params().At(k+1).Type())||!typedIRRegionImmediateMethodData(t){return fail()}
 }
 for k:=0;k<body.Results().Len();k++{
  t:=body.Results().At(k).Type()
  if !typedIRMethodSiteIdentical(t,sig.Results().At(k).Type())||!typedIRRegionImmediateMethodData(t){return fail()}
 }
 sourceSig:=source.Info.TypeOf(selector)
 if sourceSig==nil{return fail()}
 actualSig,e:=b.Graph.ActualType(f.Instance,sourceSig)
 if e!=nil||!typedIRMethodSiteIdentical(actualSig,sig){return fail()}
 for k,id:=range call.Inputs{
  if index.definitions[id]!=1||!index.dominates(index.positions[id],invocation)||
     !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,id),sig.Params().At(k).Type()){return fail()}
 }
 for k,id:=range call.Results{
  if index.definitions[id]!=1||index.positions[id]!=invocation||
     !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,id),sig.Results().At(k).Type()){return fail()}
 }
 // Bind the explicit receiver to its own actual checked AST argument.
 // An addressable value uses the original checked place load; a
 // computed value/address must come from the exact source producer.
 // Both are evaluated after the receiver-less constructor and before
 // invocation. No implicit receiver conversion or early sampling.
 arg:=ce.Args[0];unparen:=ast.Unparen(arg);sourceType:=source.Info.TypeOf(unparen)
 if sourceType==nil{return fail()}
 actualType,e:=b.Graph.ActualType(f.Instance,sourceType)
 if e!=nil||!typedIRMethodSiteIdentical(actualType,ref.ReceiverType){return fail()}
 receiver:=call.Inputs[0];producer,ok:=index.producer(receiver)
 if !ok||!index.dominates(position,index.positions[receiver]){return fail()}
 span,bare:=p.SpanNode(arg),p.SpanNode(unparen)
 if source.Info.Types[unparen].Addressable(){
  if producer.Op!=IRLoad||len(producer.Places)!=1{return fail()}
  id:=producer.Places[0]
  if id==0||int(id)>=len(f.Places){return fail()}
  pl:=f.Places[id]
  if pl.ID!=id||(pl.Span!=span&&pl.Span!=bare){return fail()}
 }else if producer.Span!=span&&producer.Span!=bare{return fail()}
 return &typedIRRegionExplicitMethodEdge{target:target,constructor:position,invocation:invocation,source:ce},true
}
