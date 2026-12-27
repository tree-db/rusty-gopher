package compiler

import (
 "go/ast"
 "go/types"
)

// A contextual result assignment is not part of evaluated call
// arguments. Bind the actual selected source expression to its exact
// one consumer context in the immutable checked owning frame.
type typedIRRetainedFormalResultConsumer struct{
 send *ast.SendStmt
 literal *ast.CompositeLit
 operand ast.Expr
}
func(x *typedIRRetainedFormalTransferIndex) directResultContext(index *typedIRStaticCallableIndex,ce *ast.CallExpr)typedIRRetainedFormalResultConsumer{
 if x==nil||index==nil||index.bindings!=x.bindings||index.base==nil||index.f==nil||
    index.f.Body==nil||ce==nil||!index.base.frame[ce]{return typedIRRetainedFormalResultConsumer{}}
 if x.resultContexts==nil{x.resultContexts=map[*IRFunction]map[*ast.CallExpr]typedIRRetainedFormalResultConsumer{}}
 rows:=x.resultContexts[index.f]
 if rows==nil{
  rows=map[*ast.CallExpr]typedIRRetainedFormalResultConsumer{}
  record:=func(expr ast.Expr,context typedIRRetainedFormalResultConsumer){
   call,ok:=ast.Unparen(expr).(*ast.CallExpr)
   if !ok||!index.base.frame[call]{return}
   context.operand=expr
   if _,duplicate:=rows[call];duplicate{rows[call]=typedIRRetainedFormalResultConsumer{}}else{rows[call]=context}
  }
  ast.Inspect(index.f.Body,func(node ast.Node)bool{
   switch stmt:=node.(type){
   case *ast.FuncLit:return false
   case *ast.SendStmt:record(stmt.Value,typedIRRetainedFormalResultConsumer{send:stmt})
   case *ast.CompositeLit:
    for _,operand:=range stmt.Elts{
     if key,ok:=operand.(*ast.KeyValueExpr);ok{operand=key.Value}
     record(operand,typedIRRetainedFormalResultConsumer{literal:stmt})
    }
   }
   return true
  })
  x.resultContexts[index.f]=rows
 }
 return rows[ce]
}
func(x *typedIRRetainedFormalTransferIndex) directSendContext(index *typedIRStaticCallableIndex,ce *ast.CallExpr)*ast.SendStmt{
 return x.directResultContext(index,ce).send
}

// Recover the required actual checked destination directly from the
// original source consumer, before consulting any physical result
// conversion. A moved or missing conversion cannot define its own
// contextual assignment requirement. Interface representation
// boxing remains independently owned by the existing ordinary plan.
func typedIRRetainedCheckedResultDestination(proof *typedIRExplicitReceiverStorage,context typedIRRetainedFormalResultConsumer)types.Type{
 if proof==nil||context.operand==nil{return nil}
 if stmt:=context.send;stmt!=nil{
  if context.literal!=nil||stmt.Value!=context.operand{return nil}
  actual:=proof.actual(stmt.Chan)
  if actual==nil{return nil}
  channel,ok:=types.Unalias(actual).Underlying().(*types.Chan)
  if !ok||channel.Dir()==types.RecvOnly{return nil};return channel.Elem()
 }
 literal:=context.literal
 if literal==nil{return nil}
 actual:=proof.actual(literal)
 if actual==nil{return nil}
 // The actual Go checker assigns a pointer type to a pointer-
 // elided nested literal. The lowerer recovers the concrete
 // element layout before selecting field/index destinations.
 // This is only that checked destination lookup: the existing
 // structural result-conversion proof still owns representation.
 if pointer,ok:=types.Unalias(actual).Underlying().(*types.Pointer);ok{actual=pointer.Elem()}
 var destination types.Type
 for j,el:=range literal.Elts{
  operand:=el
  if keyed,ok:=el.(*ast.KeyValueExpr);ok{operand=keyed.Value}
  if operand!=context.operand{continue}
  if destination!=nil{return nil}
  switch aggregate:=types.Unalias(actual).Underlying().(type){
  case *types.Slice:destination=aggregate.Elem()
  case *types.Array:destination=aggregate.Elem()
  case *types.Map:destination=aggregate.Elem() // a typed requirement only, not structural/box authority
  case *types.Struct:
   ordinal:=j
   if keyed,ok:=el.(*ast.KeyValueExpr);ok{
    var proved bool;ordinal,proved=proof.literalField(literal,keyed.Key,aggregate)
    if !proved{return nil}
   }
   if ordinal<0||ordinal>=aggregate.NumFields(){return nil}
   destination=aggregate.Field(ordinal).Type()
  default:return nil
  }
 }
 return destination
}

