package compiler

import (
 "go/ast"
 "go/token"
 "sort"
)

// Physical source occurrences are indexed once on the immutable
// checked frame index. Source ranges below are selected from actual
// source AST ownership, never inferred from the receiver SSA rows.
type typedIRCheckedSourceOccurrence struct{
 pos typedIRStaticCallablePosition
 span IRSpan
 op IROp
 term bool
}

func typedIRCheckedSourceSpanContains(parent,child IRSpan)bool{
 return parent.File!=0&&child.File==parent.File&&child.Start>=parent.Start&&child.End<=parent.End&&child.Start<child.End
}

func(ix *typedIRStaticCallableIndex) checkedSourceOccurrences(span IRSpan)[]typedIRCheckedSourceOccurrence{
 if ix==nil||ix.base==nil||ix.f==nil||span.File==0||span.Start>=span.End{return nil}
 if !ix.sourceChronologyBuilt{
  ix.sourceChronologyBuilt=true
  for _,block:=range ix.f.Blocks[1:]{
   for j,op:=range block.Instrs{
    if op.Span.File!=0&&op.Span.Start<op.Span.End{
     ix.sourceChronology=append(ix.sourceChronology,typedIRCheckedSourceOccurrence{typedIRStaticCallablePosition{block.ID,j},op.Span,op.Op,false})
    }
   }
   term:=block.Term
   if term.Span.File!=0&&term.Span.Start<term.Span.End{
    ix.sourceChronology=append(ix.sourceChronology,typedIRCheckedSourceOccurrence{typedIRStaticCallablePosition{block.ID,len(block.Instrs)},term.Span,IRInvalid,true})
   }
  }
  sort.Slice(ix.sourceChronology,func(a,b int)bool{
   x,y:=ix.sourceChronology[a].span,ix.sourceChronology[b].span
   if x.File!=y.File{return x.File<y.File};return x.Start<y.Start
  })
 }
 rows:=ix.sourceChronology
 begin:=sort.Search(len(rows),func(i int)bool{return rows[i].span.File>span.File||rows[i].span.File==span.File&&rows[i].span.Start>=span.Start})
 end:=sort.Search(len(rows),func(i int)bool{return rows[i].span.File>span.File||rows[i].span.File==span.File&&rows[i].span.Start>=span.End})
 result:=make([]typedIRCheckedSourceOccurrence,0,end-begin)
 for _,row:=range rows[begin:end]{if typedIRCheckedSourceSpanContains(span,row.span){result=append(result,row)}}
 return result
}

// The same independently authenticated frame roots used by the method
// lookup delimit the real AST path to this original selector. A nested
// literal or lifted range body is not a statement of the current frame.
func typedIRCheckedSourceEvaluationPath(ix *typedIRStaticCallableIndex,selected ast.Expr)([]ast.Node,bool){
 if ix==nil||ix.base==nil||ix.bindings==nil||ix.bindings.Graph==nil||selected==nil||!ix.base.frame[selected]{return nil,false}
 var result []ast.Node
 hits:=0;gotoSeen:=false
 var walk func(ast.Node,[]ast.Node,int)
 walk=func(node ast.Node,path []ast.Node,depth int){
  if node==nil||depth>256{return}
  path=append(path,node)
  if node==selected{hits++;result=append([]ast.Node(nil),path...)}
  switch q:=node.(type){
  case *ast.BranchStmt:
   if q.Tok==token.GOTO{gotoSeen=true}
  case *ast.FuncLit:return
  case *ast.RangeStmt:
   if ix.bindings.Graph.RangeClosure(ix.f.Instance,q)!=nil{walk(q.X,path,depth+1);return}
  }
  first:=true
  ast.Inspect(node,func(child ast.Node)bool{
   if child==nil{return false}
   if first{first=false;return true}
   walk(child,path,depth+1);return false
  })
 }
 for _,root:=range ix.base.sourceRoots{walk(root,nil,0)}
 // Lexical sibling sequencing is not an execution proof for arbitrary
 // source goto. No new receiver receipt for that unproved context.
 return result,hits==1&&!gotoSeen
}

