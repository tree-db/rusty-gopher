package compiler

import ("go/types";"runtime";"strings";"testing")

// Fresh composition controls for the shared package-root graph. The
// ordinary certificate covers both actual startup and entry sites,
// preserves aliases across those frames, and never changes the existing
// frozen worker snapshot/write-boundary rule.
func TestTypedIRParentGlobalRegion(t *testing.T){
 rows:=[]struct{name,source string;ordinary,helpers []string;blank,refuse,noRegion bool}{
  {"global-parent-slice-pointer-header-and-map-helper",`package main
var seed uint16=7
var numbers=[]int{2,5}
var pointer=&numbers[1]
var header any=pointer
var tally=map[int]int{1:3}
func adjust(delta int)int{p,ok:=header.(*int);if !ok{return 0};*p+=delta;tally[1]+=numbers[1];return tally[1]}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);v:=adjust(4);println(v,numbers[1],(<-c).(uint16))}
`,[]string{"numbers","pointer","header","tally"},[]string{"adjust"},false,false,false},
  {"global-mixed-startup-blank-rhs-explicit-init-and-view",`package main
var seed uint16=9
var slots=[2]int{3,8}
var ptr=&slots[0]
var counters=map[int]int{3:int(seed)}
var _=bump()
func bump()int{*ptr+=2;counters[3]*=*ptr;return counters[3]}
func init(){*ptr+=4;counters[3]+=*ptr}
func update(n int)int{*ptr+=n;return counters[3]+*ptr}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);v:=update(2);println(v,slots[0],counters[3],(<-c).(uint16))}
`,[]string{"slots","ptr","counters"},[]string{"bump","update"},true,false,false},
  {"global-private-record-projection-and-direct-reference-argument",`package main
type Record struct{Value int;Other []int}
var seed uint16=4
var holder=Record{Value:2,Other:[]int{5}}
var alias=&holder.Value
func modify(x *int)int{*x+=holder.Other[0];return *x}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);v:=modify(alias);println(v,holder.Value,holder.Other[0],(<-c).(uint16))}
`,[]string{"holder","alias"},[]string{"modify"},false,false,false},
  {"global-parent-alias-mixed-implicit-and-spread-directional-slice",`package main
type Left []int
type Right []int
var seed uint16=8
var numbers=[]int{3,7}
var ptr=&numbers[1]
func choose(values ...any)any{return values[1]}
func worker(c chan any){c<-seed}
func main(){
 wire:=make(chan any,1);go worker(wire)
 implicit:=choose(map[int]int{1:4},Left{*ptr})
 args:=[]any{map[int]int{2:5},Left{numbers[0]}}
 spread:=choose(args...)
 var other any=Right{9}
 println(implicit==other,spread==other,*ptr,numbers[0],(<-wire).(uint16))
}
`,[]string{"numbers","ptr"},[]string{"choose"},false,false,false},
  {"global-worker-direct-slice-remains-unproved",`package main
var values=[]int{5,8}
func worker(c chan any){c<-values[0]}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int))}
`,nil,nil,false,true,true},
  {"global-pointer-header-actually-enters-channel",`package main
var n=5
var ptr=&n
var header any=ptr
func worker(c chan any,done chan int){x:=<-c;p,ok:=x.(*int);if ok{done<-*p}else{done<-0}}
func main(){c:=make(chan any,1);done:=make(chan int,1);go worker(c,done);c<-header;println(<-done)}
`,nil,nil,false,true,true},
  {"global-startup-pointer-aliases-frozen-worker-root",`package main
var seed uint16=5
var ptr=&seed
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(*ptr,(<-c).(uint16))}
`,nil,nil,false,true,true},
  {"global-parent-helper-mixes-frozen-root-and-map",`package main
var seed uint16=8
var m=map[int]int{1:4}
func update()int{m[1]+=int(seed);return m[1]}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(update(),(<-c).(uint16))}
`,nil,nil,false,true,true},
  {"global-frozen-worker-root-later-write-remains-refused",`package main
var seed uint16=5
var m=map[int][]int{1:[]int{8}}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);observed:=(<-c).(uint16);seed=9;println(m[1][0],observed,seed)}
`,nil,nil,false,true,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  census,ok:=typedIRRegionGlobalRoots(p,p.SourcePackage(1))
  if !ok||census==nil||len(census.roots)==0{t.Fatal("checked package root census lost")}
  r:=prepareTypedIRParentRegion(p,q,true)
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if row.noRegion&&r!=nil{t.Fatal("actual transported or shared-owner alias accepted as ordinary")}
   if err==nil||plan!=nil{t.Fatal("unproved cross-worker package storage emitted")}
   return
  }
  if r==nil||!r.globalScope()||plan==nil||err!=nil||!plan.region.globalScope(){t.Fatalf("missing checked mixed global region: %v",err)}
  r=plan.region
  actual:=map[string]IRSymbolID{}
  var blank IRSymbolID
  for _,id:=range p.Packages[1].Globals{
   v,ok:=p.Symbols[id].Object.(*types.Var);if !ok{t.Fatal("missing checked global origin")}
   if v.Name()=="_"{blank=id;continue};actual[v.Name()]=id
  }
  if actual["seed"]==0||r.globalSlot(actual["seed"])||!plan.workerGlobals.allows(actual["seed"]){t.Fatal("worker root snapshot lost")}
  for _,name:=range row.ordinary{if actual[name]==0||!r.globalSlot(actual[name])||plan.workerGlobals.allows(actual[name]){t.Fatal("wrong ordinary global component",name)}}
  owners:=map[string]*IRFunction{}
  for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil{owners[f.Decl.Name.Name]=f}}
  for _,name:=range row.helpers{if owners[name]==nil||!r.owns(owners[name]){t.Fatal("missing ordinary transitive helper",name)}}
  startup,entry:=false,false
  for site,i:=range r.sites{
   if !r.at(site.f,site.b,site.j,i){t.Fatal("actual ordinary site identity lost")}
   if site.f==r.census.init{startup=true};if site.f==r.entry{entry=true}
   switch i.Op{case IRGo,IRGoClosure,IRChanSend,IRChanRecv,IRSelectCommit:t.Fatal("transport site acquired ordinary carrier")}
  }
  if !startup||!entry{t.Fatal("ordinary startup and entry component evidence missing")}
  checkedLocal:=false
  for _,id:=range r.entry.Locals{if r.slot(r.entry,id){checkedLocal=true;if r.slot(r.census.init,id){t.Fatal("entry-local slot granted to different startup frame")}}}
  if !checkedLocal{t.Fatal("missing actual mixed-frame local-slot boundary")}
  if row.blank{
   if blank==0||!r.blankGlobal(blank)||plan.workerGlobals.allows(blank)||len(r.census.explicit)!=1||!r.startupShared(actual["seed"]){t.Fatal("blank/explicit init and startup shared-scalar cut missing")}
   for f:=range r.census.explicit{if !r.owns(f){t.Fatal("actual explicit init helper lost")}}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,want:=range []string{"crate::go_memory::Place<","crate::go_shared_memory::SharedPlace<","std::thread::spawn(move ||"}{if !strings.Contains(rs,want){t.Fatal("missing actual combined carrier "+want)}}
 })}
}