// Discover the actual first source operand producer rather than a
// guessed span boundary. The subsequent complete checked footprint
// must own every physical row up to the actual value.
func typedIRRetainedResultOperandStart(footprint *typedIRExplicitArgumentFootprint)(typedIRStaticCallablePosition,bool){
 if footprint==nil||len(footprint.physicalProducers)==0{return typedIRStaticCallablePosition{},false}
 first:=footprint.end.index
 for at:=range footprint.physicalProducers{
  if at.block!=footprint.end.block||at.index<0{return typedIRStaticCallablePosition{},false}
  if at.index<first{first=at.index}
 }
 return typedIRStaticCallablePosition{footprint.end.block,first},true
}

// This is only custody of the already evaluated original send
// channel; it is not channel-transport authority. Preserve the old
// checked local/place route, and authenticate a newly supported whole
// computed direct source value with the exact complete earlier window.
func(x *typedIRRetainedFormalTransferIndex) checkedResultSendChannel(proof *typedIRExplicitReceiverStorage,stmt *ast.SendStmt,send IRInstr,sendAt,first typedIRStaticCallablePosition,want types.Type)bool{
 if proof==nil||stmt==nil||len(send.Inputs)!=2{return false}
 index:=proof.index
 channel:=send.Inputs[0]
 end:=index.positions[channel]
 if !index.dominates(end,first)||!index.dominates(first,sendAt){return false}
 if proof.value(stmt.Chan,channel,want,first,0,false){return true}
 if _,ok:=ast.Unparen(stmt.Chan).(*ast.CallExpr);!ok||end.block!=first.block||end.index+1!=first.index{return false}
 if !proof.value(stmt.Chan,channel,want,first,0,true){return false}
 footprint:=typedIRCheckedArgumentProducerFootprint(index,stmt.Chan,channel,typedIRStaticCallablePosition{end.block,-1},first)
 start,ok:=typedIRRetainedResultOperandStart(footprint)
 if !ok{return false}
 footprint.after=typedIRStaticCallablePosition{start.block,start.index-1}
 return footprint.orderedEffectsFromActualBoundary(stmt.Chan,true)&&
  x.completeDirectArgumentRows(index,proof.p.SpanNode(stmt.Chan),footprint.physicalProducers)
}

