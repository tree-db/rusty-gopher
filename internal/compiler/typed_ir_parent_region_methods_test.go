package compiler

import (
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRParentImmediateMethodRegion(t *testing.T){
 rows:=[]struct{name,source string;empty,positive,paired bool;calls int}{
  {"ordinary-value-method-map-with-independent-pointer-worker",`package main
type Parcel struct{ Stock map[int]int }
func(p Parcel) Cost(k int)int{return p.Stock[k]*2}
func worker(out chan int,n *int){*n+=4;out<-*n}
func main(){r:=Parcel{Stock:map[int]int{7:19}};n:=5;out:=make(chan int,1);go worker(out,&n);value:=r.Cost(7);println(value,<-out,n)}
`,false,true,true,1},
  {"ordinary-pointer-method-transitive-private-slice-with-interface-worker",`package main
type Inventory struct{ Items []int }
func(p *Inventory) Add(i,delta int)int{p.Items[i]+=delta;return p.Items[i]}
func(p *Inventory) Score(delta int)int{return p.Add(1,delta)+p.Items[0]}
func worker(out chan any){out<-uint16(11)}
func main(){p:=new(Inventory);p.Items=[]int{6,8};out:=make(chan any,1);go worker(out);v:=p.Score(3);println(v,p.Items[1],(<-out).(uint16))}
`,true,true,true,2},
  {"parent-method-global-map-independent-frozen-worker",`package main
var seed int=12
var seen=map[int]int{3:5}
type Unit struct{ Base int }
func(u Unit) Score(k int)int{seen[k]+=u.Base;return seen[k]}
func worker(out chan any){out<-uint16(seed)}
func main(){u:=Unit{Base:8};out:=make(chan any,1);go worker(out);println(u.Score(3),seen[3],(<-out).(uint16))}
`,true,true,true,1},
  {"parent-method-actually-reaches-frozen-worker-root-held",`package main
var seed int=12
type Unit struct{ Base int }
func(u Unit) Score(k int)int{return seed+u.Base+k}
func worker(out chan any){out<-uint16(seed)}
func main(){u:=Unit{Base:8};local:=map[int]int{3:5};out:=make(chan any,1);go worker(out);println(u.Score(local[3]),(<-out).(uint16))}
`,true,false,true,1},
  {"retained-method-value-private-immutable-local",`package main
type Receipt struct{ Price map[int]int }
func(r Receipt) Cost(k int)int{return r.Price[k]}
func worker(out chan any){out<-uint16(9)}
func main(){r:=Receipt{Price:map[int]int{2:13}};f:=r.Cost;out:=make(chan any,1);go worker(out);println(f(2),(<-out).(uint16))}
`,true,true,true,1},
  {"implicit-address-receiver-adapter-not-admitted",`package main
type Bucket struct{ Count int }
func(p *Bucket) Add(n int)int{p.Count+=n;return p.Count}
func worker(out chan any){out<-uint16(9)}
func main(){var p Bucket;local:=map[int]int{1:8};out:=make(chan any,1);go worker(out);println(p.Add(3),local[1],(<-out).(uint16))}
`,true,false,false,0},
  {"receiver-actually-passed-to-worker-stays-shared",`package main
type Count struct{ N int }
func(p *Count) Add(n int)int{p.N+=n;return p.N}
func worker(out chan int,p *Count){p.N+=5;out<-p.N}
func main(){p:=new(Count);local:=map[int]int{1:3};out:=make(chan int,1);go worker(out,p);v:=<-out;println(p.Add(2),v,local[1])}
`,false,false,true,1},
  {"same-actual-method-target-reached-by-worker-and-parent",`package main
type Count struct{ N int }
func(p *Count) Add(n int)int{p.N+=n;return p.N}
func worker(out chan int,p *Count){out<-p.Add(5)}
func main(){p:=new(Count);q:=new(Count);local:=map[int]int{1:3};out:=make(chan int,1);go worker(out,p);println(q.Add(2),<-out,local[1])}
`,false,false,true,2},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if ok!=row.paired{t.Fatal("actual immediate source method pairing differs",ok)}
  if ok&&len(edges)!=2*row.calls{t.Fatal("actual complete formation/call census differs",len(edges))}
  r:=prepareTypedIRParentRegion(p,q,row.empty)
  actualFormations,actualCalls:=0,0
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRMethodRef{actualFormations++}
   if i.Op==IRCall&&i.Callee!=0{actualCalls++}
   site:=typedIRParentRegionSite{f,block.ID,j};target:=edges[site]
   if target!=nil{
    if !targets[target]||target.Receiver==0{t.Fatal("method pair missing actual receiver target")}
    if r.owns(target)!=row.positive||(r.owns(f)||r.at(f,block.ID,j,i))!=row.positive{t.Fatal("actual method target or caller storage cut differs")}
    if f==p.Function(p.Entry){
     if (r.immediateMethodTarget(f,block.ID,j,i)==target)!=row.positive{t.Fatal("frozen-validator method certificate differs from actual ordinary mixed site")}
     if row.positive&&i.Op==IRMethodRef{
      if !r.value(f,i.Results[0]){t.Fatal("ordinary callable header not in private component")}
      if !typedIRRegionCommonValue(p.Types[f.Values[i.Inputs[0]].Type].Go,p.GoSizes,map[types.Type]bool{})&&!r.value(f,i.Inputs[0]){t.Fatal("ordinary reference-bearing receiver escaped private component")}
     }
    }
   }
   if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&r.at(f,block.ID,j,i){t.Fatal("ordinary method region captured worker/transport")}
  }}}
  if actualFormations==0||actualCalls==0{t.Fatal("missing actual lowered method evidence")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if err==nil||plan!=nil{t.Fatal("unsupported retained/adapted/shared method gained mixed carrier")}
   if err=emitTypedIR(p,q);err==nil{t.Fatal("unsupported actual mixed method emitted")}
   return
  }
  if r==nil||err!=nil||plan==nil||plan.region==nil{t.Fatal("checked local method and independent worker lost",err)}
  if row.name=="parent-method-global-map-independent-frozen-worker"{
   var seed,seen IRSymbolID
   for _,sy:=range p.Symbols[1:]{if !sy.Global||sy.Object==nil{continue};switch sy.Object.Name(){case "seed":seed=sy.ID;case "seen":seen=sy.ID}}
   if seed==0||seen==0||!plan.region.globalSlot(seen)||plan.region.globalSlot(seed)||plan.workerGlobals==nil||!plan.workerGlobals.allows(seed)||plan.workerGlobals.allows(seen){t.Fatal("actual independent ordinary method global/frozen worker partition lost")}
   workerFound:=false
   for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"&&plan.workerGlobals.frozen.root(f,seed){workerFound=true}}
   if !workerFound{t.Fatal("actual worker frozen root missing")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  marker:="crate::go_shared_memory::SharedPtr<"
  if row.empty{marker="crate::go_shared_empty_interface"}
  for _,s:=range []string{"crate::go_callable::Func<","_g_receiver","std::thread::spawn(move ||",marker}{
   if !strings.Contains(rs,s){t.Fatal("missing actual ordinary method/shared-worker emission "+s)}
  }
 })}
}
