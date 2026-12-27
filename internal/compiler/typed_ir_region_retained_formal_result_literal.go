package compiler

import (
 "go/ast"
 "go/types"
)

// Rejoin one exact already authenticated direct invocation and its
// contextual result conversion to the actual structural literal
// input roster. Every other operand has its own checked original
// source/physical producer proof and exact evaluation window. This
// is a complete same-block literal expression receipt, not a general
// permission for arbitrary compound expressions or map values.
func(x *typedIRRetainedFormalTransferIndex) checkedStructuralResultConsumer(proof *typedIRExplicitReceiverStorage,literal *ast.CompositeLit,selected ast.Expr,value IRValueID,want types.Type,consumer IRInstr,consumerAt,first,conversionAt typedIRStaticCallablePosition,callRows map[typedIRStaticCallablePosition]bool)bool{
 if x==nil||proof==nil||literal==nil||selected==nil||value==0||want==nil||
    consumer.Op!=IRComposite||consumer.Span!=proof.p.SpanNode(literal)||len(consumer.Results)!=1||
    first.block!=consumerAt.block||conversionAt.block!=consumerAt.block||
    !proof.index.dominates(first,conversionAt)||!proof.index.dominates(conversionAt,consumerAt)||
    !proof.index.instructionAt(consumerAt,consumer)||callRows[conversionAt]||callRows[consumerAt]{return false}
 index:=proof.index
 actual:=proof.actual(literal)
 result:=consumer.Results[0]
 if actual==nil||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(proof.p,proof.f,result),actual)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(proof.p,consumer.Type),actual)||
    index.definitions[result]!=1||index.positions[result]!=consumerAt{return false}
 covered:=map[typedIRStaticCallablePosition]bool{}
 record:=func(at typedIRStaticCallablePosition)bool{
  if at.block!=consumerAt.block||at.index<0||at.index>consumerAt.index||covered[at]{return false}
  covered[at]=true;return true
 }
 // The selected original argument windows, deferred argument
 // assignments and the real invocation were separately established
 // by orderedDirectArguments. They must be the complete actual
 // consecutive expression interval before the adjacent result
 // conversion; no unproved gap or misplaced row joins this hole.
 if len(callRows)!=conversionAt.index-first.index{return false}
 for i:=first.index;i<conversionAt.index;i++{
  at:=typedIRStaticCallablePosition{first.block,i}
  if !callRows[at]||!record(at){return false}
 }
 if !record(conversionAt){return false}
 var start,previous typedIRStaticCallablePosition
 matched:=false
 operand:=func(j,ordinal int,expr ast.Expr,destination types.Type)bool{
  input:=consumer.Inputs[j]
  if expr==selected{
   if matched||input!=value||!typedIRMethodSiteIdentical(destination,want)||
      previous.block!=0&&(previous.block!=first.block||previous.index+1!=first.index){return false}
   if start.block==0{start=first}
   previous=conversionAt;matched=true;return true
  }
  // The source selected result conversion cannot be borrowed by a
  // different element; the separate caller census also requires its
  // unique actual physical use.
  if input==value||!typedIRRegionImmediateMethodData(destination){return false}
  original,_,ok:=proof.checkedAssignmentRoot(expr,proof.p.SpanNode(expr),input,destination,consumerAt)
  if !ok{return false}
  after:=previous
  if after.block==0{after=typedIRStaticCallablePosition{consumerAt.block,-1}}
  footprint:=typedIRCheckedArgumentProducerFootprint(index,expr,original,after,consumerAt)
  earliest,ok:=typedIRRetainedResultOperandStart(footprint)
  if !ok{return false}
  if previous.block==0{
   start=earliest
   footprint.after=typedIRStaticCallablePosition{earliest.block,earliest.index-1}
  }
  proof.after=footprint.after
  checked,ok:=proof.assignedValue(expr,proof.p.SpanNode(expr),input,destination,consumerAt,0,true)
  if !ok||checked!=original||!footprint.orderedEffectsFromActualBoundary(expr,previous.block==0){return false}
  for at:=range footprint.physicalProducers{if !record(at){return false}}
  previous=footprint.end
  // The literal lowerer assigns one checked element immediately
  // after its original value, before evaluating the next element.
  // Neither a hoisted/deferred nor an unrelated conversion counts.
  if original!=input{
   at:=index.positions[input]
   if at.block!=previous.block||at.index!=previous.index+1||!record(at){return false}
   previous=at
  }
  return true
 }
 if !proof.structuralCompositeOperands(literal,false,consumer,actual,operand)||!matched||
    start.block!=consumerAt.block||previous.block!=consumerAt.block||previous.index+1!=consumerAt.index||
    !record(consumerAt)||len(covered)!=consumerAt.index-start.index+1{return false}
 for i:=start.index;i<=consumerAt.index;i++{if !covered[typedIRStaticCallablePosition{consumerAt.block,i}]{return false}}
 // Independently check the physical source occurrence roster of the
 // enclosing original literal, not merely the selected invocation.
 // Unknown outer conversions/rows, extra rows outside the evaluated
 // window, map literal forms and unproved CFG paths decline.
 return x.completeDirectArgumentRows(index,proof.p.SpanNode(literal),covered)
}