// This is result-use custody, not an argument conversion or a new
// aggregate or channel representation. The original call's one
// contextual assignment conversion must have the exact original
// checked source parent and sole proved physical consumer. The
// original direct arguments and selected helper are already proved.
func(x *typedIRRetainedFormalTransferIndex) addDirectPostResultConversion(index *typedIRStaticCallableIndex,ce *ast.CallExpr,call IRInstr,sig *types.Signature,first,invocation typedIRStaticCallablePosition,expected map[typedIRStaticCallablePosition]bool)bool{
 if x==nil||x.frame==nil||index==nil||index.bindings!=x.bindings||index.p==nil||index.f==nil||index.base==nil||
    index.base.source==nil||index.base.source.Info==nil||ce==nil||sig==nil||first.block!=invocation.block||
    !index.dominates(first,invocation)||!index.instructionAt(invocation,call)||!expected[invocation]{return false}
 block:=index.f.Blocks[invocation.block]
 conversionAt:=typedIRStaticCallablePosition{invocation.block,invocation.index+1}
 // The actual lowering may stamp this contextual assignment at the
 // full selected source operand (including parentheses), while the
 // original direct invocation is stamped at its unparenthesized call.
 // Only the exact checked source parent determines the larger span.
 context:=x.directResultContext(index,ce)
 conversionSpan:=call.Span
 if context.operand!=nil{
  if ast.Unparen(context.operand)!=ce{return false}
  conversionSpan=index.p.SpanNode(context.operand)
  if conversionSpan.File!=call.Span.File||conversionSpan.Start>call.Span.Start||conversionSpan.End<call.Span.End{return false}
 }
 p,f,b,source:=index.p,index.f,index.bindings,index.base.source
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:index,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invocation.block}
 var checkedDestination types.Type
 if context.operand!=nil{
  checkedDestination=typedIRRetainedCheckedResultDestination(proof,context)
  actual:=proof.actual(context.operand)
  if checkedDestination==nil||actual==nil||len(call.Results)!=1||sig.Results().Len()!=1||
     !typedIRMethodSiteIdentical(actual,sig.Results().At(0).Type())||!types.AssignableTo(actual,checkedDestination){return false}
  // Only ordinary data-to-data implicit assignments need this
  // IRConvert custody. Existing ordinary interface boxes retain
  // their separate representation proof, not this authority.
  if typedIRRegionImmediateMethodData(actual)&&typedIRRegionImmediateMethodData(checkedDestination){
   frame:=x.frame(f);result:=call.Results[0]
   if frame==nil||frame.index!=index||frame.census==nil{return false}
   if !types.Identical(actual,checkedDestination){
    if frame.nonInput[result]||len(frame.inputUses[result])!=1||frame.inputUses[result][0]!=conversionAt||
       conversionAt.index>=len(block.Instrs)||block.Instrs[conversionAt.index].Op!=IRConvert||
       block.Instrs[conversionAt.index].Span!=conversionSpan{return false}
   }else{
    // The checked assignment has identical types, so a physical
    // conversion of its actual result is not an implicit assignment
    // owned by this context, wherever that row has been placed.
    for _,at:=range frame.inputUses[result]{
     op,ok:=frame.instruction(at);if !ok||op.Op==IRConvert{return false}
    }
   }
  }
 }
 if conversionAt.index>=len(block.Instrs){return true}
 conversion:=block.Instrs[conversionAt.index]
 if conversion.Op!=IRConvert{return true}
 if conversion.Span!=conversionSpan{
  // An adjacent actual consumer of this recognized result may not
  // escape custody by carrying a different enclosing source span.
  if context.operand!=nil&&len(call.Results)==1&&len(conversion.Inputs)==1&&conversion.Inputs[0]==call.Results[0]{return false}
  return true
 }
 if context.operand==nil||(context.send==nil)==(context.literal==nil)||len(call.Results)!=1||sig.Results().Len()!=1||
    len(conversion.Inputs)!=1||conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1||
    len(conversion.Places)!=0||conversion.Symbol!=0||!typedIRRetainedPlainLocalEffect(conversion)||expected[conversionAt]{return false}
 frame:=x.frame(f)
 result,converted:=call.Results[0],conversion.Results[0]
 if frame==nil||frame.index!=index||frame.census==nil||frame.nonInput[result]||frame.nonInput[converted]||
    len(frame.inputUses[result])!=1||frame.inputUses[result][0]!=conversionAt||len(frame.inputUses[converted])!=1||
    index.base.uses[result].calls!=0||index.base.uses[converted].calls!=0{return false}
 consumerAt:=frame.inputUses[converted][0]
 consumer,ok:=frame.instruction(consumerAt)
 if !ok||consumerAt.block!=invocation.block||!index.dominates(conversionAt,consumerAt){return false}
 want:=typedIRMethodSiteValueType(p,f,converted)
 if !typedIRMethodSiteIdentical(checkedDestination,want){return false}
 assignment,actual,ok:=proof.checkedAssignmentRoot(context.operand,conversionSpan,converted,want,consumerAt)
 if !ok||assignment!=result||!types.Identical(actual,sig.Results().At(0).Type())||
    types.Identical(actual,want)||!types.AssignableTo(actual,want)||
    !typedIRRegionImmediateMethodData(actual)||!typedIRRegionImmediateMethodData(want)||
    index.definitions[result]!=1||index.positions[result]!=invocation||
    index.definitions[converted]!=1||index.positions[converted]!=conversionAt{return false}
 if stmt:=context.send;stmt!=nil{
  if stmt.Value!=context.operand||ast.Unparen(stmt.Value)!=ce||p.SpanNode(stmt.Value)!=conversionSpan||consumerAt.index!=conversionAt.index+1||
     consumer.Op!=IRChanSend||consumer.Span!=p.SpanNode(stmt)||len(consumer.Inputs)!=2||
     consumer.Inputs[1]!=converted||len(consumer.Results)+len(consumer.Places)!=0||
     consumer.Symbol!=0||!typedIRRetainedPlainLocalEffect(consumer){return false}
  actualChannel,err:=b.Graph.ActualType(f.Instance,source.Info.TypeOf(stmt.Chan))
  if err!=nil||actualChannel==nil{return false}
  channel,ok:=types.Unalias(actualChannel).Underlying().(*types.Chan)
  if !ok||channel.Dir()==types.RecvOnly||
     !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,consumer.Type),actualChannel)||
     !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,consumer.Inputs[0]),actualChannel)||
     !typedIRMethodSiteIdentical(channel.Elem(),want)||
     !x.checkedResultSendChannel(proof,stmt,consumer,consumerAt,first,actualChannel){return false}
 }else if !x.checkedStructuralResultConsumer(proof,context.literal,context.operand,converted,want,consumer,consumerAt,first,conversionAt,expected){
  return false
 }
 expected[conversionAt]=true
 return true
}
