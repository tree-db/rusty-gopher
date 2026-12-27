package compiler

import (
 "bytes"
 "fmt"
 "strings"
 "testing"
)

const readableRegionsSource=`package main
func assign(n int64)int64{
 value:=n
 if n>0{value=n+1}else{value=n-1}
 return value
}
func nested(a,b int64)int64{
 value:=a
 if a>0{
  if b>0{value+=b}else{value-=b}
 }else{value=b}
 if value>10{return value-1}
 return value+1
}
func serial(flag bool,n int64)int64{
 if flag{n+=3}
 if n<0{n=-n}
 if n>9{n-=2}
 return n
}
func cycle(n int64)int64{for n>0{n--};return n}
func tail(a,b int64)int64{if a>b{return a}else{return b}}
func call(n int64)int64{if n>0{return assign(n)};return -n}
func trap(a,b int64)int64{if a>0{return a/b};return b}
func main(){println(assign(3),nested(4,2),serial(false,3),cycle(2),tail(1,2),call(1),trap(6,2))}
`

// Exact baseline per-physical-block code, without the dispatch wrapper.
// This test oracle uses the checked IR terminators and verified events,
// not a product textual rewrite or a second instruction renderer.
func readableRegionsExpected(t *testing.T,local string,fn *IRFunction,plan *typedIRReadableRegionPlan)string{
 t.Helper()
 const header="let mut pc: u32 = 1;\nloop {\nmatch pc {\n"
 const footer="_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n"
 prefix,rest,ok:=strings.Cut(local,header)
 if !ok{t.Fatal("missing actual baseline dispatch header")}
 middle,suffix,ok:=strings.Cut(rest,footer)
 if !ok{t.Fatal("missing actual baseline dispatch footer")}
 body:=make(map[IRBlockID]string)
 for index:=1;index<len(fn.Blocks);index++{
  id:=IRBlockID(index)
  marker:=fmt.Sprintf("%d => {\n",id)
  if !strings.HasPrefix(middle,marker){t.Fatal("different actual baseline block",id)}
  middle=strings.TrimPrefix(middle,marker)
  segment:=middle
  if index+1<len(fn.Blocks){
   next:=fmt.Sprintf("\n%d => {\n",id+1)
   var found bool
   segment,middle,found=strings.Cut(middle,next)
   if !found{t.Fatal("missing actual next block",id+1)}
   segment+="\n"
   middle=strings.TrimPrefix(next,"\n")+middle
  }else{middle=""}
  if !strings.HasSuffix(segment,"}\n"){t.Fatal("missing actual baseline arm close",id)}
  segment=strings.TrimSuffix(segment,"}\n")
  term:=fn.Blocks[id].Term
  var remove string
  switch term.Kind{
  case IRJump:remove=fmt.Sprintf("pc = %d;\n",term.Targets[0])
  case IRBranch:remove=fmt.Sprintf("pc = if t_%d { %d } else { %d };\n",term.Inputs[0],term.Targets[0],term.Targets[1])
  case IRReturn:
  default:t.Fatal("unexpected actual structured block terminator",id)
  }
  if remove!=""&&!strings.HasSuffix(segment,remove){t.Fatal("different actual checked branch/jump",id)}
  body[id]=strings.TrimSuffix(segment,remove)
 }
 if middle!=""{t.Fatal("unconsumed actual baseline body")}
 var out strings.Builder
 out.WriteString(prefix)
 for _,event:=range plan.events{
  switch event.kind{
  case typedIRReadableRegionBlock:out.WriteString(body[event.block])
  case typedIRReadableRegionIf:fmt.Fprintf(&out,"if t_%d {\n",fn.Blocks[event.block].Term.Inputs[0])
  case typedIRReadableRegionElse:out.WriteString("} else {\n")
  case typedIRReadableRegionEnd:out.WriteString("}\n")
  case typedIRReadableRegionLoop:
   if event.label!=0{fmt.Fprintf(&out,"'rg_loop_%d: loop {\n",event.label)}else{out.WriteString("loop {\n")}
  case typedIRReadableRegionLoopEnd:out.WriteString("}\n")
  case typedIRReadableRegionContinue:out.WriteString("continue;\n")
  case typedIRReadableRegionBreak:
   if event.label!=0{fmt.Fprintf(&out,"break 'rg_loop_%d;\n",event.label)}else{out.WriteString("break;\n")}
  case typedIRReadableRegionBody:fmt.Fprintf(&out,"'rg_body_%d: {\n",event.block)
  case typedIRReadableRegionBodyEnd:out.WriteString("}\n")
  case typedIRReadableRegionBodyExit:fmt.Fprintf(&out,"break 'rg_body_%d;\n",event.label)
  default:t.Fatal("unknown actual checked event")
  }
 }
 out.WriteString(suffix)
 return out.String()
}

func TestTypedIRReadableGeneralRegionActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableRegionsSource,profile.locals,profile.modules)
  programs=append(programs,p);owners=append(owners,owner)
 }
 for _,p:=range programs[1:]{
  if !bytes.Equal(programs[0].Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){
   t.Fatal("general region changed checked source manifest")
  }
 }
 p:=programs[3]
 for _,row:=range []struct{name string;branches int}{{"assign",1},{"nested",3},{"serial",3}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatalf("actual general acyclic source not admitted: %s blocks=%+v",row.name,fn.Blocks)}
  count,branches,ends:=0,0,0
  for _,event:=range plan.events{
   switch event.kind{
   case typedIRReadableRegionBlock:count++
   case typedIRReadableRegionIf:branches++
   case typedIRReadableRegionEnd:ends++
   }
  }
  if count!=len(fn.Blocks)-1||branches!=row.branches||ends!=branches{
   t.Fatal("different actual complete block/branch census",row.name,count,branches,ends)
  }
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||strings.Contains(combined,"invalid Go IR program counter")||
   strings.Count(combined,"if t_")!=row.branches||readableLocalRawControl(combined){t.Fatal("different actual general structured output",row.name,combined)}
  for _,ordinary:=range programs[:3]{
   if raw:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,row.name));!strings.Contains(raw,"match pc {"){
    t.Fatal("default/separate changed general dispatch",row.name)
   }
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],row.name))
  want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
  if combined!=want{
   t.Fatalf("actual general body differs outside checked branch/jump syntax: %s\nwant: %s",combined,want)
  }
 }
 cycle:=readableStraightActualFunction(t,p,"cycle")
 if typedIRReadableRegions(p,cycle,owners[3])==nil{t.Fatal("actual simple natural loop refused")}
 if raw:=readableStraightFunctionText(t,p,cycle);strings.Contains(raw,"match pc {")||!strings.Contains(raw,"continue;")||!strings.Contains(raw,"break;"){
  t.Fatal("actual simple natural loop lost structured control")
 }
 for _,name:=range []string{"call","main"}{assertReadableDirectStructured(t,p,owners[3],name)}
 for _,name:=range []string{"tail","trap"}{
  fn:=readableStraightActualFunction(t,p,name)
  if typedIRReadableRegions(p,fn,owners[3])!=nil{t.Fatal("unsupported actual region admitted",name)}
  if body:=readableStraightFunctionText(t,p,fn);!strings.Contains(body,"match pc {"){t.Fatal("unsupported actual region lost dispatcher",name)}
 }
 // Actual shared join: one predecessor's value is not a dominating
 // definition on the common return path. The CFG itself remains valid.
 fn:=readableStraightActualFunction(t,p,"assign")
 graph:=typedIRReadableGraph(p,fn)
 if graph==nil{t.Fatal("missing actual checked diamond")}
 post:=typedIRReadableAncestorTree(graph,true)
 plan:=typedIRReadableRegions(p,fn,owners[3])
 if post==nil||plan==nil{t.Fatal("missing actual checked diamond")}
 entry:=fn.Blocks[fn.Entry]
 yes:=entry.Term.Targets[0]
 join:=post.up[0][fn.Entry]
 if join==graph.exit||fn.Blocks[join].Term.Kind!=IRReturn{t.Fatal("different actual immediate shared join")}
 var armValue IRValueID
 for _,op:=range fn.Blocks[yes].Instrs{if len(op.Results)!=0{armValue=op.Results[0]}}
 if armValue==0{t.Fatal("missing checked arm value")}
 before:=fn.Blocks[join].Term.Inputs
 fn.Blocks[join].Term.Inputs=[]IRValueID{armValue}
 if typedIRReadableGraph(p,fn)==nil||typedIRReadableRegions(p,fn,owners[3])!=nil{t.Fatal("non-dominating arm-only use admitted")}
 fn.Blocks[join].Term.Inputs=before
 // Independently validate exact event identities and reject an altered
 // join, dropped physical block, and attempted emission of virtual exit.
 bad:=&typedIRReadableRegionPlan{events:append([]typedIRReadableRegionEvent(nil),plan.events...)}
 for i,e:=range bad.events{if e.kind==typedIRReadableRegionIf{bad.events[i].join=graph.exit;break}}
 if typedIRReadableValidateRegions(fn,graph,post,bad){t.Fatal("forged actual join event accepted")}
 bad.events=append([]typedIRReadableRegionEvent(nil),plan.events[1:]...)
 if typedIRReadableValidateRegions(fn,graph,post,bad){t.Fatal("missing physical block accepted")}
 bad.events=append(append([]typedIRReadableRegionEvent(nil),plan.events...),typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:graph.exit})
 if typedIRReadableValidateRegions(fn,graph,post,bad){t.Fatal("analysis-only exit emitted")}
 if !typedIRReadableValidateRegions(fn,graph,post,plan){t.Fatal("restored actual event stream rejected")}
 // Crossing inner arm to outer sibling is still an acyclic reachable
 // graph, but would give the outer sibling two distinct region owners.
 nested:=readableStraightActualFunction(t,p,"nested")
 nestedPlan:=typedIRReadableRegions(p,nested,owners[3])
 if nestedPlan==nil{t.Fatal("missing nested plan")}
 outer:=nested.Blocks[nested.Entry].Term
 inner:=nested.Blocks[outer.Targets[0]].Term
 if outer.Kind!=IRBranch||inner.Kind!=IRBranch{t.Fatal("different actual nested branch shape")}
 arm:=inner.Targets[0]
 if nested.Blocks[arm].Term.Kind!=IRJump{t.Fatal("different actual inner arm")}
 targets:=nested.Blocks[arm].Term.Targets
 nested.Blocks[arm].Term.Targets=[]IRBlockID{outer.Targets[1]}
 crossing:=typedIRReadableGraph(p,nested)
 if crossing==nil{t.Fatal("cross-region control should remain actual acyclic reachable graph")}
 crossingPost:=typedIRReadableAncestorTree(crossing,true)
 if crossingPost==nil||typedIRReadableBuildRegions(nested,crossing,crossingPost)!=nil||
  typedIRReadableRegions(p,nested,owners[3])!=nil{t.Fatal("cross-linked physical region admitted")}
 nested.Blocks[arm].Term.Targets=targets
 if typedIRReadableRegions(p,nested,owners[3])==nil{t.Fatal("restored nested region rejected")}
}

func TestTypedIRReadableGeneralRegionSequenceCensus(t *testing.T){
 // A many-branch source function, not a catalogue of a few block counts.
 var raw strings.Builder
 raw.WriteString("package main\nfunc sequence(n int64)int64{\n")
 for i:=0;i<24;i++{fmt.Fprintf(&raw,"if n>%d{n+=1}else{n-=1}\n",i)}
 raw.WriteString("return n\n}\nfunc main(){println(sequence(3))}\n")
 p,owner:=readableStraightActualOutput(t,raw.String(),true,true)
 fn:=readableStraightActualFunction(t,p,"sequence")
 plan:=typedIRReadableRegions(p,fn,owner)
 if plan==nil{t.Fatal("actual sequence did not form a general region")}
 body:=readableStraightFunctionText(t,p,fn)
 if len(fn.Blocks)!=74||strings.Count(body,"if t_")!=24||strings.Contains(body,"match pc {"){
  t.Fatal("different actual many-branch region census",len(fn.Blocks))
 }
}
