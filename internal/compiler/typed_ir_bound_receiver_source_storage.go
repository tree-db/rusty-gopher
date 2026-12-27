package compiler

import "go/ast"

// A bound receiver is evaluated before its callable formation. Rejoin
// the complete actual source evaluation window, not merely a
// dominating final sample or a matching source span. The caller has
// independently authenticated the actual source method selection,
// target, receiver type and MethodRef formation.
// Private synchronous custody for a single top-level receiver proof.
// Nested known MethodVal calls strictly precede their enclosing sample;
// completed actual edges may be reused only inside this same immutable
// source/physical validation, never cached on an index across calls
// or mutations. No arbitrary signature-based target authority.
type typedIRKnownReceiverCallValidation struct{
 index *typedIRStaticCallableIndex
 active map[typedIRStaticCallablePosition]bool
 completed map[typedIRStaticCallablePosition]*typedIRStaticCallableEdge
}
func newTypedIRKnownReceiverCallValidation(ix *typedIRStaticCallableIndex)*typedIRKnownReceiverCallValidation{
 return &typedIRKnownReceiverCallValidation{index:ix,active:map[typedIRStaticCallablePosition]bool{},
  completed:map[typedIRStaticCallablePosition]*typedIRStaticCallableEdge{}}
}
func typedIRBoundSampledReceiverSourceStorage(ix *typedIRStaticCallableIndex,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 return typedIRBoundSampledReceiverSourceStorageWithValidation(ix,ref,ctor,formation,newTypedIRKnownReceiverCallValidation(ix))
}
func typedIRBoundSampledReceiverSourceStorageWithValidation(ix *typedIRStaticCallableIndex,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition,validation *typedIRKnownReceiverCallValidation)bool{
 if validation==nil||validation.index!=ix{return false}
 if ix==nil||ix.base==nil||ix.bindings==nil||ix.p==nil||ix.f==nil||ix.base.source==nil||
    ix.base.source.Info==nil||!ix.matches(ix.bindings,ix.f)||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
    ref.ReceiverBase==nil||ref.ReceiverType==nil||ref.DeclaredReceiver==nil||len(ref.ReceiverPath)!=0||
    !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver)||ctor.Op!=IRMethodRef||len(ctor.Inputs)!=1||
    len(ctor.FieldPath)!=0||ctor.Span.File==0||formation.index<=0||!ix.instructionAt(formation,ctor){return false}
 expr:=ref.ReceiverBase;want:=ref.DeclaredReceiver
 selector,owner,_,ok:=ix.base.sourceLookup(ctor.Span,func(e ast.Expr)bool{
  s,yes:=ast.Unparen(e).(*ast.SelectorExpr)
  return yes&&s.X==expr&&ix.base.source.Info.Selections[s]==ref.Selection
 })
 if !ok||owner!=ix.base.source{return false}
 value:=ctor.Inputs[0]
 sample,ok:=ix.producer(value);at:=ix.positions[value]
 // The actual selector lowering emits the final sampled receiver
 // immediately before MethodRef, including the join-load route.
 if !ok||ix.definitions[value]!=1||at.block!=formation.block||at.index<0||at.index+1!=formation.index||
    !ix.dominates(at,formation)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(ix.p,ix.f,value),want){return false}
 addressable:=ix.base.source.Info.Types[ast.Unparen(expr)].Addressable()
 newProof:=func(rows map[typedIRStaticCallablePosition]bool,corridor *typedIRExplicitOriginCorridor,block IRBlockID,after typedIRStaticCallablePosition)*typedIRExplicitReceiverStorage{
  return &typedIRExplicitReceiverStorage{b:ix.bindings,p:ix.p,f:ix.f,index:ix,source:ix.base.source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:block,authenticated:rows,corridor:corridor,after:after}
 }
 prove:=func(proof *typedIRExplicitReceiverStorage)bool{
  if !typedIRMethodSiteIdentical(proof.actual(expr),want){return false}
  if addressable{
   // Actual selectedReceiver emits the final load at the method
   // selector; its original Place retains the checked receiver span.
   if sample.Op!=IRLoad||!typedIRRetainedPlainLocalEffect(sample)||sample.Symbol!=0||len(sample.Inputs)!=0||
      len(sample.Places)!=1||len(sample.Results)!=1||sample.Results[0]!=value||sample.Span!=ctor.Span||
      !typedIRMethodSiteIdentical(typedIRMethodSiteType(ix.p,sample.Type),want)||
      !proof.place(expr,sample.Places[0],want,at,0){return false}
   proof.authenticated[at]=true
  }else if !proof.value(expr,value,want,formation,0,true){return false}
  return proof.authenticated[at]
 }
 actualRows:=map[typedIRStaticCallablePosition]bool{}
 if !prove(newProof(actualRows,nil,formation.block,typedIRStaticCallablePosition{})){
  // An exact original checked lowerer operand has its own real
  // source-Value/Place and original evaluation entry. It is not a
  // span-only fallback for an unproved source, and independently
  // consumes every actual producer/effect in the original window.
  if typedIRBoundReceiverOriginalSameBlockWithValidation(ix,selector,ref,ctor,formation,validation){return true}
  // A separate route for a genuine independently checked expression
  // CFG, never a fallback authority for an unproved same-block row.
  flow:=ix.explicitOriginFlow(nil,nil)
  if flow==nil||!flow.frame.once(formation.block){return false}
  discovery:=newTypedIRReceiverOriginCorridor()
  if !prove(newProof(discovery.rows,discovery,0,typedIRStaticCallablePosition{}))||len(discovery.edges)==0{return false}
  first,ok:=typedIRRetainedFirstCrossBlockOperand(flow.frame,discovery)
  if !ok{return false}
  boundary:=typedIRStaticCallablePosition{first.block,first.index-1}
  receipt:=newTypedIRReceiverOriginCorridor()
  if !prove(newProof(receipt.rows,receipt,0,boundary))||len(receipt.edges)==0||!receipt.rows[first]||
     !receipt.completeFromBoundary(ix,flow.frame,boundary,formation,boundary.index==-1)||
     !receipt.checkedReceiverEvents(ix,expr)||!typedIRBoundReceiverExactSourceRows(ix,expr,formation,receipt.rows){return false}
  return typedIRCheckedLoweredReceiverChronology(ix,selector,ref,ctor,formation)
 }
 // Discover the first actual authenticated producer. No source
 // expression span or guessed row index is used as a window bound.
 first:=at
 for pos,yes:=range actualRows{
  if !yes||pos.block!=at.block||pos.index<0||pos.index>at.index||
     pos.index>=len(ix.f.Blocks[pos.block].Instrs){return false}
  if pos.index<first.index{first=pos}
 }
 boundary:=typedIRStaticCallablePosition{first.block,first.index-1}
 // Independently rebuild the actual value/Place producer footprint,
 // including all checked source events at their real physical sites.
 // For an addressable receiver, the selector-spanned final load was
 // authenticated separately above; all of its real Place operands
 // are still in the receiver expression's own source footprint.
 footprint:=&typedIRExplicitArgumentFootprint{index:ix,source:ix.p.SpanNode(expr),after:boundary,end:at,
  seenValues:map[IRValueID]bool{},physicalProducers:map[typedIRStaticCallablePosition]bool{},
  seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{},events:map[ast.Expr]typedIRStaticCallablePosition{}}
 if addressable{
  if !footprint.place(sample.Places[0],at,0){return false}
  footprint.physicalProducers[at]=true
 }else if !footprint.value(value,formation,0){return false}
 if len(footprint.physicalProducers)!=len(actualRows){return false}
 for pos:=range actualRows{if !footprint.physicalProducers[pos]{return false}}
 // The independently checked AST event census and exact contiguous
 // physical producer window also reject a projected base sample
 // hoisted across an unrelated reassignment with its final load
 // left adjacent to the method constructor. A virtual row -1 is
 // available only for a real first producer at physical row zero.
 return footprint.orderedEffectsFromActualBoundary(expr,first.index==0)&&
  typedIRBoundReceiverExactSourceRows(ix,expr,formation,actualRows)&&
  typedIRCheckedLoweredReceiverChronology(ix,selector,ref,ctor,formation)
}

