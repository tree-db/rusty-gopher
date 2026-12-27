package compiler

import (
 "bytes"
 "fmt"
 "go/token"
 "strings"
 "testing"
)

const readableNamedForestSource=`package main
func labeled(n,m int)int{
 sum:=0
 outside:
 for i:=0;i<n;i++{
  for j:=0;j<m;j++{
   if j==2{continue outside}
   if i==3{break outside}
   sum+=i+j
  }
  sum+=7
 }
 return sum
}
func breakOnly(n int)int{
 sum:=0
 endLoop:
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{if j==2{break endLoop};sum+=j}
  sum+=9
 }
 return sum
}
func deeper(n int)int{
 sum:=0
 top:
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{
   for k:=0;k<n;k++{if k==1{continue top};sum+=k}
   sum+=4
  }
  sum+=9
 }
 return sum
}
func noTail(n int)int{
 sum:=0
 top:
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{if j==1{continue top};sum+=j}
 }
 return sum
}
func withGoto(n int)int{
 sum:=0
 for i:=0;i<n;i++{
  for j:=0;j<n;j++{if j==1{goto done};sum+=j}
  sum+=8
 }
 done:
 return sum
}
func main(){println(labeled(5,3),breakOnly(4),deeper(2),noTail(3),withGoto(3))}
`

func TestTypedIRReadableNamedForestActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableNamedForestSource,profile.locals,profile.modules)
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("named forest changed checked source manifest")}
 }
 for _,row:=range []struct{name string;named int}{{"labeled",2},{"breakOnly",1}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  q:=typedIRReadablePhysicalGraph(p,fn)
  if q==nil{t.Fatal("missing actual labeled physical CFG",row.name)}
  dom:=typedIRReadableCyclicDominators(q,typedIRReadableRPO(q,fn.Entry))
  named:=typedIRReadableNamedForestSources(p,fn,q,dom)
  if len(named)!=row.named{t.Fatal("different actual checked named jump census",row.name,named)}
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatalf("actual named ancestor region not admitted: %s blocks=%+v",row.name,fn.Blocks)}
  if !typedIRReadableVerifyNamedForestEvents(plan,named){t.Fatal("actual active ancestor label proof rejected",row.name)}
  blocks:=make(map[IRBlockID]int)
  for i,event:=range plan.events{
   if event.kind==typedIRReadableRegionBlock{
    if _,ok:=blocks[event.block];ok{t.Fatal("duplicate actual named forest block")}
    blocks[event.block]=i
   }
  }
  if len(blocks)!=len(fn.Blocks)-1{t.Fatal("incomplete original named forest blocks")}
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||strings.Count(combined,"loop {")!=2||readableLocalRawControl(combined){t.Fatal("different actual named ancestor emission",row.name,combined)}
  for _,ordinary:=range programs[:3]{
   if raw:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,row.name));!strings.Contains(raw,"match pc {"){t.Fatal("default/separate named dispatcher changed",row.name)}
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],row.name))
  want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
  if combined!=want{t.Fatalf("actual named body differs beyond checked events/declarations: %s\nwant %s",combined,want)}
  for from,jump:=range named{
   if fn.Blocks[from].Term.Targets[0]!=jump.target||fn.Blocks[from].Term.Span!=p.Span(fn.File,jump.branch){t.Fatal("different actual named source edge")}
   action,bodyEnd,post,backedge:=-1,-1,-1,-1
   for i,event:=range plan.events{
    switch event.kind{
    case typedIRReadableRegionBreak,typedIRReadableRegionBodyExit:
     if event.block==from&&event.label==jump.ancestor&&event.target==jump.target&&event.kind==jump.kind{action=i}
    case typedIRReadableRegionBodyEnd:
     if event.block==jump.ancestor{bodyEnd=i}
    case typedIRReadableRegionBlock:
     if event.block==jump.target{post=i}
    case typedIRReadableRegionContinue:
     if event.block==jump.target&&event.target==jump.ancestor{backedge=i}
    }
   }
   if action!=blocks[from]+1||!strings.Contains(combined,fmt.Sprintf("'rg_loop_%d: loop {",jump.ancestor)){t.Fatal("named transfer not attached to its actual ancestor scope")}
   if jump.branch.Tok==token.CONTINUE{
    if jump.kind!=typedIRReadableRegionBodyExit||len(fn.Blocks[jump.target].Instrs)==0||
     bodyEnd<=action||post!=bodyEnd+1||backedge!=post+1||
     !strings.Contains(combined,fmt.Sprintf("break 'rg_body_%d;",jump.ancestor)){t.Fatal("named continue skipped its actual ancestor post")}
   }else{
    if jump.kind!=typedIRReadableRegionBreak||jump.target!=q.successors[jump.ancestor][1]||
     !strings.Contains(combined,fmt.Sprintf("break 'rg_loop_%d;",jump.ancestor)){t.Fatal("named break did not skip its ancestor loop")}
   }
  }
 }
 for _,name:=range []string{"deeper","noTail","withGoto"}{
  fn:=readableStraightActualFunction(t,p,name)
  if typedIRReadableRegions(p,fn,owners[3])!=nil||!strings.Contains(readableStraightFunctionText(t,p,fn),"match pc {"){t.Fatal("unsupported ambiguous named transfer lost dispatcher",name)}
 }
}

