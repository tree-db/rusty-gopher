package compiler

import (
 "runtime"
 "strings"
 "testing"
)

// Build the actual ordinary checked source and interface-demand graph
// exactly to its finite fixed point. This test does not run a Go command
// or build/run generated Rust; it tests the actual checked graph,
// representation cut and ordinary generated source.
func typedIRCheckedParentDynamicRegionCommand(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner){
 t.Helper()
 p:=frozenArrayCheckedPhysicalCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 for attempt:=0;attempt<16;attempt++{
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil{t.Fatal(err)}
  ni,nc:=len(b.Graph.Instances()),len(b.Graph.Closures())
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   continue
  }
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
  ni,nc=len(b.Graph.Instances()),len(b.Graph.Closures())
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{continue}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  return p,b,q
 }
 t.Fatal("actual dynamic source graph did not converge")
 return nil,nil,nil
}

func TestTypedIRParentFiniteDynamicMethodEffects(t *testing.T){
 rows:=[]struct{name,source string;positive,proof bool;targets,boxes,callTargets int}{
  {"two-distinct-value-strategies-private-map-and-slice",`package main
type Counter interface{ Apply(string,int)int }
type Ledger struct{ Rows map[string]int }
func(l Ledger) Apply(key string,delta int)int{l.Rows[key]+=delta;return l.Rows[key]}
type Queue struct{ Items []int }
func(q Queue) Apply(key string,delta int)int{q.Items[1]+=len(key)+delta;return q.Items[1]}
func selectCounter(flag bool,n int)Counter{if flag{return Ledger{Rows:map[string]int{"a":n}}};return Queue{Items:[]int{1,n}}}
func worker(out chan any){out<-uint16(9)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));println(selectCounter(n%2==0,n).Apply("a",3),n)}
`,true,true,2,2,2},
  {"dynamic-global-parent-map-independent-frozen-worker",`package main
var seed int=7
var seen=map[int]int{2:5}
type Counter interface{ Apply(int)int }
type Left struct{ Base int }
func(l Left) Apply(k int)int{seen[k]+=l.Base;return seen[k]}
type Right struct{ Base int }
func(r Right) Apply(k int)int{seen[k]+=r.Base*2;return seen[k]}
func choose(n int)Counter{if n>4{return Left{Base:n}};return Right{Base:n}}
func worker(out chan any){out<-uint16(seed)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));println(choose(n).Apply(2),seen[2])}
`,true,true,2,2,2},
  {"extra-demand-bearing-box-attaches-target-outside-call-tag-set",`package main
type Measure interface{ Eval(int)int }
type Table struct{ Rows map[int]int }
func(t Table) Eval(k int)int{return t.Rows[k]}
type Spare struct{ Items []int }
func(s Spare) Eval(k int)int{return s.Items[0]+k}
func one()Measure{return Table{Rows:map[int]int{1:9}}}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);var extra any=Spare{Items:[]int{3,4}};s,ok:=extra.(Spare);println(one().Eval(1),ok,s.Items[1],(<-out).(uint16))}
`,true,true,2,2,1},
  {"actual-demanded-nominal-tag-boxed-by-worker-held",`package main
type Measure interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func one()Measure{return Mark(3)}
func worker(out chan any){out<-Mark(9)}
func main(){out:=make(chan any,1);go worker(out);println(one().Eval(2),int((<-out).(Mark)))}
`,false,true,1,2,1},
  {"actual-dynamic-method-reads-worker-frozen-root-held",`package main
var seed int=4
type Measure interface{ Eval(int)int }
type Scale int
func(s Scale) Eval(k int)int{return seed+int(s)*k}
func one()Measure{return Scale(3)}
func worker(out chan any){out<-uint16(seed)}
func main(){out:=make(chan any,1);go worker(out);local:=map[int]int{2:7};println(one().Eval(local[2]),(<-out).(uint16))}
`,false,true,1,1,1},
  {"unknown-shared-received-method-receiver-held",`package main
type Measure interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)*k}
func worker(out chan any){out<-Mark(8)}
func main(){out:=make(chan any,1);go worker(out);v:=<-out;receiver,ok:=v.(Measure);if ok{println(receiver.Eval(5))}}
`,false,false,0,0,0},
  {"actual-nil-candidate-direct-result-held",`package main
type Measure interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)-k}
func maybe(flag bool)Measure{if flag{return Mark(7)};return nil}
func worker(out chan any){out<-uint16(4)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));println(maybe(n>0).Eval(n))}
`,false,false,0,0,0},
  {"retained-dynamic-method-value-held",`package main
type Measure interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func one()Measure{return Mark(8)}
func worker(out chan any){out<-uint16(2)}
func main(){out:=make(chan any,1);go worker(out);f:=one().Eval;println(f(4),(<-out).(uint16))}
`,false,false,0,0,0},
  {"actual-pointer-dynamic-receiver-adaptation-held",`package main
type Measure interface{ Eval(int)int }
type Mark struct{ Base int }
func(m *Mark) Eval(k int)int{return m.Base+k}
func one()Measure{return &Mark{Base:6}}
func worker(out chan any){out<-uint16(3)}
func main(){out:=make(chan any,1);go worker(out);println(one().Eval(2),(<-out).(uint16))}
`,false,false,0,0,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry)
  methods,ok:=prepareTypedIRRegionDynamicEffects(b,q)
  if ok!=row.proof{t.Fatal("actual finite dynamic proof differs",ok)}
  r:=prepareTypedIRParentRegion(p,q,true)
  if methods!=nil{
   boxes,calls,callTargets:=0,0,0
   if len(methods.targets)!=row.targets{t.Fatal("actual complete adapter target count",len(methods.targets))}
   for site,targets:=range methods.edges{
    i:=site.f.Blocks[site.b].Instrs[site.j]
    if i.Op==IRBox{boxes++}else if i.Op==IRCallInterface{calls++;callTargets+=len(targets)}else{t.Fatal("unrelated effect in dynamic certificate")}
    for _,target:=range targets{
     if !methods.targets[target]||target.Receiver==0||target.Package!=entry.Package{t.Fatal("missing actual local value-receiver target")}
     if row.positive&&!r.owns(target){t.Fatal("actual attached target not wholly ordinary")}
    }
    if row.positive&&!r.owns(site.f)&&!r.at(site.f,site.b,site.j,i){t.Fatal("actual box/call not independently ordinary")}
    if row.positive&&i.Op==IRCallInterface&&site.f==entry&&
       (!r.dynamicCall(entry,site.b,site.j,i)||!r.value(entry,i.Inputs[0])){
     t.Fatal("actual mixed-site receiver/target set not in ordinary region")
    }
   }
   if calls!=1||boxes!=row.boxes||callTargets!=row.callTargets{t.Fatal("actual box/call/receiver-target roster",boxes,calls,callTargets)}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if r!=nil||err==nil||plan!=nil{t.Fatal("unsupported unknown/nil/shared/indirect dynamic effect gained ordinary authority")}
   if err=emitTypedIR(p,q);err==nil{t.Fatal("held dynamic effect emitted")}
   return
  }
  if r==nil||err!=nil||plan==nil||plan.region==nil{t.Fatal("ordinary finite dynamic target graph plus shared worker lost",err)}
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if (i.Op==IRGo||i.Op==IRGoClosure||i.Op==IRChanSend||i.Op==IRChanRecv)&&(r.owns(f)||r.at(f,block.ID,j,i)){t.Fatal("ordinary dynamic proof captured actual worker or transport")}
  }}}
  if row.name=="dynamic-global-parent-map-independent-frozen-worker"{
   var seed,seen IRSymbolID
   for _,sy:=range p.Symbols[1:]{if !sy.Global||sy.Object==nil{continue};switch sy.Object.Name(){case "seed":seed=sy.ID;case "seen":seen=sy.ID}}
   if seed==0||seen==0||!plan.region.globalSlot(seen)||plan.region.globalSlot(seed)||plan.workerGlobals==nil||
      !plan.workerGlobals.allows(seed)||plan.workerGlobals.allows(seen){t.Fatal("actual dynamic method global + frozen worker partition lost")}
   workerFound:=false
   for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"&&plan.workerGlobals.frozen.root(f,seed){workerFound=true}}
   if !workerFound{t.Fatal("actual frozen worker root missing")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if strings.Count(rs,".method::<")<row.boxes{t.Fatal("ordinary BoxBuilder missing actual demanded adapters")}
  for _,marker:=range []string{".bind_method::<","crate::go_interface::BoxBuilder","crate::go_shared_empty_interface","std::thread::spawn(move ||"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary interface/shared worker emission missing "+marker)}
  }
 })}
}
