package compiler

import (
 "go/types"
 "strings"
 "testing"
)

// These are new source-only command shapes. They do not execute any Go
// application or generated Rust, and do not merge the isolated measured
// old refusal baseline as a permanent regression.
func TestTypedIRParentRetainedConcreteMethodRegion(t *testing.T){
 rows:=[]struct{name,source string;edges int;positive bool;empty bool}{
  {"value-map-two-local-loads",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};op:=t.Add;out:=make(chan any,1);go worker(out);a:=op(3);b:=op(5);println(a,b,t.Rows[2],(<-out).(uint16))}
`,3,true,true},
  {"explicit-pointer-slice-repeated-call-after-one-sample",`package main
type Rack struct{ Cells []int }
func(r *Rack) Add(i int)int{r.Cells[i]+=3;return r.Cells[i]}
func worker(out chan any){out<-uint16(8)}
func main(){r:=new(Rack);r.Cells=[]int{1,2};op:=r.Add;out:=make(chan any,1);go worker(out);sum:=0;for j:=0;j<2;j++{sum+=op(j)};last:=op(1);println(sum,last,r.Cells[1],(<-out).(uint16))}
`,3,true,true},
  {"whole-helper-private-sample-and-frozen-independent-root",`package main
var seed int=9
var entries=map[int]int{1:2}
type Unit struct{ N int }
func(u Unit) Add(i int)int{entries[i]+=u.N;return entries[i]}
func compute(n int)int{u:=Unit{N:n};op:=u.Add;a:=op(1);return a+op(1)}
func worker(out chan any){out<-uint16(seed)}
func main(){out:=make(chan any,1);go worker(out);println(compute(3),entries[1],(<-out).(uint16))}
`,3,true,true},
  {"reassigned-local-not-immutable",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};other:=Till{Rows:map[int]int{2:9}};op:=t.Add;op=other.Add;out:=make(chan any,1);go worker(out);println(op(3),(<-out).(uint16))}
`,0,false,true},
  {"copied-local-callable-held",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};op:=t.Add;copyOp:=op;out:=make(chan any,1);go worker(out);println(copyOp(3),(<-out).(uint16))}
`,0,false,true},
  {"actual-callable-argument-held",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func apply(op func(int)int)int{return op(2)}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};op:=t.Add;out:=make(chan any,1);go worker(out);println(apply(op),(<-out).(uint16))}
`,0,false,true},
  {"actual-loop-reentered-method-initializer-held",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};out:=make(chan any,1);go worker(out);sum:=0;for j:=0;j<2;j++{op:=t.Add;sum+=op(j)};println(sum,(<-out).(uint16))}
`,0,false,true},
  {"implicit-address-sample-held",`package main
type Rack struct{ Cells []int }
func(r *Rack) Add(i int)int{r.Cells[i]+=3;return r.Cells[i]}
func worker(out chan any){out<-uint16(8)}
func main(){r:=Rack{Cells:[]int{1,2}};op:=r.Add;out:=make(chan any,1);go worker(out);println(op(1),(<-out).(uint16))}
`,0,false,true},
  {"same-method-target-actually-worker-visible-held",`package main
