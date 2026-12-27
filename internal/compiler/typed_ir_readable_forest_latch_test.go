package compiler

import (
 "bytes"
 "fmt"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

const readableForestLatchSource=`package main
func both(a,b,c,d bool,n int)int{
 sum:=0
 for i:=0;i<n;i++{
  if a{if b{continue};sum++}else{sum--}
  sum+=10
  for j:=0;j<n;j++{
   if c{if d{continue};sum+=j}else{sum-=j}
   sum+=2
  }
  sum+=20
 }
 return sum
}
func emptyInner(a,b bool,n int)int{
 sum:=0
 for i:=0;i<n;i++{
  j:=n
  for j>0{
   j--
   if a{if b{continue};sum++}else{sum--}
   sum+=2
  }
  sum+=10
 }
 return sum
}
func named(a,b bool,n int)int{
 sum:=0
 outer:
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{if a{if b{continue outer};sum++}else{sum--};sum+=2}
  sum+=10
 }
 return sum
}
func main(){println(both(true,false,true,false,3),emptyInner(true,false,3),named(true,true,3))}
`

func TestTypedIRReadableNestedForestLatchActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableForestLatchSource,profile.locals,profile.modules)
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("nested latch presentation changed source manifest")}
 }
 for _,row:=range []struct{name string;factored int}{{"both",2},{"emptyInner",1}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatalf("actual nested latch forest not admitted: %s blocks=%+v",row.name,fn.Blocks)}
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||strings.Count(combined,"loop {")!=2||readableLocalRawControl(combined){t.Fatal("different actual nested latch emission",row.name,combined)}
  for _,ordinary:=range programs[:3]{
   if raw:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,row.name));!strings.Contains(raw,"match pc {"){t.Fatal("separate profile changed nested latch fallback",row.name)}
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],row.name))
  want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
  if combined!=want{t.Fatalf("nested latch body differs beyond checked region and declaration placement: %s\nwant %s",combined,want)}
  var continues []IRBlockID
  tails:=map[string]IRBlockID{}
  ast.Inspect(fn.Body,func(n ast.Node)bool{
   switch stmt:=n.(type){
   case *ast.BranchStmt:
    if stmt.Tok==token.CONTINUE{
     for _,block:=range fn.Blocks[1:]{if block.Term.Kind==IRJump&&block.Term.Span==p.Span(fn.File,stmt){continues=append(continues,block.ID)}}
    }
   case *ast.AssignStmt:
    if stmt.Tok!=token.ADD_ASSIGN||len(stmt.Rhs)!=1{return true}
    rhs,ok:=stmt.Rhs[0].(*ast.BasicLit)
    if !ok||(rhs.Value!="2"&&rhs.Value!="10"){return true}
    for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{if op.Span==p.Span(fn.File,stmt){tails[rhs.Value]=block.ID}}}
   }
   return true
  })
  if len(continues)!=row.factored||tails["2"]==0||tails["10"]==0{t.Fatal("missing actual source continuations/shared tails",row.name)}
  blocks:=make(map[IRBlockID]int)
  factored:=0
  for i,event:=range plan.events{
   if event.kind==typedIRReadableRegionBlock{if _,ok:=blocks[event.block];ok{t.Fatal("duplicate nested physical body")};blocks[event.block]=i}
   if event.kind==typedIRReadableRegionBody{factored++}
  }
  if len(blocks)!=len(fn.Blocks)-1||factored!=row.factored{t.Fatal("different actual nested latch census",row.name,factored)}
  for k,from:=range continues{
   latch:=fn.Blocks[from].Term.Targets[0]
   if fn.Blocks[latch].Term.Kind!=IRJump||len(fn.Blocks[latch].Term.Targets)!=1{t.Fatal("different actual latch jump")}
   header:=fn.Blocks[latch].Term.Targets[0]
   tail:=tails["2"]
   if row.name=="both"&&k==0{tail=tails["10"]}
   open,bodyEnd,escape,backedge:=-1,-1,-1,-1
   for i,event:=range plan.events{
    switch event.kind{
    case typedIRReadableRegionBody:if event.block==header{open=i}
    case typedIRReadableRegionBodyEnd:if event.block==header{bodyEnd=i}
    case typedIRReadableRegionBodyExit:
     if event.block==from&&event.target==latch&&event.label==header{escape=i}
    case typedIRReadableRegionContinue:
     if event.block==latch&&event.target==header{backedge=i}
    }
   }
   if open<0||escape<=open||blocks[tail]<=escape||bodyEnd<=blocks[tail]||
    blocks[latch]!=bodyEnd+1||backedge!=blocks[latch]+1{t.Fatal("actual nested continue/shared tail/latch order differs",row.name,header)}
   if (row.name=="emptyInner"&&len(fn.Blocks[latch].Instrs)!=0)||(row.name=="both"&&len(fn.Blocks[latch].Instrs)==0){t.Fatal("different actual empty/explicit post latch",row.name)}
   if strings.Count(combined,fmt.Sprintf("'rg_body_%d: {\n",header))!=1||
    strings.Count(combined,fmt.Sprintf("'rg_loop_%d: loop {\n",header))!=1||
    !strings.Contains(combined,fmt.Sprintf("break 'rg_body_%d;",header)){t.Fatal("different actual distinct nested label",row.name,combined)}
  }
 }
 named:=readableStraightActualFunction(t,p,"named")
 if typedIRReadableRegions(p,named,owners[3])==nil||strings.Contains(readableStraightFunctionText(t,p,named),"match pc {"){t.Fatal("checked named ancestor transfer did not structure")}
}