// Independently account for every actual physical occurrence belonging
// to this checked receiver/selector in its real source frame, including
// an otherwise-unused producer outside the discovered local window.
func typedIRBoundReceiverExactSourceRows(ix *typedIRStaticCallableIndex,expr ast.Expr,formation typedIRStaticCallablePosition,rows map[typedIRStaticCallablePosition]bool)bool{
 if ix==nil||expr==nil||formation.block==0{return false}
 span:=ix.p.SpanNode(expr);selector:=ix.f.Blocks[formation.block].Instrs[formation.index].Span
 seen:=map[typedIRStaticCallablePosition]bool{};found:=false
 for _,row:=range ix.checkedSourceOccurrences(selector){
  if row.term{continue}
  owns:=typedIRCheckedSourceSpanContains(span,row.span)||row.span==selector
  if row.pos==formation{if !owns||rows[row.pos]||found{return false};found=true;continue}
  if owns!=rows[row.pos]{return false}
  if owns{seen[row.pos]=true}
 }
 return found&&len(seen)==len(rows)
}

// Reuse the actual source operand supplied by the already authenticated
// selectedReceiver lowering, rather than reimplementing every
// supported Go expression/Place operator in a second AST lowerer.
// This route has an independently checked original source root and
// immutable entire lowering, and separately authenticates every real
// physical dependency and checked source event in the exact original
// contiguous evaluation interval. It grants neither a new ordinary
// effect, an arbitrary indirect/interface call, nor new CFG authority.
func typedIRBoundReceiverOriginalSameBlock(ix *typedIRStaticCallableIndex,selector ast.Expr,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 return typedIRBoundReceiverOriginalSameBlockWithValidation(ix,selector,ref,ctor,formation,newTypedIRKnownReceiverCallValidation(ix))
}
func typedIRBoundReceiverOriginalSameBlockWithValidation(ix *typedIRStaticCallableIndex,selector ast.Expr,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition,validation *typedIRKnownReceiverCallValidation)bool{
 if validation==nil||validation.index!=ix{return false}
 original,ok:=typedIRCheckedOriginalLoweredReceiverOperand(ix,selector,ref,ctor,formation)
 if !ok{return false}
 expr:=original.expression;at:=ix.positions[original.sampled]
 boundary:=typedIRStaticCallablePosition{original.begin.block,original.begin.index-1}
 footprint:=&typedIRExplicitArgumentFootprint{index:ix,source:ix.p.SpanNode(expr),after:boundary,end:at,
  seenValues:map[IRValueID]bool{},physicalProducers:map[typedIRStaticCallablePosition]bool{},
  seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{},events:map[ast.Expr]typedIRStaticCallablePosition{}}
 if original.addressable{
  if !footprint.place(original.place,at,0){return false}
  footprint.physicalProducers[at]=true
 }else if !footprint.value(original.value,formation,0){return false}
 if !footprint.orderedEffectsFromActualBoundary(expr,original.begin.index==0)||
    !typedIRBoundReceiverExactSourceRows(ix,expr,formation,footprint.physicalProducers){return false}
 // The independently checked argument event roster may represent
 // existing dynamic/receive events for other callers. An original
 // receiver's nested concrete MethodVal is admitted only through the
 // same exact static callable edge and independently checked original
 // argument evaluation order, not as a signature-matched indirect
 // event. Every MethodRef producer must be the sole matched actual
 // formation of one authenticated original event in this footprint.
 formations:=map[typedIRStaticCallablePosition]bool{}
 for source,pos:=range footprint.events{
  event,exists,valid:=typedIRExplicitExpectedArgumentEvent(ix,source)
  if !valid||!exists{return false}
  op:=ix.f.Blocks[pos.block].Instrs[pos.index]
  if !event.matches(ix,op)||event.op==IRCallInterface||event.op==IRChanRecv{return false}
  if event.op==IRCall&&event.builtin==nil{
   switch event.callable.Kind{
   case typedIRDirectFunction:
    if target,ok:=typedIRRegionDirectTarget(ix.bindings,ix.f,op);!ok||target==nil{return false}
   case typedIRBoundMethod:
    edge,ok:=validation.nestedBoundCall(source,event,op,pos,formation,footprint.physicalProducers)
    if !ok{return false}
    site:=typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex}
    if formations[site]{return false};formations[site]=true
   default:return false
   }
  }
 }
 for pos:=range footprint.physicalProducers{
  op:=ix.f.Blocks[pos.block].Instrs[pos.index]
  switch op.Op{
  case IRMethodRef:if !formations[pos]{return false}
  case IRMakeClosure,IRFuncRef,IRBox,IRTypeAssert,IRCallInterface,IRChanRecv:return false
  }
 }
 return true
}

