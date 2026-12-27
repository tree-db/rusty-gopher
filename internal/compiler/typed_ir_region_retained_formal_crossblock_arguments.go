package compiler

import (
 "go/ast"
 "go/types"
)

// Keep the independently checked first callable argument's original
// same-block direct path (and existing indirect-call API) separate.
func(x *typedIRRetainedFormalTransferIndex) orderedFirstDirectArguments(index *typedIRStaticCallableIndex,sourceCall *ast.CallExpr,call IRInstr,sig *types.Signature,sampled,invocation typedIRStaticCallablePosition)bool{
 previous:=sampled
 var converted []IRValueID
 proof:=&typedIRExplicitReceiverStorage{b:index.bindings,p:index.p,f:index.f,index:index,source:index.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(sourceCall.Args);k++{
  proof.after=previous;proof.operandBlock=sampled.block
  original,ok:=proof.assignedValue(sourceCall.Args[k],index.p.SpanNode(sourceCall),call.Inputs[k],sig.Params().At(k).Type(),invocation,0,true)
  if !ok||!index.dominates(previous,index.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(index,sourceCall.Args[k],original,previous,invocation){return false}
  if original!=call.Inputs[k]{converted=append(converted,call.Inputs[k])}
  previous=index.positions[original]
 }
 return typedIRCheckedSameBlockInvocationConversionTail(index,previous,invocation,converted,call)
}

// Derive the real first physical source producer from a successfully
// authenticated original argument origin, rather than an enclosing
// source span. The unique earliest producer must dominate every
// actual recorded row on every checked argument evaluation path.
func typedIRRetainedFirstCrossBlockOperand(frame *typedIRRetainedMethodFrame,receipt *typedIRExplicitOriginCorridor)(typedIRStaticCallablePosition,bool){
 fail:=func()(typedIRStaticCallablePosition,bool){return typedIRStaticCallablePosition{},false}
 if frame==nil||receipt==nil||len(receipt.rows)==0{return fail()}
 var first typedIRStaticCallablePosition
 for at:=range receipt.rows{
  if at.block==0||at.index<0||!frame.once(at.block){return fail()}
  if _,ok:=frame.instruction(at);!ok{return fail()}
  if first.block==0||frame.dominates(at,first){first=at}
 }
 if first.block==0{return fail()}
 for at:=range receipt.rows{if at!=first&&!frame.dominates(first,at){return fail()}}
 return first,true
}

// After the original one checked private helper and actual local
// callable argument have been independently authenticated, reuse the
// complete checked explicit data origin/CFG receipt for a genuine
// non-reentered cross-block original argument evaluation. This is
// a separate actual expression corridor, not a fallback authority
// for an otherwise unproved same-block call or any post-result
// contextual conversion/boxing transport.
func(x *typedIRRetainedFormalTransferIndex) orderedCrossBlockDirectArguments(frame *typedIRRetainedMethodFrame,sourceCall *ast.CallExpr,call IRInstr,sig *types.Signature,argument int,sampled,invocation typedIRStaticCallablePosition)bool{
 if x==nil||frame==nil||frame.index==nil||frame.census==nil||sourceCall==nil||sig==nil{return false}
 index:=frame.index
 if index.bindings!=x.bindings||index.base==nil||index.base.source==nil||index.p==nil||index.f==nil||
    argument<0||argument>=len(call.Inputs)||len(call.Inputs)!=sig.Params().Len()||len(sourceCall.Args)!=len(call.Inputs)||
    call.Op!=IRCall||call.Callee!=0||!index.instructionAt(invocation,call)||index.p.SpanNode(sourceCall)!=call.Span||
    !frame.once(sampled.block)||!frame.once(invocation.block)||!frame.dominates(sampled,invocation)||
    index.explicitOriginFlow(nil,frame)==nil{return false}
 // Keep the independently proved same-block result consumers
 // separate. A different enclosing post-result context or a
 // conversion/box of an actual result has no new permission on
 // this cross-block argument route.
 if context:=x.directResultContext(index,sourceCall);context.operand!=nil{return false}
 for _,result:=range call.Results{
  for _,at:=range frame.inputUses[result]{
   op,ok:=frame.instruction(at)
   if !ok||op.Op==IRConvert||op.Op==IRBox{return false}
  }
 }
 newProof:=func(receipt *typedIRExplicitOriginCorridor)*typedIRExplicitReceiverStorage{
  return &typedIRExplicitReceiverStorage{b:index.bindings,p:index.p,f:index.f,index:index,source:index.base.source,
    activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:receipt.rows,corridor:receipt}
 }
 first:=sampled
 if argument!=0{
  discovery:=&typedIRExplicitOriginCorridor{rows:map[typedIRStaticCallablePosition]bool{},edges:map[IRBlockID]IRTerminator{}}
  proof:=newProof(discovery)
  if _,ok:=proof.assignedValue(sourceCall.Args[0],call.Span,call.Inputs[0],sig.Params().At(0).Type(),invocation,0,true);!ok{return false}
  var ok bool;first,ok=typedIRRetainedFirstCrossBlockOperand(frame,discovery)
  if !ok{return false}
 }
 boundary:=typedIRStaticCallablePosition{first.block,first.index-1}
 if !frame.once(boundary.block)||!frame.dominates(boundary,invocation){return false}
 if boundary.index>=0{if _,ok:=frame.instruction(boundary);!ok{return false}}
 receipt:=&typedIRExplicitOriginCorridor{rows:map[typedIRStaticCallablePosition]bool{},edges:map[IRBlockID]IRTerminator{}}
 proof:=newProof(receipt)
 previous:=boundary
 var converted []IRValueID
 for k,arg:=range sourceCall.Args{
  actual:=call.Inputs[k];original:=actual;want:=sig.Params().At(k).Type()
  proof.after=previous
  if k==argument{
   op,ok:=index.producer(actual)
   if !ok||index.positions[actual]!=sampled||op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=actual||
      len(op.Inputs)!=0||len(op.Places)!=1||receipt.rows[sampled]||
      !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(index.p,index.f,actual),want){return false}
   receipt.rows[sampled]=true
  }else{
   if !typedIRRegionImmediateMethodData(want){return false}
   var ok bool
   original,ok=proof.assignedValue(arg,call.Span,actual,want,invocation,0,true)
   if !ok{return false}
   if original!=actual{converted=append(converted,actual)}
  }
  at:=index.positions[original]
  if !frame.once(at.block)||!frame.dominates(previous,at)||!frame.dominates(at,invocation){return false}
  if previous.block==at.block{
   // Preserve the existing independently checked same-block
   // event/producer receipt for ordinary segments. Only the
   // independently discovered first actual row zero gets its
   // explicit virtual boundary before an evaluated operand.
   footprint:=typedIRCheckedArgumentProducerFootprint(index,arg,original,previous,invocation)
   if footprint==nil||!footprint.orderedEffectsFromActualBoundary(arg,k==0){return false}
  }
  previous=at
 }
 // This route is only for a genuine actual original expression
 // CFG. No partially failed same-block proof is bypassed.
 if len(receipt.edges)==0||!receipt.rows[first]||
    !typedIRCheckedSameBlockInvocationConversionTail(index,previous,invocation,converted,call)||
    !receipt.completeFromBoundary(index,frame,boundary,invocation,boundary.index==-1){return false}
 if receipt.rows[invocation]{return false}
 receipt.rows[invocation]=true
 return x.completeDirectArgumentRows(index,call.Span,receipt.rows)
}