func TestTypedIRReadableNamedForestCustody(t *testing.T){
 p,owner:=readableStraightActualOutput(t,readableNamedForestSource,true,true)
 fn:=readableStraightActualFunction(t,p,"labeled")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{t.Fatal("missing actual labeled CFG")}
 dom:=typedIRReadableCyclicDominators(q,typedIRReadableRPO(q,fn.Entry))
 named:=typedIRReadableNamedForestSources(p,fn,q,dom)
 if len(named)!=2{t.Fatal("missing actual named transfers")}
 var continued typedIRReadableNamedJump
 for _,row:=range named{if row.kind==typedIRReadableRegionBodyExit{continued=row}}
 if continued.from==0{t.Fatal("missing checked named continue")}
 other:=readableStraightActualFunction(t,p,"breakOnly")
 otherGraph:=typedIRReadablePhysicalGraph(p,other)
 otherDom:=typedIRReadableCyclicDominators(otherGraph,typedIRReadableRPO(otherGraph,other.Entry))
 otherNamed:=typedIRReadableNamedForestSources(p,other,otherGraph,otherDom)
 if len(otherNamed)!=1{t.Fatal("missing independent checked named label")}
 for _,row:=range otherNamed{
  pkg:=p.SourcePackage(fn.Package)
  old:=pkg.Info.Uses[continued.branch.Label]
  pkg.Info.Uses[continued.branch.Label]=row.label
  if typedIRReadableNamedForestSources(p,fn,q,dom)!=nil{t.Fatal("foreign checked label object admitted")}
  pkg.Info.Uses[continued.branch.Label]=old
 }
 block:=&fn.Blocks[continued.from]
 original:=block.Term.Targets[0]
 block.Term.Targets[0]=q.successors[continued.ancestor][1]
 if typedIRReadableNamedForestSources(p,fn,q,dom)!=nil{t.Fatal("wrong actual named jump target admitted")}
 block.Term.Targets[0]=original
 span:=block.Term.Span
 block.Term.Span=p.Span(fn.File,continued.targetSource)
 if typedIRReadableNamedForestSources(p,fn,q,dom)!=nil{t.Fatal("wrong actual named branch source span admitted")}
 block.Term.Span=span
 plan:=typedIRReadableRegions(p,fn,owner)
 if plan==nil||!typedIRReadableVerifyNamedForestEvents(plan,named){t.Fatal("restored actual named plan rejected")}
 for i,event:=range plan.events{
  if event.kind!=typedIRReadableRegionBodyExit||event.block!=continued.from{continue}
  plan.events[i].label=continued.child
  if typedIRReadableVerifyNamedForestEvents(plan,named){t.Fatal("wrong active ancestor label admitted")}
  plan.events[i]=event
  if !typedIRReadableVerifyNamedForestEvents(plan,named){t.Fatal("restored named label rejected")}
  return
 }
 t.Fatal("missing actual named event")
}
