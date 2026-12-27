package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Own a named transfer by its checked Go label object, exact enclosing
// source loops and original physical jump. This is an intentionally
// bounded ancestor scope, not an alternate lowering of Go labels.
type typedIRReadableNamedJump struct{
 branch *ast.BranchStmt
 label *types.Label
 source,targetSource *ast.ForStmt
 from,child,ancestor,target IRBlockID
 kind typedIRReadableRegionEventKind
}

func typedIRReadableNamedForestSources(p *IRProgram,fn *IRFunction,q *typedIRReadableCFG,dom *typedIRReadableAncestors)map[IRBlockID]typedIRReadableNamedJump{
 if p==nil||fn==nil||q==nil||dom==nil||fn.Body==nil||fn.Decl==nil||fn.Decl.Body!=fn.Body||
  fn.Symbol==0||p.Function(fn.Symbol)!=fn||!typedIRReadableActualEdges(fn,q){return nil}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{return nil}
 info:=pkg.Info
 labels:=make(map[*types.Label]*ast.ForStmt)
 parents:=make(map[*ast.ForStmt]*ast.ForStmt)
 containing:=make(map[*ast.BranchStmt]*ast.ForStmt)
 var branches []*ast.BranchStmt
 var stack []ast.Node
 var loops []*ast.ForStmt
 unsupported:=false
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if n==nil{
   old:=stack[len(stack)-1];stack=stack[:len(stack)-1]
   if _,ok:=old.(*ast.ForStmt);ok{loops=loops[:len(loops)-1]}
   return true
  }
  if _,ok:=n.(*ast.FuncLit);ok{unsupported=true;return false}
  var current *ast.ForStmt
  if len(loops)!=0{current=loops[len(loops)-1]}
  switch x:=n.(type){
  case *ast.ForStmt:
   parents[x]=current
   loops=append(loops,x)
  case *ast.LabeledStmt:
   label,ok:=info.Defs[x.Label].(*types.Label)
   target,isFor:=x.Stmt.(*ast.ForStmt)
   if !ok||label==nil||label.Pos()!=x.Label.Pos()||!isFor||labels[label]!=nil{unsupported=true}else{labels[label]=target}
  case *ast.BranchStmt:
   if x.Label!=nil{branches=append(branches,x);containing[x]=current}
  case *ast.RangeStmt,*ast.SwitchStmt,*ast.TypeSwitchStmt,*ast.SelectStmt:
   unsupported=true
  }
  stack=append(stack,n)
  return true
 })
 out:=make(map[IRBlockID]typedIRReadableNamedJump)
 if len(branches)==0{return out}
 if unsupported{return nil}
 // Index exact checked physical source spans once; duplicate matching
 // rows cannot be silently selected by block order.
 headers:=make(map[IRSpan][]IRBlockID)
 jumps:=make(map[IRSpan][]IRBlockID)
 for _,block:=range fn.Blocks[1:]{
  switch block.Term.Kind{
  case IRBranch:headers[block.Term.Span]=append(headers[block.Term.Span],block.ID)
  case IRJump:jumps[block.Term.Span]=append(jumps[block.Term.Span],block.ID)
  }
 }
 header:=func(loop *ast.ForStmt)IRBlockID{
  if loop==nil||loop.Cond==nil{return 0}
  span:=p.Span(fn.File,loop)
  ids:=headers[span]
  if span.File!=fn.File||span.End<=span.Start||len(ids)!=1{return 0}
  id:=ids[0]
  if len(q.successors[id])!=2{return 0}
  return id
 }
 posts:=make(map[IRBlockID]IRBlockID)
 for _,branch:=range branches{
  if branch.Tok!=token.BREAK&&branch.Tok!=token.CONTINUE{return nil}
  label,ok:=info.Uses[branch.Label].(*types.Label)
  if !ok||label==nil{return nil}
  targetSource:=labels[label]
  source:=containing[branch]
  // Only immediate lexical child to top-level labeled ancestor.
  // Deeper, same-loop or other structured labels retain dispatcher.
  if source==nil||targetSource==nil||parents[source]!=targetSource||parents[targetSource]!=nil||
   branch.Pos()<=source.Body.Pos()||branch.End()>source.Body.End(){return nil}
  child,ancestor:=header(source),header(targetSource)
  if child==0||ancestor==0||child==ancestor{return nil}
  span:=p.Span(fn.File,branch)
  ids:=jumps[span]
  if span.File!=fn.File||span.End<=span.Start||len(ids)!=1{return nil}
  from:=ids[0]
  if len(q.successors[from])!=1||dom.lca(child,from)!=child||dom.lca(ancestor,child)!=ancestor{return nil}
  target:=q.successors[from][0]
  row:=typedIRReadableNamedJump{branch:branch,label:label,source:source,targetSource:targetSource,from:from,child:child,ancestor:ancestor,target:target}
  if branch.Tok==token.BREAK{
   if target!=q.successors[ancestor][1]{return nil}
   row.kind=typedIRReadableRegionBreak
  }else{
   latch:=posts[ancestor]
   if latch==0{
    for _,pred:=range q.predecessors[ancestor]{
     if dom.lca(ancestor,pred)!=ancestor{continue}
     if latch!=0||pred==ancestor||fn.Blocks[pred].Term.Kind!=IRJump||
      fn.Blocks[pred].Term.Span!=p.Span(fn.File,targetSource)||
      len(q.successors[pred])!=1||q.successors[pred][0]!=ancestor{return nil}
     latch=pred
    }
    if latch==0{return nil}
    posts[ancestor]=latch
   }
   if target!=latch{return nil}
   row.kind=typedIRReadableRegionBodyExit
  }
  if _,exists:=out[from];exists{return nil}
  out[from]=row
 }
 return out
}

// Independent final lexical action receipt. All named action labels
// must refer to the actually active immediate ancestor scope; a
// continue escapes its ancestor body, not the ancestor loop/post.
func typedIRReadableVerifyNamedForestEvents(plan *typedIRReadableRegionPlan,named map[IRBlockID]typedIRReadableNamedJump)bool{
 if plan==nil||named==nil{return false}
 if len(named)==0{return true}
 type frame struct{header,label IRBlockID;body bool}
 var stack []frame
 seen:=make(map[IRBlockID]bool)
 for _,event:=range plan.events{
  switch event.kind{
  case typedIRReadableRegionLoop:
   stack=append(stack,frame{header:event.block,label:event.label})
  case typedIRReadableRegionLoopEnd:
   if len(stack)==0||stack[len(stack)-1].header!=event.block||stack[len(stack)-1].body{return false}
   stack=stack[:len(stack)-1]
  case typedIRReadableRegionBody:
   if len(stack)==0||stack[len(stack)-1].header!=event.block||stack[len(stack)-1].body{return false}
   stack[len(stack)-1].body=true
  case typedIRReadableRegionBodyEnd:
   if len(stack)==0||stack[len(stack)-1].header!=event.block||!stack[len(stack)-1].body{return false}
   stack[len(stack)-1].body=false
  case typedIRReadableRegionBreak,typedIRReadableRegionBodyExit:
   row,ok:=named[event.block]
   if !ok{continue}
   if seen[event.block]||len(stack)!=2||stack[1].header!=row.child||stack[0].header!=row.ancestor||
    stack[0].label!=row.ancestor||event.kind!=row.kind||event.target!=row.target||event.edge!=0||
    event.label!=row.ancestor||row.kind==typedIRReadableRegionBodyExit&&!stack[0].body{return false}
   seen[event.block]=true
  }
 }
 return len(stack)==0&&len(seen)==len(named)
}
