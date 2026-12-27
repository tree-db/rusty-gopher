package compiler

import (
 "bytes"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

const readableForestSource=`package main
func nestedLocal(n int)int{
 sum:=0
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{
   if j==1{continue}
   if j==3{break}
   sum+=i+j
  }
  sum+=10
 }
 return sum
}
func siblings(n int)int{
 sum:=0
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{sum+=j}
  sum+=i
  for k:=n;k>0;k--{if k==2{continue};sum+=i+k}
  sum+=1
 }
 return sum
}
func cross(n int)int{
 sum:=0
 outer:
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{if j==1{continue outer};if j==2{break outer};sum+=j}
  sum+=10
 }
 return sum
}
func innerReturn(n int)int{
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{if j==2{return j}}
  n--
 }
 return n
}
func main(){println(nestedLocal(5),siblings(3),cross(3),innerReturn(3))}
`

func TestTypedIRReadableNestedForestActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableForestSource,profile.locals,profile.modules)
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("nested presentation changed source manifest")}
 }
 for _,row:=range []struct{name string;loops int}{{"nestedLocal",2},{"siblings",3},{"cross",2}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatalf("actual nested forest not admitted: %s blocks=%+v",row.name,fn.Blocks)}
  blocks,opens,depth,maxDepth:=0,0,0,0
  var stack []IRBlockID
  for _,event:=range plan.events{
   switch event.kind{
   case typedIRReadableRegionBlock:blocks++
   case typedIRReadableRegionLoop:
    stack=append(stack,event.block);depth++;opens++
    if depth>maxDepth{maxDepth=depth}
   case typedIRReadableRegionLoopEnd:
    if depth==0||stack[depth-1]!=event.block{t.Fatal("different nested loop stack")}
    stack=stack[:depth-1];depth--
   case typedIRReadableRegionContinue:
    if depth==0||event.target!=stack[depth-1]{t.Fatal("continue crossed actual nesting")}
   case typedIRReadableRegionBreak:
    if depth==0{t.Fatal("break outside actual nesting")}
   }
  }
  if blocks!=len(fn.Blocks)-1||opens!=row.loops||depth!=0||maxDepth!=2{t.Fatal("different physical nested control census",row.name,blocks,opens,maxDepth)}
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||strings.Count(combined,"loop {")!=row.loops||readableLocalRawControl(combined){t.Fatal("different actual nested emission",row.name,combined)}
  for _,ordinary:=range programs[:3]{
   if raw:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,row.name));!strings.Contains(raw,"match pc {"){t.Fatal("separate profile changed nested fallback",row.name)}
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],row.name))
  want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
  if combined!=want{t.Fatalf("nested body differs beyond checked region and declaration placement: %s\nwant %s",combined,want)}
 }
 for _,name:=range []string{"innerReturn"}{
  fn:=readableStraightActualFunction(t,p,name)
  if typedIRReadableRegions(p,fn,owners[3])!=nil||!strings.Contains(readableStraightFunctionText(t,p,fn),"match pc {"){t.Fatal("unsupported child return admitted",name)}
 }
 fn:=readableStraightActualFunction(t,p,"nestedLocal")
 plan:=typedIRReadableRegions(p,fn,owners[3])
 var sourceContinue,sourceBreak IRBlockID
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  stmt,ok:=n.(*ast.BranchStmt)
  if !ok{return true}
  for _,block:=range fn.Blocks[1:]{
   if block.Term.Kind!=IRJump||block.Term.Span!=p.Span(fn.File,stmt){continue}
   switch stmt.Tok{case token.CONTINUE:sourceContinue=block.ID;case token.BREAK:sourceBreak=block.ID}
  }
  return true
 })
 if sourceContinue==0||sourceBreak==0{t.Fatal("missing actual inner branch jumps")}
 postID:=fn.Blocks[sourceContinue].Term.Targets[0]
 breakTarget:=fn.Blocks[sourceBreak].Term.Targets[0]
 var stack []IRBlockID
 postSeen,continueSeen,breakSeen:=false,false,false
 for index,event:=range plan.events{
  switch event.kind{
  case typedIRReadableRegionLoop:stack=append(stack,event.block)
  case typedIRReadableRegionLoopEnd:stack=stack[:len(stack)-1]
  case typedIRReadableRegionBlock:
   if event.block==postID{
    if len(stack)!=2||len(fn.Blocks[postID].Instrs)==0{t.Fatal("inner post escaped its checked scope")}
    postSeen=true
   }
  case typedIRReadableRegionContinue:
   if event.block==sourceContinue{t.Fatal("source continue skipped inner post")}
   if event.block==postID{
    if len(stack)!=2||index==0||plan.events[index-1].kind!=typedIRReadableRegionBlock||plan.events[index-1].block!=postID||event.target!=stack[1]{t.Fatal("different inner post/continue chronology")}
    continueSeen=true
   }
  case typedIRReadableRegionBreak:
   if event.block==sourceBreak{
    if len(stack)!=2||event.target!=breakTarget||event.target==postID{t.Fatal("inner break ran post or escaped outer loop")}
    breakSeen=true
   }
  }
 }
 if !postSeen||!continueSeen||!breakSeen{t.Fatal("missing checked inner post/continue/break events")}
}

