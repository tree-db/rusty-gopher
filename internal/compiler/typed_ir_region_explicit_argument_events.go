package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// A dependency walk alone cannot prove lexical evaluation: an unused
// source sibling may disappear from the walk and a duplicate effect
// can remain outside it. Enumerate the checked source events and the
// physical event occurrences independently before comparing order.
type typedIRExplicitArgumentEvent struct{
 expr ast.Expr
 op IROp
 builtin types.Object
 callable typedIRCallableRef
 channel types.Type
}

// This census covers the existing immediate argument evaluation
// events, not a new effect authority. Statement-only effects and
// other invocation forms have no admitted source event in this
// same-block expression window.
func typedIRExplicitArgumentEventOperation(op IROp)bool{
 switch op{
 case IRCall,IRCallInterface,IRChanRecv,IRLen,IRCap,IRMake,IRNew,IRAppend,IRCopy,IRDelete,IRClear,
  IRStore,IRDefer,IRRangeFuncCall,IRManualInvoke,IRManualInit,IRNativeReceiverGuard,IRManualLocalResourceInvoke,
  IRChanSend,IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRGo,IRGoMethod,IRGoClosure,IRSelectCommit,IRGoIndirect:
  return true
 }
 return false
}

// Determine the event from the actual checked expression, without
// consulting either a value producer or the physical event roster.
func typedIRExplicitExpectedArgumentEvent(index *typedIRStaticCallableIndex,expr ast.Expr)(typedIRExplicitArgumentEvent,bool,bool){
 fail:=func()(typedIRExplicitArgumentEvent,bool,bool){return typedIRExplicitArgumentEvent{},false,false}
 none:=func()(typedIRExplicitArgumentEvent,bool,bool){return typedIRExplicitArgumentEvent{},false,true}
 if index==nil||index.p==nil||index.f==nil||index.base==nil||index.bindings==nil||index.bindings.Graph==nil||
    index.base.source==nil||index.base.source.Info==nil||expr==nil{return fail()}
 source:=index.base.source;info:=source.Info
 if tv:=info.Types[expr];tv.Value!=nil||tv.IsType(){return none()}
 switch e:=expr.(type){
 case *ast.UnaryExpr:
  if e.Op!=token.ARROW{return none()}
  t:=info.TypeOf(e.X)
  if !index.base.frame[e]||info.TypeOf(e)==nil||t==nil{return fail()}
  actual,err:=index.bindings.Graph.ActualType(index.f.Instance,t)
  if err!=nil||actual==nil{return fail()}
  ch,ok:=types.Unalias(actual).Underlying().(*types.Chan)
  if !ok||ch.Dir()==types.SendOnly{return fail()}
  return typedIRExplicitArgumentEvent{expr:e,op:IRChanRecv,channel:actual},true,true
 case *ast.CallExpr:
  if info.Types[e.Fun].IsType(){return none()}
  if !index.base.frame[e]||info.TypeOf(e)==nil||info.TypeOf(e.Fun)==nil{return fail()}
  if id,ok:=ast.Unparen(e.Fun).(*ast.Ident);ok{
   if builtin,yes:=info.Uses[id].(*types.Builtin);yes{
    if types.Universe.Lookup(builtin.Name())!=builtin{return fail()}
    op:=IRCall
    switch builtin.Name(){
    case "len":op=IRLen
    case "cap":op=IRCap
    case "make":op=IRMake
    case "new":op=IRNew
    case "append":op=IRAppend
    case "copy":op=IRCopy
    case "min","max","real","imag","complex":
    default:return fail()
    }
    return typedIRExplicitArgumentEvent{expr:e,op:op,builtin:builtin},true,true
   }
  }
  ref,ok:=index.bindings.Graph.Resolve(index.f.Instance,e.Fun)
  if !ok||ref.Signature==nil{return fail()}
  op:=IRCall
  switch ref.Kind{
  case typedIRDirectFunction:
   if ref.Instance==0||ref.Origin==nil{return fail()}
  case typedIRBoundMethod:
   if ref.DynamicInterface&&ref.ReceiverMode!=typedIRConstraintInterfaceReceiver{op=IRCallInterface}
  case typedIRMethodExpression,typedIRClosureValue,typedIRIndirectFunction:
  default:return fail()
  }
  return typedIRExplicitArgumentEvent{expr:e,op:op,callable:ref},true,true
 }
 return none()
}

