package compiler

import (
 "go/ast"
 "go/types"
)

// One checked send statement can consume the selected direct call's
// one actual result after the argument evaluation and invocation.
// Keep the original AST parent by exact checked expression identity
// in the immutable owning frame, not by source span or result type.
func(x *typedIRRetainedFormalTransferIndex) directSendContext(index *typedIRStaticCallableIndex,ce *ast.CallExpr)*ast.SendStmt{
 if x==nil||index==nil||index.bindings!=x.bindings||index.base==nil||index.f==nil||
    index.f.Body==nil||ce==nil||!index.base.frame[ce]{return nil}
 if x.sendContexts==nil{x.sendContexts=map[*IRFunction]map[*ast.CallExpr]*ast.SendStmt{}}
 rows:=x.sendContexts[index.f]
 if rows==nil{
  rows=map[*ast.CallExpr]*ast.SendStmt{}
  ast.Inspect(index.f.Body,func(node ast.Node)bool{
   switch stmt:=node.(type){
   case *ast.FuncLit:return false
   case *ast.SendStmt:
    call,ok:=ast.Unparen(stmt.Value).(*ast.CallExpr)
    if ok&&index.base.frame[call]{
     if _,duplicate:=rows[call];duplicate{rows[call]=nil}else{rows[call]=stmt}
    }
   }
   return true
  })
  x.sendContexts[index.f]=rows
 }
 return rows[ce]
}

// This is result-use custody, not an argument conversion or a
// channel-transport grant. The checked send lowerer evaluates the
// channel first, then the call's original value, and may contextually
// assign its one result to the channel element at the value's span.
// Only that real post-invocation conversion is additionally accounted
// for in the complete checked direct call's physical source roster.
func(x *typedIRRetainedFormalTransferIndex) addDirectPostResultConversion(index *typedIRStaticCallableIndex,ce *ast.CallExpr,call IRInstr,sig *types.Signature,first,invocation typedIRStaticCallablePosition,expected map[typedIRStaticCallablePosition]bool)bool{
 if x==nil||x.frame==nil||index==nil||index.bindings!=x.bindings||index.p==nil||index.f==nil||index.base==nil||
    index.base.source==nil||index.base.source.Info==nil||ce==nil||sig==nil||first.block!=invocation.block||
    !index.dominates(first,invocation)||!index.instructionAt(invocation,call)||!expected[invocation]{return false}
 block:=index.f.Blocks[invocation.block]
 conversionAt:=typedIRStaticCallablePosition{invocation.block,invocation.index+1}
 // With no candidate same-span immediate contextual conversion,
 // keep the unchanged exact complete occurrence check. An unrelated
 // post-call row is never silently dropped by this function.
 if conversionAt.index>=len(block.Instrs){return true}
 conversion:=block.Instrs[conversionAt.index]
 if conversion.Op!=IRConvert||conversion.Span!=call.Span{return true}
 stmt:=x.directSendContext(index,ce)
 if stmt==nil||ast.Unparen(stmt.Value)!=ce||index.p.SpanNode(stmt.Value)!=call.Span||
    len(call.Results)!=1||sig.Results().Len()!=1||len(conversion.Inputs)!=1||
    conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1||len(conversion.Places)!=0||
    conversion.Symbol!=0||!typedIRRetainedPlainLocalEffect(conversion)||expected[conversionAt]{return false}
 sendAt:=typedIRStaticCallablePosition{invocation.block,conversionAt.index+1}
 if sendAt.index>=len(block.Instrs){return false}
 send:=block.Instrs[sendAt.index]
 if send.Op!=IRChanSend||send.Span!=index.p.SpanNode(stmt)||len(send.Inputs)!=2||
    send.Inputs[1]!=conversion.Results[0]||len(send.Results)+len(send.Places)!=0||
    send.Symbol!=0||!typedIRRetainedPlainLocalEffect(send){return false}
 p,f,b,source:=index.p,index.f,index.bindings,index.base.source
 actualChannel,err:=b.Graph.ActualType(f.Instance,source.Info.TypeOf(stmt.Chan))
 if err!=nil||actualChannel==nil{return false}
 channel,ok:=types.Unalias(actualChannel).Underlying().(*types.Chan)
 if !ok||channel.Dir()==types.RecvOnly||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,send.Type),actualChannel)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,send.Inputs[0]),actualChannel){return false}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:index,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invocation.block}
 // Authenticate the actual original send channel's earlier evaluated
 // value. This uses the existing checked value/place source proof but
 // does not make the channel eligible for any new representation.
 if !index.dominates(index.positions[send.Inputs[0]],first)||
    !proof.value(stmt.Chan,send.Inputs[0],actualChannel,first,0,false){return false}
 want:=channel.Elem()
 converted:=conversion.Results[0]
 result,actual,ok:=proof.checkedAssignmentRoot(ce,call.Span,converted,want,sendAt)
 if !ok||result!=call.Results[0]||!types.Identical(actual,sig.Results().At(0).Type())||
    types.Identical(actual,want)||!types.AssignableTo(actual,want)||
    !typedIRRegionImmediateMethodData(actual)||!typedIRRegionImmediateMethodData(want)||
    index.definitions[result]!=1||index.positions[result]!=invocation||
    index.definitions[converted]!=1||index.positions[converted]!=conversionAt{return false}
 frame:=x.frame(f)
 if frame==nil||frame.index!=index||frame.census==nil||frame.nonInput[result]||frame.nonInput[converted]||
    len(frame.inputUses[result])!=1||frame.inputUses[result][0]!=conversionAt||
    len(frame.inputUses[converted])!=1||frame.inputUses[converted][0]!=sendAt||
    index.base.uses[result].calls!=0||index.base.uses[converted].calls!=0{return false}
 expected[conversionAt]=true
 return true
}
