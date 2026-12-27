package compiler

import (
 "bytes"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

const readableLoopsSource=`package main
func count(n int)int{
 sum:=0
 for i:=0;i<n;i++{
  if i==2{continue}
  if i==5{break}
  sum+=i
 }
 return sum
}
func while(n int)int{
 sum:=n
 for n>0{sum+=n;n--}
 return sum
}
func disjoint(n int)int{
 sum:=0
 for i:=0;i<n;i++{sum+=i}
 for j:=n;j>0;j--{sum+=j}
 return sum
}
func nested(n int)int{
 sum:=0
 outer:
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{
   if i==1{continue outer}
   if j==2{break outer}
   sum+=i+j
  }
 }
 return sum
}
func multiExit(n int)int{
 for n>0{if n==2{return n};n--}
 return n+1
}
func outsideEntry(n int)int{
 sum:=0
 if n<0{goto corridor}
 for n>0{if n==2{goto corridor};n--}
 goto done
 corridor:
 sum+=n
 done:
 return sum
}
func corridorCycle(n int)int{
 sum:=0
 for n>0{if n==2{goto corridor};n--}
 goto done
 corridor:
 for n>0{sum+=n;n--}
 done:
 return sum
}
func main(){println(count(7),while(3),disjoint(4),nested(3),multiExit(4),outsideEntry(2),corridorCycle(2))}
`

func TestTypedIRReadableNaturalLoopActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableLoopsSource,profile.locals,profile.modules)
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){
   t.Fatal("natural loop presentation changed checked source manifest")
  }
 }
 for _,row:=range []struct{name string;loops,continues,breaks int}{{"count",1,1,2},{"while",1,1,1},{"disjoint",2,2,2}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatalf("actual natural loop not admitted: %s blocks=%+v",row.name,fn.Blocks)}
  blocks,opens,ends,continues,breaks:=0,0,0,0,0
  for _,event:=range plan.events{
   switch event.kind{
   case typedIRReadableRegionBlock:blocks++
   case typedIRReadableRegionLoop:opens++
   case typedIRReadableRegionLoopEnd:ends++
   case typedIRReadableRegionContinue:continues++
   case typedIRReadableRegionBreak:breaks++
   }
  }
  if blocks!=len(fn.Blocks)-1||opens!=row.loops||ends!=opens||continues!=row.continues||breaks!=row.breaks{
   t.Fatal("different actual loop/control census",row.name,blocks,opens,ends,continues,breaks)
  }
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||strings.Count(combined,"loop {")!=row.loops||
   strings.Count(combined,"continue;")!=row.continues||strings.Count(combined,"break;")!=row.breaks||readableLocalRawControl(combined){
   t.Fatalf("different actual natural loop emission %s: %s",row.name,combined)
  }
  for _,ordinary:=range programs[:3]{
   if body:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,row.name));!strings.Contains(body,"match pc {"){
    t.Fatal("default or separate profile changed loop dispatcher",row.name)
   }
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],row.name))
  if want:=readableRegionsExpected(t,local,fn,plan);combined!=want{
   t.Fatalf("actual loop body differs beyond proved control events: %s\nwant: %s",combined,want)
  }
 }
 for _,name:=range []string{"nested","multiExit","outsideEntry","corridorCycle","main"}{
  fn:=readableStraightActualFunction(t,p,name)
  if typedIRReadableRegions(p,fn,owners[3])!=nil{t.Fatal("unsupported nested/multi-exit or effectful region admitted",name)}
  if body:=readableStraightFunctionText(t,p,fn);!strings.Contains(body,"match pc {"){t.Fatal("unsupported actual loop lost dispatcher",name)}
 }
 // The exact Go continue target is the real post block, not a Rust
 // continue action. Only the checked post→header edge emits continue.
 // The source break owns an exit action that bypasses that post.
 fn:=readableStraightActualFunction(t,p,"count")
 plan:=typedIRReadableRegions(p,fn,owners[3])
 if plan==nil{t.Fatal("missing counted loop proof")}
 var sourceContinue,sourceBreak IRBlockID
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  stmt,ok:=n.(*ast.BranchStmt)
  if !ok{return true}
  for _,block:=range fn.Blocks[1:]{
   if block.Term.Kind!=IRJump||block.Term.Span!=p.Span(fn.File,stmt){continue}
   switch stmt.Tok{
   case token.CONTINUE:sourceContinue=block.ID
   case token.BREAK:sourceBreak=block.ID
   }
  }
  return true
 })
 if sourceContinue==0||sourceBreak==0{t.Fatal("missing actual checked source continue/break edge")}
 postID:=fn.Blocks[sourceContinue].Term.Targets[0]
 breakTarget:=fn.Blocks[sourceBreak].Term.Targets[0]
 var header IRBlockID
 postEvent,continueEvent,breakEvent:=-1,-1,-1
 for index,event:=range plan.events{
  if event.kind==typedIRReadableRegionLoop{header=event.block}
  if event.kind==typedIRReadableRegionBlock&&event.block==postID{postEvent=index}
  if event.kind==typedIRReadableRegionContinue{
   if event.block==sourceContinue||event.block!=postID||event.target!=header{t.Fatal("actual source continue skipped its checked post")}
   continueEvent=index
  }
  if event.kind==typedIRReadableRegionBreak&&event.block==sourceBreak{
   if event.target!=breakTarget||event.target==postID{t.Fatal("actual source break ran the loop post")}
   breakEvent=index
  }
 }
 if postEvent<0||continueEvent!=postEvent+1||breakEvent<0||header==0||len(fn.Blocks[postID].Instrs)==0{
  t.Fatal("missing actual post-before-continue or direct break region event",postEvent,continueEvent,breakEvent)
 }
}