func(e typedIRExplicitArgumentEvent) matches(index *typedIRStaticCallableIndex,op IRInstr)bool{
 if e.expr==nil||op.Op!=e.op||index==nil||index.p==nil||index.f==nil||index.bindings==nil||
    op.Span!=index.p.SpanNode(e.expr){return false}
 if e.builtin!=nil{
  return op.Symbol!=0&&int(op.Symbol)<len(index.p.Symbols)&&index.p.Symbols[op.Symbol].Kind==IRSymbolBuiltin&&
   index.p.Symbols[op.Symbol].Object==e.builtin&&op.Callee==0&&op.Instance==0&&op.Closure==0
 }
 if e.op==IRChanRecv{
  return e.channel!=nil&&op.Callee==0&&op.Symbol==0&&len(op.Inputs)==1&&
   typedIRMethodSiteIdentical(typedIRMethodSiteType(index.p,op.Type),e.channel)&&
   typedIRMethodSiteIdentical(typedIRMethodSiteValueType(index.p,index.f,op.Inputs[0]),e.channel)
 }
 ref:=e.callable
 if ref.Signature==nil||!typedIRMethodSiteIdentical(typedIRMethodSiteType(index.p,op.Type),ref.Signature){return false}
 switch{
 case ref.Kind==typedIRDirectFunction:
  return op.Callee==0&&op.Instance==ref.Instance&&op.Symbol!=0&&
   index.bindings.functions[ref.Instance]==op.Symbol&&int(op.Symbol)<len(index.p.Symbols)&&
   index.p.Symbols[op.Symbol].Object==ref.Origin
 case e.op==IRCallInterface:
  if op.Callee!=0||op.Symbol==0||int(op.Symbol)>=len(index.p.Symbols)||ref.Origin==nil||
     op.Receiver!=IRReceiverInterface{return false}
  method,ok:=index.p.Symbols[op.Symbol].Object.(*types.Func)
  if !ok{return false}
  graph:=index.bindings.Graph
  return graph.interfaceMethodOrigin(method)==graph.interfaceMethodOrigin(ref.Origin)
 default:
  // The downstream ordinary effect planner still authenticates the
  // actually selected callable/target. This receipt binds only the
  // checked invocation form and its original ordered source event.
  return op.Callee!=0&&op.Symbol==0&&op.Instance==0&&op.Closure==0&&
   typedIRMethodSiteIdentical(typedIRMethodSiteValueType(index.p,index.f,op.Callee),ref.Signature)
 }
}

func(x *typedIRExplicitArgumentFootprint) recordEffect(op IRInstr,at typedIRStaticCallablePosition)bool{
 if !typedIRExplicitArgumentEventOperation(op.Op){return true}
 if x==nil||x.index==nil||x.index.base==nil||x.index.base.source==nil{return false}
 index:=x.index
 event,owner,_,ok:=index.base.sourceLookup(op.Span,func(expr ast.Expr)bool{
  expected,exists,valid:=typedIRExplicitExpectedArgumentEvent(index,expr)
  return valid&&exists&&expected.matches(index,op)
 })
 if !ok||owner!=index.base.source||event==nil{return false}
 if x.events==nil{x.events=map[ast.Expr]typedIRStaticCallablePosition{}}
 if old,seen:=x.events[event];seen{return old==at} // one producer can supply several result IDs
 x.events[event]=at;return true
}

// Every actual physical occurrence of an event span in this immutable
// frame is indexed once, including resultless and unreachable rows.
// No repeated whole-frame scan per argument or per source AST node.
func(x *typedIRStaticCallableIndex) explicitArgumentEventOccurrences()map[IRSpan][]typedIRStaticCallablePosition{
 if x.argumentEventOccurrences==nil{
  x.argumentEventOccurrences=map[IRSpan][]typedIRStaticCallablePosition{}
  for _,block:=range x.f.Blocks[1:]{for j,op:=range block.Instrs{
   if typedIRExplicitArgumentEventOperation(op.Op){
    x.argumentEventOccurrences[op.Span]=append(x.argumentEventOccurrences[op.Span],typedIRStaticCallablePosition{block.ID,j})
   }
  }}
 }
 return x.argumentEventOccurrences
}