func TestTypedIRReadableNestedForestProjectionControls(t *testing.T){
 p,_:=readableStraightActualOutput(t,readableForestSource,true,true)
 fn:=readableStraightActualFunction(t,p,"nestedLocal")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{t.Fatal("missing actual cyclic CFG")}
 rpo:=typedIRReadableRPO(q,fn.Entry)
 dom:=typedIRReadableCyclicDominators(q,rpo)
 post:=typedIRReadableCyclicPostdominators(q)
 roots,groups:=typedIRReadableSCCs(q,rpo)
 outer,owner:=typedIRReadableDiscoverLoops(q,dom,post,fn.Entry,roots,groups)
 budget,ok:=typedIRReadableGraphWorkBudget(q)
 if !ok{t.Fatal("missing graph work budget")}
 exhausted:=uint64(0)
 if typedIRReadableNaturalForest(fn,q,dom,post,groups,outer,owner,typedIRReadableNamedForestSources(p,fn,q,dom),&exhausted)!=nil{t.Fatal("exhausted forest work admitted")}
 f:=typedIRReadableNaturalForest(fn,q,dom,post,groups,outer,owner,typedIRReadableNamedForestSources(p,fn,q,dom),&budget)
 if f==nil||len(f.roots)!=1||len(f.order)!=2{t.Fatal("different actual nested natural membership")}
 for _,h:=range f.order{
  loop:=f.loops[h]
  loop.projection=typedIRReadableProjectForest(fn,q,f,h,&budget)
  if loop.projection==nil{t.Fatal("missing actual child projection")}
  g:=loop.projection.graph
  loop.plan=typedIRReadableBuildRegionGraph(g,typedIRReadableAncestorTree(g.cfg,true))
  if loop.plan==nil{t.Fatal("missing actual child events")}
 }
 op:=typedIRReadableProjectForest(fn,q,f,0,&budget)
 if op==nil{t.Fatal("missing actual outer projection")}
 plan:=typedIRReadableBuildRegionGraph(op.graph,typedIRReadableAncestorTree(op.graph.cfg,true))
 verify:=func()bool{
  fresh,ok:=typedIRReadableGraphWorkBudget(q)
  return ok&&typedIRReadableVerifyForest(p,fn,q,dom,f,op,plan,&fresh)
 }
 if !verify(){t.Fatal("actual ordinary projection failed custody")}
 child:=f.loops[f.order[0]]
 parent:=f.loops[child.parent]
 expanded:=parent.projection.physical[child.header]
 node:=&parent.projection.graph.nodes[expanded]
 saved:=node.expanded[0]
 node.expanded[0].block=parent.header
 if verify(){t.Fatal("forged child expansion owner admitted")}
 node.expanded[0]=saved
 var action *typedIRReadableRegionNode
 for i:=range child.projection.graph.nodes{
  n:=&child.projection.graph.nodes[i]
  if n.event.kind==typedIRReadableRegionContinue{action=n;break}
 }
 if action==nil{t.Fatal("missing actual inner backedge action")}
 saved=action.event
 action.event.edge++
 if verify(){t.Fatal("forged original edge ordinal admitted")}
 action.event=saved
 if !verify(){t.Fatal("restored actual nested projection rejected")}
}