func TestTypedIRReadableNaturalLoopProjectionControls(t *testing.T){
 p,owner:=readableStraightActualOutput(t,readableLoopsSource,true,true)
 fn:=readableStraightActualFunction(t,p,"count")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil||typedIRReadableTopological(q,fn.Entry){t.Fatal("actual counted loop should be reachable cyclic graph")}
 rpo:=typedIRReadableRPO(q,fn.Entry)
 dom:=typedIRReadableCyclicDominators(q,rpo)
 if dom==nil{t.Fatal("missing actual cyclic dominance")}
 originalOwner,groups:=typedIRReadableSCCs(q,rpo)
 actualPost:=typedIRReadableCyclicPostdominators(q)
 loops,components:=typedIRReadableDiscoverLoops(q,dom,actualPost,fn.Entry,originalOwner,groups)
 if loops==nil{t.Fatal("missing actual natural loop ownership")}
 var loop *typedIRReadableLoop
 for _,item:=range loops{if item!=nil{if loop!=nil{t.Fatal("different actual counted loop count")};loop=item}}
 if loop==nil{t.Fatal("missing actual counted SCC")}
 // The real explicit break owns a physical jump block outside the
 // cyclic SCC but inside the proven effective-exit corridor.
 var sourceBreak,sourceContinue IRBlockID
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  stmt,ok:=n.(*ast.BranchStmt)
  if ok{
   for _,block:=range fn.Blocks[1:]{
    if block.Term.Kind!=IRJump||block.Term.Span!=p.Span(fn.File,stmt){continue}
    switch stmt.Tok{
    case token.BREAK:sourceBreak=block.ID
    case token.CONTINUE:sourceContinue=block.ID
    }
   }
  }
  return true
 })
 if sourceBreak==0||originalOwner[sourceBreak]==loop.component||components[sourceBreak]!=loop.component||
  fn.Blocks[sourceBreak].Term.Targets[0]!=loop.exit{t.Fatal("actual physical break corridor was not authenticated")}
 loop.projection=typedIRReadableCutLoop(fn,q,components,loop)
 if loop.projection==nil{t.Fatal("missing actual cut loop DAG")}
 graph:=loop.projection.graph
 post:=typedIRReadableAncestorTree(graph.cfg,true)
 if post==nil{t.Fatal("missing actual loop body postdominance")}
 // The source continue arm bypasses the other arm's break decision
 // but both continuing paths share the actual post block. Strict
 // all-terminal postdominance cannot represent this once.
 if sourceContinue==0||len(q.predecessors[sourceContinue])!=1{t.Fatal("missing actual checked continue arm")}
 continueBranch:=q.predecessors[sourceContinue][0]
 postID:=fn.Blocks[sourceContinue].Term.Targets[0]
 strictGraph:=*graph
 strictGraph.cutBody=false
 if typedIRReadableBuildRegionGraph(&strictGraph,post)!=nil{t.Fatal("expected strict all-terminal shared-post conflict")}
 policy:=typedIRReadableRegionJoinPolicy(graph,post)
 if policy==nil||policy.join(loop.projection.physical[continueBranch],graph.cfg.exit)!=loop.projection.physical[postID]{
  t.Fatal("actual continuing-path postdominator did not identify unique real post")
 }
 loop.plan=typedIRReadableBuildRegionGraph(graph,post)
 if !typedIRReadableValidateRegionGraph(graph,post,loop.plan){t.Fatal("missing actual validated loop body events")}
 outer:=typedIRReadableContractLoops(fn,q,components,loops)
 if outer==nil||!typedIRReadableVerifyLoopProjections(fn,q,components,loops,outer){t.Fatal("missing actual loop projection custody")}
 var action IRBlockID
 for id,node:=range graph.nodes{
  if node.event.kind==typedIRReadableRegionBreak{action=IRBlockID(id);break}
 }
 if action==0{t.Fatal("missing actual exit action")}
 original:=graph.nodes[action].event
 graph.nodes[action].event.target=loop.header
 if typedIRReadableVerifyLoopProjections(fn,q,components,loops,outer){t.Fatal("forged action target admitted")}
 graph.nodes[action].event=original
 graph.nodes[action].event.edge++
 if typedIRReadableVerifyLoopProjections(fn,q,components,loops,outer){t.Fatal("forged action ordinal admitted")}
 graph.nodes[action].event=original
 graph.nodes[action].event.kind=typedIRReadableRegionContinue
 if typedIRReadableVerifyLoopProjections(fn,q,components,loops,outer){t.Fatal("forged terminal escape class admitted")}
 graph.nodes[action].event=original
 if !typedIRReadableVerifyLoopProjections(fn,q,components,loops,outer){t.Fatal("restored actual projection refused")}
 // An actual body-only result does not dominate the exit on the
 // zero-iteration path. Corrupt only that return use.
 var value IRValueID
 for _,id:=range loop.members{
  if id==loop.header{continue}
  for _,op:=range fn.Blocks[id].Instrs{if len(op.Results)!=0{value=op.Results[0];break}}
  if value!=0{break}
 }
 if value==0||fn.Blocks[loop.exit].Term.Kind!=IRReturn{t.Fatal("different actual loop exit/body use")}
 before:=fn.Blocks[loop.exit].Term.Inputs
 fn.Blocks[loop.exit].Term.Inputs=[]IRValueID{value}
 if typedIRReadableRegions(p,fn,owner)!=nil{t.Fatal("non-dominating loop-only SSA value admitted at exit")}
 fn.Blocks[loop.exit].Term.Inputs=before
 if typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("restored actual natural loop refused")}
}