type Count struct{ N int }
func(p *Count) Add(n int)int{p.N+=n;return p.N}
func worker(out chan int,p *Count){out<-p.Add(5)}
func main(){p:=new(Count);q:=new(Count);local:=map[int]int{1:3};op:=q.Add;out:=make(chan int,1);go worker(out,p);println(op(2),<-out,local[1])}
`,4,false,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if ok!=(row.edges!=0)||len(edges)!=row.edges{t.Fatal("actual retained/immediate formation and complete call effect roster differs",ok,len(edges))}
  region:=prepareTypedIRParentRegion(p,q,row.empty)
  retainedCalls,retainedFormations:=0,0
  files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
  for _,f:=range p.Functions{
   index:=newTypedIRStaticCallableIndex(b,f,files)
   frame:=newTypedIRRetainedMethodFrame(index,census)
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    site:=typedIRParentRegionSite{f,block.ID,j}
    if frame!=nil&&i.Op==IRMethodRef&&len(i.Results)==1&&index.base.uses[i.Results[0]].forbidden{
     target,sites,pass:=frame.prove(i,typedIRStaticCallablePosition{block.ID,j})
     if row.edges!=0{
      if !pass||target==nil||len(sites)<2||edges[site]!=target||!targets[target]{t.Fatal("exact retained storage receipt missing")}
      retainedFormations++
      for _,other:=range sites[1:]{
       if other.f!=f||edges[other]!=target{t.Fatal("retained call effect not exact same target")}
       call:=f.Blocks[other.b].Instrs[other.j]
       producer,yes:=index.producer(call.Callee)
       if call.Op!=IRCall||!yes||producer.Op!=IRLoad||len(producer.Places)!=1{t.Fatal("actual retained call does not use whole local load")}
       if direct,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,call,index);direct!=nil||e==nil{t.Fatal("direct-only receipt must stay distinct from retained slot receipt")}
       if row.positive&&(!region.owns(f)&&(!region.at(f,other.b,other.j,call)||!region.value(f,call.Callee))){t.Fatal("actual retained callable load/call escaped ordinary component")}
       retainedCalls++
      }
     }else if pass{t.Fatal("adjacent unsupported stored callable obtained local receipt")}
    }
    if target:=edges[site];target!=nil{
     if !targets[target]||target.Receiver==0{t.Fatal("actual target receiver missing")}
     if row.positive&&(!region.owns(target)||!region.owns(f)&&!region.at(f,block.ID,j,i)){t.Fatal("actual retained target or site not ordinary")}
     if !row.positive&&region.owns(target){t.Fatal("actual mixed target gained ordinary receiver ABI")}
    }
    if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&region.at(f,block.ID,j,i){t.Fatal("ordinary retained region captured actual worker transport")}
   }}
  }
  if row.edges!=0&&(retainedFormations!=1||retainedCalls<1){t.Fatal("actual sampled retained callable/call sites missing")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if err==nil||plan!=nil||emitTypedIR(p,q)==nil{t.Fatal("unsupported retained/adapted/shared callable gained mixed carrier")}
   return
  }
  if region==nil||plan==nil||plan.region==nil||err!=nil{t.Fatal("actual ordinary retained component and independent worker missing",err)}
  for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"&&region.owns(f){t.Fatal("worker frame granted ordinary callable region")}}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","_g_receiver","std::thread::spawn(move ||","crate::go_shared_empty_interface"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary retained/shared emission missing "+marker)}
  }
  if row.name=="whole-helper-private-sample-and-frozen-independent-root"{
   var seed,entries IRSymbolID
   for _,sy:=range p.Symbols[1:]{if !sy.Global||sy.Object==nil{continue};switch sy.Object.Name(){case "seed":seed=sy.ID;case "entries":entries=sy.ID}}
   if seed==0||entries==0||!plan.region.globalSlot(entries)||plan.region.globalSlot(seed)||plan.workerGlobals==nil||!plan.workerGlobals.allows(seed)||plan.workerGlobals.allows(entries){t.Fatal("actual independent retained method global/frozen worker partition lost")}
  }
 })}
}

// The source/IR proof is intentionally independent of type equality.
// Retaining a callable by a whole valid local cannot grant it if the
// actual physical owner is captured by another frame.
func TestTypedIRRetainedMethodCensusRejectsForeignSlot(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Item struct{ Rows map[int]int }
func(i Item) Add(k int)int{i.Rows[3]+=k;return i.Rows[3]}
func worker(out chan any){out<-uint16(2)}
func main(){i:=Item{Rows:map[int]int{3:9}};op:=i.Add;out:=make(chan any,1);go worker(out);println(op(4),(<-out).(uint16))}
`)
 entry:=p.Function(p.Entry);var worker *IRFunction;var slot IRSymbolID
 for _,id:=range entry.Locals{if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()=="op"{slot=id}}
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"{worker=f}}
 if slot==0||worker==nil||!newTypedIRRetainedMethodCensus(p).owns(entry,slot){t.Fatal("actual independent checked callable slot missing")}
 old:=worker.Captures;worker.Captures=append(append([]IRSymbolID(nil),old...),slot)
 bad:=newTypedIRRetainedMethodCensus(p).owns(entry,slot)
 _,_,grant:=typedIRRegionImmediateMethods(b)
 worker.Captures=old
 if bad||grant{t.Fatal("counterfeit foreign capture retained ordinary callable authority")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
