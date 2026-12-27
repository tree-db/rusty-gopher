package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// The footprint establishes actual producer dependencies and the
// previous argument boundary. This separate checked source event
// roster establishes lexical order *inside* that same argument.
// Independent call/receive producers can otherwise be exchanged
// while retaining all value IDs, spans and dependency dominance.
func(x *typedIRExplicitArgumentFootprint) recordEffect(op IRInstr,at typedIRStaticCallablePosition)bool{
 builtin:=""
 switch op.Op{
 case IRCall,IRCallInterface,IRChanRecv:
 case IRLen:builtin="len"
 case IRCap:builtin="cap"
 case IRMake:builtin="make"
 case IRNew:builtin="new"
 case IRAppend:builtin="append"
 case IRCopy:builtin="copy"
 default:return true
 }
 if x==nil||x.index==nil||x.index.base==nil{return false}
 index:=x.index;source:=index.base.source
 if source==nil||source.Info==nil{return false}
 event,owner,_,ok:=index.base.sourceLookup(op.Span,func(expr ast.Expr)bool{
  // A checker-folded source expression is not a runtime call event.
  if source.Info.TypeOf(expr)==nil||source.Info.Types[expr].Value!=nil{return false}
  if op.Op==IRChanRecv{
   unary,ok:=expr.(*ast.UnaryExpr)
   return ok&&unary.Op==token.ARROW
  }
  call,ok:=expr.(*ast.CallExpr)
  if !ok||source.Info.Types[call.Fun].IsType(){return false}
  if builtin!=""{
   id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
   return ok&&source.Info.Uses[id]==types.Universe.Lookup(builtin)&&op.Symbol!=0&&int(op.Symbol)<len(index.p.Symbols)&&
    index.p.Symbols[op.Symbol].Object==types.Universe.Lookup(builtin)
  }
  // The independent ordinary effect/target proof still owns call
  // admission. Here rejoin its actual checked semantic invocation.
  return source.Info.TypeOf(call.Fun)!=nil
 })
 if !ok||owner!=source||event==nil{return false}
 if x.events==nil{x.events=map[ast.Expr]typedIRStaticCallablePosition{}}
 if old,seen:=x.events[event];seen{return old==at} // one producer can supply several result IDs
 x.events[event]=at;return true
}

func(x *typedIRExplicitArgumentFootprint) orderedEffects(arg ast.Expr)bool{
 if len(x.events)==0{return true}
 if arg==nil||x.index==nil||x.index.base==nil||x.index.base.source==nil||x.index.base.source.Info==nil{return false}
 source:=x.index.base.source;seen:=map[ast.Expr]bool{}
 var previous typedIRStaticCallablePosition
 // Evaluation postorder of the actual source tree: a callee/receiver
 // and its argument expressions precede that call, while independent
 // siblings are visited in original lexical order. Do not walk a
 // nested function literal's body or checker-folded expression.
 var visit func(ast.Node,int)bool
 visit=func(node ast.Node,depth int)bool{
  if node==nil{return true}
  if depth>128{return false}
  if _,literal:=node.(*ast.FuncLit);literal{return true}
  if expr,ok:=node.(ast.Expr);ok&&source.Info.Types[expr].Value!=nil{return true}
  first,good:=true,true
  ast.Inspect(node,func(child ast.Node)bool{
   if child==nil{return false}
   if first{first=false;return true}
   if good{good=visit(child,depth+1)}
   return false
  })
  if !good{return false}
  if expr,ok:=node.(ast.Expr);ok{
   if at,recorded:=x.events[expr];recorded{
    if seen[expr]||previous.block!=0&&!x.index.dominates(previous,at){return false}
    seen[expr]=true;previous=at
   }
  }
  return true
 }
 return visit(arg,0)&&len(seen)==len(x.events)
}