// Every nested method event is still an actual checked ordinary
// static-callable result edge and sole original constructor use. The
// existing method formation proof recursively rejoins its own source
// receiver. Strict earlier physical position prevents cyclic validation;
// the map is local to this one synchronous immutable receiver proof.
func(v *typedIRKnownReceiverCallValidation) nestedBoundCall(source ast.Expr,event typedIRExplicitArgumentEvent,call IRInstr,at,outer typedIRStaticCallablePosition,rows map[typedIRStaticCallablePosition]bool)(*typedIRStaticCallableEdge,bool){
 fail:=func()(*typedIRStaticCallableEdge,bool){return nil,false}
 if v==nil||v.index==nil{return fail()}
 ix:=v.index
 ce,ok:=source.(*ast.CallExpr)
 if !ok||event.expr!=ce||event.callable.Kind!=typedIRBoundMethod||event.callable.DynamicInterface||
    event.callable.Selection==nil||event.callable.Origin==nil||event.callable.Instance==0||
    call.Op!=IRCall||call.Callee==0||call.Ellipsis||len(call.Results)!=1||!rows[at]||
    at.block!=outer.block||!ix.dominates(at,outer)||!ix.instructionAt(at,call){return fail()}
 formation:=ix.positions[call.Callee]
 ctor,ok:=ix.producer(call.Callee)
 if !ok||ctor.Op!=IRMethodRef||formation.block!=at.block||!rows[formation]||!ix.dominates(formation,at){return fail()}
 edge:=v.completed[at]
 if edge==nil{
  if v.active[at]{return fail()}
  v.active[at]=true
  var err error
  edge,err=typedIRCheckedStaticCallableEdgeWithReceiverValidation(ix.bindings,ix.f,call,ix,false,v)
  delete(v.active,at)
  if err!=nil||edge==nil{return fail()}
  v.completed[at]=edge
 }
 if edge.bindings!=ix.bindings||edge.caller!=ix.f||edge.target==nil||edge.sourceCall!=ce||edge.discardedResults||
    edge.ref.Kind!=typedIRBoundMethod||edge.ref.DynamicInterface||edge.ref.Selection!=event.callable.Selection||
    edge.ref.Origin!=event.callable.Origin||edge.ref.Instance!=event.callable.Instance||
    edge.target.Instance!=event.callable.Instance||edge.ref.Signature==nil||
    edge.constructorBlock!=formation.block||edge.constructorIndex!=formation.index||edge.callBlock!=at.block||edge.callIndex!=at.index||
    len(ce.Args)!=len(call.Inputs)||len(ce.Args)!=edge.ref.Signature.Params().Len(){return fail()}
 // Independently rejoin actual explicit arguments after formation
 // using the existing checked source origins and complete ordered
 // argument-event/implicit-conversion tail, not a call-site type.
 proof:=&typedIRExplicitReceiverStorage{b:ix.bindings,p:ix.p,f:ix.f,index:ix,source:ix.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:at.block}
 previous:=formation
 var converted []IRValueID
 for k,arg:=range ce.Args{
  proof.after=previous
  root,ok:=proof.assignedValue(arg,call.Span,call.Inputs[k],edge.ref.Signature.Params().At(k).Type(),at,0,true)
  if !ok||!rows[ix.positions[root]]||!typedIRExplicitSameBlockArgumentEvents(ix,arg,root,previous,at){return fail()}
  if root!=call.Inputs[k]{converted=append(converted,call.Inputs[k])}
  previous=ix.positions[root]
 }
 if !typedIRExplicitSameBlockArgumentTail(ix,previous,at,converted){return fail()}
 return edge,true
}
