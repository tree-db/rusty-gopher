package compiler

import (
 "fmt"
 "go/types"
 "strings"
 "testing"
)

// One physical demand-bearing box site must retain every actual
// demanded adapter, even though a particular interface call may need
// only one. This source-only factory is invoked twice; the assertion
// concerns the physical emitted box and call sites, not shared runtime
// allocation identity or an unobserved application execution.
func TestTypedIRParentDynamicMultipleDemandedAdapters(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Strategy interface{ Advance(int)int; Current()int }
type Counter struct{ Cells []int }
func(c Counter) Advance(n int)int{c.Cells[0]+=n;return c.Cells[0]}
func(c Counter) Current()int{return c.Cells[0]}
func one(n int)Strategy{return Counter{Cells:[]int{n}}}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));println(one(n).Advance(4),one(n).Current(),n)}
`)
 origins:=prepareTypedIRParentDynamicOrigins(p,q)
 methods,ok:=prepareTypedIRRegionDynamicEffects(b,q)
 if origins==nil||!ok||methods==nil||len(methods.targets)!=2||len(methods.edges)!=3{
  t.Fatal("actual one demand-bearing concrete box/two method targets missing")
 }
 keys:=map[typedIRMethodID]typedIRMethodIdentity{}
 demanded:=map[string]typedIRMethodID{}
 for _,k:=range q.methods{
  keys[k.ID]=k
  if q.demanded[k.ID]{if demanded[k.IDName]!=0{t.Fatal("duplicate actual demanded identity")};demanded[k.IDName]=k.ID}
 }
 if len(demanded)!=2||demanded["Advance"]==0||demanded["Current"]==0{t.Fatal("actual two distinct method demands differ")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary method/shared worker split missing",err)}
 r:=plan.region;entry:=p.Function(p.Entry)
 counter:=p.SourcePackage(1).Type.Scope().Lookup("Counter")
 if counter==nil{t.Fatal("actual Counter declaration missing")}
 targetNames:=map[*IRFunction]string{}
 for target:=range methods.targets{
  if target==nil||target.Decl==nil||target.Decl.Name==nil||target.Receiver==0||!r.owns(target)||
     !types.Identical(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type),counter.Type())||
     demanded[target.Decl.Name.Name]==0{t.Fatal("actual concrete target identity or ordinary ownership differs")}
  targetNames[target]=target.Decl.Name.Name
 }
 boxes,calls:=0,0
 actualCalls:=map[string]bool{}
 type emittedCall struct{receiver IRValueID;method typedIRMethodID}
 expectedCalls:=map[IRValueID]emittedCall{}
 for site,targets:=range methods.edges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  switch i.Op{
  case IRBox:
   boxes++
   if site.f.Decl==nil||site.f.Decl.Name==nil||site.f.Decl.Name.Name!="one"||!r.owns(site.f)||len(i.Results)!=1||len(targets)!=2||targets[0]==targets[1]||
      targetNames[targets[0]]==""||targetNames[targets[1]]==""||targetNames[targets[0]]==targetNames[targets[1]]{
    t.Fatal("actual one physical concrete box did not bind BOTH distinct demanded targets")
   }
   tag:=origins.concreteBoxes[origins.node(site.f,i.Results[0])]
   d:=origins.boxed[tag]
   if d==nil||!types.Identical(d.Go,counter.Type()){t.Fatal("actual concrete box tag differs")}
   actual:=map[typedIRMethodID]bool{}
   for _,m:=range d.Methods{if q.demanded[m.ID]{if actual[m.ID]{t.Fatal("duplicate actual demanded adapter")};actual[m.ID]=true}}
   if len(actual)!=2||!actual[demanded["Advance"]]||!actual[demanded["Current"]]{t.Fatal("actual concrete method roster missing adapter")}
  case IRCallInterface:
   calls++
   if site.f!=entry||len(targets)!=1||targetNames[targets[0]]==""||!r.dynamicCall(entry,site.b,site.j,i)||!r.value(entry,i.Inputs[0]){
    t.Fatal("actual call not an independently ordinary sole concrete target")
   }
   id,tags,ok:=typedIRRegionDynamicCall(b,q,origins,entry,i,keys)
   method:=targetNames[targets[0]]
   if !ok||id!=demanded[method]||len(tags)!=1||tags[0]||actualCalls[method]{t.Fatal("actual interface call selected wrong/multiple adapter targets")}
   for tag:=range tags{if origins.boxed[tag]==nil||!types.Identical(origins.boxed[tag].Go,counter.Type()){t.Fatal("actual call dynamic tag differs")}}
   if len(i.Results)!=1||i.Results[0]==0||len(i.Inputs)==0||i.Inputs[0]==0{
    t.Fatal("actual demanded call did not have one exact result/receiver binding")
   }
   if _,dup:=expectedCalls[i.Results[0]];dup{t.Fatal("duplicate actual demanded call result")}
   expectedCalls[i.Results[0]]=emittedCall{i.Inputs[0],id}
   actualCalls[method]=true
  default:t.Fatal("unrelated dynamic effect edge")
  }
 }
 if boxes!=1||calls!=2||!actualCalls["Advance"]||!actualCalls["Current"]{t.Fatal("actual box and distinct call-site roster differs")}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&(r.owns(f)||r.at(f,block.ID,j,i)){t.Fatal("ordinary adapter proof captured actual worker/transport")}
 }}}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 marker:="crate::go_interface::BoxBuilder::<"
 if strings.Count(rs,marker)!=1{t.Fatal("actual one emitted ordinary box site differs")}
 start:=strings.Index(rs,marker)
 end:=strings.Index(rs[start:],".finish()")
 if end<0{t.Fatal("actual ordinary BoxBuilder not completed")}
 adapters:=strings.Split(rs[start:start+end],".method::<")
 if len(adapters)!=3{t.Fatal("actual one ordinary box did not emit exactly two adapter registrations")}
 emitted:=map[typedIRMethodID]bool{}
 for _,registration:=range adapters[1:]{
  matched:=0
  for _,id:=range demanded{
   key:=fmt.Sprintf("(crate::go_interface::MethodKey(%d),",id)
   if strings.Contains(registration,key){if emitted[id]{t.Fatal("duplicate rendered demanded adapter")};emitted[id]=true;matched++}
  }
  if matched!=1{t.Fatal("rendered adapter did not bind its exact demanded method key")}
 }
 if len(emitted)!=2||!emitted[demanded["Advance"]]||!emitted[demanded["Current"]]||
    strings.Count(rs,".bind_method::<")!=2||!strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface")||!strings.Contains(rs,"std::thread::spawn(move ||"){
  t.Fatal("actual emitted demanded adapters/callers/shared worker roster differs")
 }
 // The two verified IR calls have different argument tuples. Counting
 // two bind_method spellings is insufficient: prove each actual result
 // assignment binds its own expected key on its actual receiver SSA.
 // Use the default emitter's actual symbols in this exact source frame.
 e:=irRustEmitter{p:p,fn:entry}
 header:="pub fn "+e.unqualified(entry.Symbol)+"("
 if strings.Count(rs,header)!=1||len(expectedCalls)!=2{t.Fatal("actual emitted entry/call roster differs")}
 body:=rs[strings.Index(rs,header):]
 if end:=strings.Index(body,"\npub fn ");end>=0{body=body[:end]}
 methodKey:=func(id typedIRMethodID)string{return fmt.Sprintf("crate::go_interface::MethodKey(%d)",id)}
 checkBindings:=func(text string)(map[IRValueID]string,bool){
  lines:=map[IRValueID]string{}
  for _,raw:=range strings.Split(text,"\n"){
   if !strings.Contains(raw,".bind_method::<"){continue}
   line:=strings.TrimSpace(raw);matches:=0
   for result,call:=range expectedCalls{
    prefix:=e.value(result)+" = ("+e.value(call.receiver)+").bind_method::<"
    if !strings.HasPrefix(line,prefix){continue}
    if _,dup:=lines[result];dup||strings.Count(line,"crate::go_interface::MethodKey(")!=1||
       !strings.Contains(line,">("+methodKey(call.method)+").expect(\"Go interface method dispatch\").call(")||!strings.HasSuffix(line,";"){
     return nil,false
    }
    lines[result]=raw;matches++
   }
   if matches!=1{return nil,false}
  }
  return lines,len(lines)==len(expectedCalls)
 }
 bound,ok:=checkBindings(body)
 if !ok{t.Fatal("actual interface call result assignment bound wrong/duplicate/missing demanded method key")}
 // Verify the oracle itself detects an otherwise well-shaped wrong
 // key (including swapped keys) without mutating the actual emitted
 // file or executing an application.
 swapped:=body
 for result,call:=range expectedCalls{
  var other typedIRMethodID
  for _,candidate:=range expectedCalls{if candidate.method!=call.method{other=candidate.method}}
  raw:=bound[result]
  if other==0||strings.Count(body,raw)!=1{t.Fatal("actual distinct call assignment witness missing")}
  wrong:=strings.Replace(raw,methodKey(call.method),methodKey(other),1)
  if _,ok:=checkBindings(strings.Replace(body,raw,wrong,1));ok{t.Fatal("emitted call oracle accepts another demanded method key")}
  swapped=strings.Replace(swapped,raw,wrong,1)
 }
 if _,ok:=checkBindings(swapped);ok{t.Fatal("emitted call oracle accepts swapped demanded method keys")}
}
