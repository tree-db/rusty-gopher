package compiler

import (
 "go/ast"
 "go/types"
 "sort"
)

// The source span comes from the exact checked direct CallExpr; these
// physical occurrences do not authenticate value origin. Once each
// original argument has its independent source/producer receipt,
// compare the complete call interval to the custody of those actual
// producers, the original deferred assignments and the real invocation.
// This also catches an unreferenced row attributed to the call before
// the first actual argument producer or outside its evaluated window.
type typedIRRetainedFormalArgumentOccurrence struct{
 span IRSpan
 position typedIRStaticCallablePosition
}
func(x *typedIRRetainedFormalTransferIndex) completeDirectArgumentRows(index *typedIRStaticCallableIndex,span IRSpan,expected map[typedIRStaticCallablePosition]bool)bool{
 if x==nil||index==nil||index.bindings!=x.bindings||index.f==nil||index.p==nil||
    span.File==0||span.Start<0||span.End<=span.Start||len(expected)==0{return false}
 if x.argumentRows==nil{x.argumentRows=map[*IRFunction][]typedIRRetainedFormalArgumentOccurrence{}}
 rows,ok:=x.argumentRows[index.f]
 if !ok{
  // Index the actual frame once for this immutable transaction, not
  // a separate instruction sweep for each operand/source expression.
  for j,block:=range index.f.Blocks[1:]{
   if block.ID!=IRBlockID(j+1){return false}
   for k,i:=range block.Instrs{
    if i.Span.File==0||i.Span.Start<0||i.Span.End<=i.Span.Start{continue}
    rows=append(rows,typedIRRetainedFormalArgumentOccurrence{i.Span,typedIRStaticCallablePosition{block.ID,k}})
   }
  }
  sort.Slice(rows,func(i,j int)bool{
   a,b:=rows[i].span,rows[j].span
   if a.File!=b.File{return a.File<b.File}
   if a.Start!=b.Start{return a.Start<b.Start}
   return a.End<b.End
  })
  x.argumentRows[index.f]=rows
 }
 first:=sort.Search(len(rows),func(i int)bool{
  at:=rows[i].span;return at.File>span.File||at.File==span.File&&at.Start>=span.Start
 })
 seen:=map[typedIRStaticCallablePosition]bool{}
 for ;first<len(rows);first++{
  row:=rows[first];at:=row.span
  if at.File!=span.File||at.Start>=span.End{break}
  if at.End>span.End{continue} // enclosing source expression, not this call
  if !expected[row.position]||seen[row.position]{return false}
  seen[row.position]=true
 }
 return len(seen)==len(expected)
}

// The actual private direct helper and the one immutable whole
// callable load are already independently checked. For a later
// callable argument, discover the first original data-operand boundary
// from its unique checked physical producer graph. Prove all operands
// in actual source order and account for the real invocation's entire
// physical source roster. No arbitrary span-based start, common ABI,
// implicit callable adaptation, cross-block or shared authority.
func(x *typedIRRetainedFormalTransferIndex) orderedDirectArguments(index *typedIRStaticCallableIndex,sourceCall *ast.CallExpr,call IRInstr,sig *types.Signature,argument int,sampled,invocation typedIRStaticCallablePosition)bool{
 if x==nil||index==nil||index.bindings!=x.bindings||index.p==nil||index.f==nil||index.base==nil||index.base.source==nil||
    sourceCall==nil||sig==nil||argument<=0||argument>=len(call.Inputs)||
    len(call.Inputs)!=sig.Params().Len()||len(sourceCall.Args)!=len(call.Inputs)||
    sampled.block!=invocation.block||!index.dominates(sampled,invocation)||call.Op!=IRCall||call.Callee!=0||
    !index.instructionAt(invocation,call)||index.p.SpanNode(sourceCall)!=call.Span{return false}
 proof:=&typedIRExplicitReceiverStorage{b:index.bindings,p:index.p,f:index.f,index:index,source:index.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invocation.block}
 expected:=map[typedIRStaticCallablePosition]bool{}
 previous:=typedIRStaticCallablePosition{invocation.block,-1}
 var firstOriginal typedIRStaticCallablePosition
 var converted []IRValueID
 for k,arg:=range sourceCall.Args{
  actual:=call.Inputs[k]
  original:=actual
  want:=sig.Params().At(k).Type()
  if k==argument{
   if index.positions[original]!=sampled||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(index.p,index.f,original),want){return false}
   op,ok:=index.producer(original)
   if !ok||op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=original||len(op.Inputs)!=0||len(op.Places)!=1{return false}
  }else{
   if !typedIRRegionImmediateMethodData(want){return false}
   var ok bool
   original,_,ok=proof.checkedAssignmentRoot(arg,call.Span,actual,want,invocation)
   if !ok{return false}
  }
  footprint:=typedIRCheckedArgumentProducerFootprint(index,arg,original,previous,invocation)
  if footprint==nil||len(footprint.physicalProducers)==0{return false}
  if k==0{
   // The permissive discovery bound is before the first row of
   // this actual block. The completed graph determines its own
   // earliest producer. Only then authenticate each physical row
   // of its exact window, even when that row is physical index zero.
   first:=footprint.end.index
   for at:=range footprint.physicalProducers{
    if at.block!=invocation.block||at.index<0{return false}
    if at.index<first{first=at.index}
   }
   firstOriginal=typedIRStaticCallablePosition{invocation.block,first}
   previous=typedIRStaticCallablePosition{invocation.block,first-1}
   footprint.after=previous
  }
  if k!=argument{
   proof.after=previous
   authenticated,ok:=proof.assignedValue(arg,call.Span,actual,want,invocation,0,true)
   if !ok||authenticated!=original{return false}
   if original!=actual{converted=append(converted,actual)}
  }
  if !footprint.orderedEffectsFromActualBoundary(arg,k==0){return false}
  for at:=range footprint.physicalProducers{
   if expected[at]{return false}
   expected[at]=true
  }
  previous=footprint.end
 }
 if !typedIRCheckedSameBlockInvocationConversionTail(index,previous,invocation,converted,call){return false}
 // Deferred assignments are the specifically proved conversion IDs
 // in actual input order, never source-argument evaluation rows.
 for _,v:=range converted{
  at:=index.positions[v]
  if expected[at]{return false}
  expected[at]=true
 }
 if expected[invocation]{return false}
 expected[invocation]=true
 // A contextual result assignment may share the whole call's source
 // span but is not an argument evaluation. Include only an actual
 // independently checked post-call result conversion/consumer.
 if !x.addDirectPostResultConversion(index,sourceCall,call,sig,firstOriginal,invocation,expected){return false}
 // The checked post-result operand may include source parentheses
 // outside the original bare invocation. No unknown physical row in
 // this exact original expression can hide beyond the bare call span.
 span:=call.Span
 if context:=x.directResultContext(index,sourceCall);context.operand!=nil{
  if ast.Unparen(context.operand)!=sourceCall{return false}
  span=index.p.SpanNode(context.operand)
  if span.File!=call.Span.File||span.Start>call.Span.Start||span.End<call.Span.End{return false}
 }
 return x.completeDirectArgumentRows(index,span,expected)
}