// Anchor the checked receiver to its original enclosing evaluation.
// Complete receiver-producer custody alone would accept a whole
// contiguous formation moved earlier than an independent source store
// or call. On sequential checked statement lists, all actual sibling
// rows/terminators are earlier or later source custody; for evaluated
// expression siblings use the independent checked runtime-event
// identities, not lexical byte order of deferred conversions.
func typedIRCheckedSourceEvaluationChronology(ix *typedIRStaticCallableIndex,selected ast.Expr,first,formation typedIRStaticCallablePosition,acyclic bool)bool{
 path,ok:=typedIRCheckedSourceEvaluationPath(ix,selected)
 if !ok||len(path)==0||!ix.dominates(first,formation){return false}
 // When this is the genuinely non-reentered checked expression CFG,
 // a later physical path cannot visit an earlier source sibling. For
 // an ordinary same-block receiver in a surrounding loop, a return to
 // its enclosing statement on a different iteration is not itself a
 // contradictory order. Same-block and actual dominance still bind the
 // original straight-line ordering.
 reaches:=func(from,to IRBlockID)bool{
  if from==to{return true}
  seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{from}
  for len(todo)>0{
   id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
   if id==to{return true}
   if seen[id]||id==0||int(id)>=len(ix.f.Blocks){continue};seen[id]=true
   todo=append(todo,ix.f.Blocks[id].Term.Targets...)
  }
  return false
 }
 position:=func(at typedIRStaticCallablePosition,earlier bool)bool{
  if !ix.reachable[at.block]{return true}
  if earlier{
   if at.block==first.block{return at.index<first.index}
   return !ix.dominates(first,at)&&(!acyclic||!reaches(first.block,at.block))
  }
  if at.block==formation.block{return at.index>formation.index}
  return !ix.dominates(at,formation)&&(!acyclic||!reaches(at.block,formation.block))
 }
 statement:=func(node ast.Stmt,earlier bool)bool{
  if node==nil{return true}
  span:=ix.p.SpanNode(node)
  if span.File==0||span.File!=ix.base.sourceFile{return false}
  rows:=ix.checkedSourceOccurrences(span)
  for _,row:=range rows{if !position(row.pos,earlier){return false}}
  // The actual ordinary lowering emits one source-assignment store
  // for each nonblank LHS, at the checked whole statement span. This
  // independent anchor cannot disappear simply because the receiver
  // producer has moved intact or carries the desired source span.
  if assignment,ok:=node.(*ast.AssignStmt);ok{
   expected:=0
   for _,lhs:=range assignment.Lhs{
    if id,ok:=ast.Unparen(lhs).(*ast.Ident);ok&&id.Name=="_"{continue}
    expected++
   }
   stores:=0
   for _,row:=range rows{if !row.term&&row.op==IRStore&&row.span==span{stores++}}
   if stores!=expected{return false}
  }
  return true
 }
 statements:=func(list []ast.Stmt,child ast.Node)bool{
  at:=-1
  for j,node:=range list{if node==child{if at!=-1{return false};at=j}}
  if at==-1{return true}
  for j,node:=range list{if j!=at&&!statement(node,j<at){return false}}
  return true
 }
 expression:=func(expr ast.Expr,earlier bool)bool{
  if expr==nil{return true}
  events,ok:=typedIRExplicitCheckedArgumentEvents(ix,expr,true)
  if !ok{return false}
  occurrences:=ix.explicitArgumentEventOccurrences()
  for _,event:=range events{
   rows:=occurrences[ix.p.SpanNode(event.expr)]
   if len(rows)!=1{return false}
   at:=rows[0]
   if !event.matches(ix,ix.f.Blocks[at.block].Instrs[at.index])||!position(at,earlier){return false}
  }
  return true
 }
 expressions:=func(list []ast.Expr,child ast.Node)bool{
  at:=-1
  for j,node:=range list{if node==child{if at!=-1{return false};at=j}}
  if at==-1{return true}
  for j,node:=range list{if j!=at&&!expression(node,j<at){return false}}
  return true
 }
 // Synthetic initializer roots have the actual checked Go InitOrder,
 // not file lexical order. Compare all represented earlier/later
 // initializer source occurrences, across source files, independently
 // of the sampled receiver window. A lifted range body has its own
 // actual lexical root (other range operands are synthetic custody).
 if ix.f.InitOwner{
  rootIndex:=-1
  for j,root:=range ix.base.sourceRoots{if root==path[0]{if rootIndex!=-1{return false};rootIndex=j}}
  if rootIndex<0{return false}
  for j,root:=range ix.base.sourceRoots{if j!=rootIndex{
   for _,row:=range ix.checkedSourceOccurrences(ix.p.SpanNode(root)){if !position(row.pos,j<rootIndex){return false}}
  }}
 }else if len(ix.base.sourceRoots)>1&&path[0]!=ix.f.Body{return false}
 for k:=1;k<len(path);k++{
  parent,child:=path[k-1],path[k]
  switch q:=parent.(type){
  case *ast.BlockStmt:
   // Switch/select clause lists are alternatives, not sequential
   // sibling statements. Each actual selected clause body has its
   // own independent lexical statement list below.
   switch child.(type){case *ast.CaseClause,*ast.CommClause:default:if !statements(q.List,child){return false}}
  case *ast.CaseClause:if !statements(q.Body,child){return false}
  case *ast.CommClause:
   if !statements(q.Body,child){return false}
   if child!=q.Comm&&!statement(q.Comm,true){return false}
  case *ast.CallExpr:
   operands:=append([]ast.Expr{q.Fun},q.Args...)
   if !expressions(operands,child){return false}
  case *ast.BinaryExpr:
   if !expressions([]ast.Expr{q.X,q.Y},child){return false}
  case *ast.IndexExpr:
   if !expressions([]ast.Expr{q.X,q.Index},child){return false}
  case *ast.SliceExpr:
   if !expressions([]ast.Expr{q.X,q.Low,q.High,q.Max},child){return false}
  case *ast.CompositeLit:
   if !expressions(q.Elts,child){return false}
  case *ast.KeyValueExpr:
   if !expressions([]ast.Expr{q.Key,q.Value},child){return false}
  case *ast.ReturnStmt:
   if !expressions(q.Results,child){return false}
  case *ast.ValueSpec:
   if !expressions(q.Values,child){return false}
  case *ast.AssignStmt:
   // The actual lowerer stages left-side place operands, then
   // evaluates source right sides, then performs assignment stores.
   // Compare their checked runtime events, not delayed writes.
   operands:=append(append([]ast.Expr(nil),q.Lhs...),q.Rhs...)
   if !expressions(operands,child){return false}
  case *ast.SendStmt:
   if !expressions([]ast.Expr{q.Chan,q.Value},child){return false}
  case *ast.IfStmt:
   if child!=q.Init&&!statement(q.Init,true){return false}
   if (child==q.Body||child==q.Else)&&!expression(q.Cond,true){return false}
  case *ast.ForStmt:
   if child!=q.Init&&!statement(q.Init,true){return false}
   if (child==q.Body||child==q.Post)&&!expression(q.Cond,true){return false}
  case *ast.RangeStmt:
   if child==q.Body&&!expression(q.X,true){return false}
  case *ast.SwitchStmt:
   if child!=q.Init&&!statement(q.Init,true){return false}
   if child==q.Body&&!expression(q.Tag,true){return false}
  }
 }
 return true
}
