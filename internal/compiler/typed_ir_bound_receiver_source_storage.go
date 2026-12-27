package compiler

import "go/ast"

// A bound receiver is evaluated before its callable formation. Rejoin
// the complete actual source evaluation window, not merely a
// dominating final sample or a matching source span. The caller has
// independently authenticated the actual source method selection,
// target, receiver type and MethodRef formation.
func typedIRBoundSampledReceiverSourceStorage(ix *typedIRStaticCallableIndex,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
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
  if typedIRBoundReceiverOriginalSameBlock(ix,selector,ref,ctor,formation){return true}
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
 // existing dynamic/receive events for other callers. This original
 // receiver route is not authority for those or new callable/box
 // formations. Every direct invocation is separately checked against
 // its actual original generated target (canonical known builtin
 // events already carry their exact Universe object).
 for source,pos:=range footprint.events{
  event,exists,valid:=typedIRExplicitExpectedArgumentEvent(ix,source)
  if !valid||!exists{return false}
  op:=ix.f.Blocks[pos.block].Instrs[pos.index]
  if !event.matches(ix,op)||event.op==IRCallInterface||event.op==IRChanRecv{return false}
  if event.op==IRCall&&event.builtin==nil{
   if event.callable.Kind!=typedIRDirectFunction{return false}
   if target,ok:=typedIRRegionDirectTarget(ix.bindings,ix.f,op);!ok||target==nil{return false}
  }
 }
 for pos:=range footprint.physicalProducers{
  op:=ix.f.Blocks[pos.block].Instrs[pos.index]
  switch op.Op{
  case IRMakeClosure,IRMethodRef,IRFuncRef,IRBox,IRTypeAssert,IRCallInterface,IRChanRecv:return false
  }
 }
 return true
}