// Actual checked graphs with a common continuation do not grant
// ownership of a corridor that has a foreign entry or another cycle.
func TestTypedIRReadableNaturalLoopCorridorControls(t *testing.T){
 p,owner:=readableStraightActualOutput(t,readableLoopsSource,true,true)
 for _,name:=range []string{"outsideEntry","corridorCycle","multiExit"}{
  fn:=readableStraightActualFunction(t,p,name)
  q:=typedIRReadablePhysicalGraph(p,fn)
  if q==nil{t.Fatal("missing actual reachable corridor graph",name)}
  rpo:=typedIRReadableRPO(q,fn.Entry)
  dom:=typedIRReadableCyclicDominators(q,rpo)
  post:=typedIRReadableCyclicPostdominators(q)
  if dom==nil||post==nil{t.Fatal("missing actual corridor dominance",name)}
  components,groups:=typedIRReadableSCCs(q,rpo)
  if loops,_:=typedIRReadableDiscoverLoops(q,dom,post,fn.Entry,components,groups);loops!=nil{
   t.Fatal("foreign-entry/cyclic/multiple-return exit corridor admitted",name)
  }
  if typedIRReadableRegions(p,fn,owner)!=nil{t.Fatal("unsupported actual corridor structured",name)}
 }
}

// Actual forward and reverse CFG dominance share the same finite work
// counter across solving and the final fixed-point verification.
func TestTypedIRReadableNaturalLoopDominanceBudget(t *testing.T){
 p,_:=readableStraightActualOutput(t,readableLoopsSource,true,true)
 fn:=readableStraightActualFunction(t,p,"count")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{t.Fatal("missing actual counted loop graph")}
 reverse:=&typedIRReadableCFG{successors:q.predecessors,predecessors:q.successors}
 for _,row:=range []struct{graph *typedIRReadableCFG;entry IRBlockID}{{q,fn.Entry},{reverse,q.exit}}{
  rpo:=typedIRReadableRPO(row.graph,row.entry)
  const ample=uint64(1)<<32
  remaining:=ample
  actual:=typedIRReadableCyclicDominatorsWithBudget(row.graph,rpo,&remaining)
  if actual==nil||remaining>=ample{t.Fatal("actual dominance did not consume bounded work")}
  used:=ample-remaining
  exact:=used
  if typedIRReadableCyclicDominatorsWithBudget(row.graph,rpo,&exact)==nil||exact!=0{
   t.Fatal("exact actual total dominance work budget refused or changed")
  }
  insufficient:=used-1
  if typedIRReadableCyclicDominatorsWithBudget(row.graph,rpo,&insufficient)!=nil{
   t.Fatal("insufficient actual solve-plus-final budget admitted")
  }
  if typedIRReadableCyclicDominators(row.graph,rpo)==nil{
   t.Fatal("normal graph-size budget refused ordinary natural loop")
  }
 }
}