// Enumerate original checked runtime events independently of the
// physical lowering. The checked CFG caller explicitly owns the actual
// short-circuit branch and structural rows; same-block callers retain
// precisely the old refusal of nonconstant conditional evaluation.
func typedIRExplicitCheckedArgumentEvents(index *typedIRStaticCallableIndex,arg ast.Expr,allowShortCircuit bool)([]typedIRExplicitArgumentEvent,bool){
 if index==nil||index.base==nil||index.base.source==nil||index.base.source.Info==nil||arg==nil{return nil,false}
 source:=index.base.source
 expected:=[]typedIRExplicitArgumentEvent{}
 // Checked source evaluation postorder. Calls/receives in evaluated
 // children precede their enclosing invocation; independent siblings
 // retain lexical order. Type syntax, nested literal bodies and real
 // checker-folded expressions are not runtime events.
 var visit func(ast.Node,int)bool
 visit=func(node ast.Node,depth int)bool{
  if node==nil{return true}
  if depth>128{return false}
  if _,literal:=node.(*ast.FuncLit);literal{return true}
  if expr,ok:=node.(ast.Expr);ok{
   if tv:=source.Info.Types[expr];tv.Value!=nil||tv.IsType(){return true}
   if binary,ok:=expr.(*ast.BinaryExpr);ok&&(binary.Op==token.LAND||binary.Op==token.LOR){
    if !allowShortCircuit{return false} // only the actual checked CFG route can admit this
   }
  }
  first,good:=true,true
  ast.Inspect(node,func(child ast.Node)bool{
   if child==nil{return false}
   if first{first=false;return true}
   if good{good=visit(child,depth+1)}
   return false
  })
  if !good{return false}
  if expr,ok:=node.(ast.Expr);ok{
   event,exists,valid:=typedIRExplicitExpectedArgumentEvent(index,expr)
   if !valid{return false}
   if exists{expected=append(expected,event)}
  }
  return true
 }
 if !visit(arg,0){return nil,false};return expected,true

}

func(x *typedIRExplicitArgumentFootprint) orderedEffects(arg ast.Expr)bool{
 return x.orderedEffectsFromActualBoundary(arg,false)
}

// Only a separately discovered first physical argument may use
// the position immediately before row zero. The complete producer
// window must still account for every row from zero to its actual end.
// The old receiver/callee-bounded entry point continues to require a
// real prior instruction.
func(x *typedIRExplicitArgumentFootprint) orderedEffectsFromActualBoundary(arg ast.Expr,first bool)bool{
 if arg==nil||x.index==nil||x.index.base==nil||x.index.base.source==nil||x.index.base.source.Info==nil||
    x.index.f==nil||x.after.block!=x.end.block||x.end.block==0||int(x.end.block)>=len(x.index.f.Blocks)||
    x.after.index<0&&(!first||x.after.index!=-1)||x.end.index>=len(x.index.f.Blocks[x.end.block].Instrs)||!x.index.dominates(x.after,x.end){return false}
 index:=x.index
 expected,ok:=typedIRExplicitCheckedArgumentEvents(index,arg,false)
 if !ok||len(expected)!=len(x.events){return false}
 occurrences:=index.explicitArgumentEventOccurrences()
 physical:=map[typedIRStaticCallablePosition]bool{}
 previous:=x.after
 for _,event:=range expected{
  span:=index.p.SpanNode(event.expr)
  positions:=occurrences[span];at,recorded:=x.events[event.expr]
  if len(positions)!=1||!recorded||positions[0]!=at||physical[at]||
     at.block!=x.end.block||!index.dominates(previous,at)||at.index>x.end.index{return false}
  op:=index.f.Blocks[at.block].Instrs[at.index]
  if !x.contains(span)||!event.matches(index,op){return false}
  physical[at]=true;previous=at
 }
 // Conversely, the checked contiguous evaluation window contains
 // exactly the completed physical producer occurrences of this
 // original argument. A dead result is not evidence that its
 // instruction was inert, non-trapping or required by the source.
 // Keep the independent expected event bijection above as well:
 // in-window producer membership alone cannot establish source order.
 if len(x.physicalProducers)!=x.end.index-x.after.index{return false}
 block:=index.f.Blocks[x.end.block]
 for j:=x.after.index+1;j<=x.end.index;j++{
  at:=typedIRStaticCallablePosition{x.end.block,j}
  if !x.physicalProducers[at]||typedIRExplicitArgumentEventOperation(block.Instrs[j].Op)&&!physical[at]{return false}
 }
 return true
}