func TestTypedIRReadableNestedForestLatchProjectionControls(t *testing.T){
 p,_:=readableStraightActualOutput(t,readableForestLatchSource,true,true)
 fn:=readableStraightActualFunction(t,p,"both")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{t.Fatal("missing actual nested CFG")}
 rpo:=typedIRReadableRPO(q,fn.Entry)
 dom:=typedIRReadableCyclicDominators(q,rpo)
 post:=typedIRReadableCyclicPostdominators(q)
 roots,groups:=typedIRReadableSCCs(q,rpo)
 outer,owner:=typedIRReadableDiscoverLoops(q,dom,post,fn.Entry,roots,groups)
 budget,ok:=typedIRReadableGraphWorkBudget(q)
 if !ok{t.Fatal("missing graph work budget")}
 f:=typedIRReadableNaturalForest(fn,q,dom,post,groups,outer,owner,typedIRReadableNamedForestSources(p,fn,q,dom),&budget)
 if f==nil||len(f.order)!=2{t.Fatal("different actual nested forest")}
 for _,h:=range f.order{
  if !typedIRReadablePlanForestLoop(fn,q,f,h,&budget)||f.loops[h].latch==0{t.Fatal("missing actual factored child/parent latch")}
 }
 op:=typedIRReadableProjectForest(fn,q,f,0,&budget)
 if op==nil{t.Fatal("missing actual outer projection")}
 plan:=typedIRReadableBuildRegionGraph(op.graph,typedIRReadableAncestorTree(op.graph.cfg,true))
 verify:=func()bool{
  fresh,ok:=typedIRReadableGraphWorkBudget(q)
  return ok&&typedIRReadableVerifyForest(p,fn,q,dom,f,op,plan,&fresh)
 }
 if !verify(){t.Fatal("actual nested latch projection failed custody")}
 child:=f.loops[f.order[0]]
 parent:=f.loops[child.parent]
 var action *typedIRReadableRegionNode
 for i:=range child.projection.graph.nodes{
  n:=&child.projection.graph.nodes[i]
  if n.event.kind==typedIRReadableRegionBodyExit{action=n;break}
 }
 if action==nil{t.Fatal("missing actual child BodyExit")}
 saved:=action.event
 action.event.label=parent.header
 if verify(){t.Fatal("forged child-to-parent body label admitted")}
 action.event=saved
 n:=len(child.plan.events)
 saved=child.plan.events[n-2]
 child.plan.events[n-2].block=parent.latch
 if verify(){t.Fatal("forged wrong physical child latch admitted")}
 child.plan.events[n-2]=saved
 expanded:=parent.projection.physical[child.header]
 open:=&parent.projection.graph.nodes[expanded].expanded[0]
 saved=*open
 open.label=parent.header
 if verify(){t.Fatal("forged child loop label admitted")}
 *open=saved
 if !verify(){t.Fatal("restored actual nested latch projection rejected")}
}
