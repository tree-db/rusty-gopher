package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRRegionChannelIdentityComposition(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"ordinary-region-local-channel-identity-with-nonsend-element",`package main
type Local chan []int
func worker(c chan any){c<-uint16(9)}
func main(){wire:=make(chan any,1);go worker(wire);local:=make(Local,2);var a any=local;var b any=local;var other any=make(Local,2);var nilLocal Local;var boxedNil any=nilLocal;v,ok:=a.(Local);println(a==b,a==other,boxedNil==nil,boxedNil==any(nilLocal),ok,v==local,len(local),cap(local),(<-wire).(uint16))}
`,false},
  {"ordinary-region-channel-direct-helper-directional-identity",`package main
type Box chan []int
func convert(c Box)(chan<- []int,<-chan []int){return c,c}
func worker(c chan any){c<-int16(4)}
func main(){wire:=make(chan any,1);go worker(wire);local:=make(Box,1);s,r:=convert(local);var a any=s;var b any=r;var named any=local;x,ok:=a.(chan<- []int);_,bad:=a.(<-chan []int);println(a==b,a==named,a==any(s),ok,bad,x==s,(<-wire).(int16))}
`,false},
  {"region-local-nonsend-channel-real-transport-remains-held",`package main
func worker(c chan any){c<-int16(5)}
func main(){wire:=make(chan any,1);go worker(wire);local:=make(chan []int,1);var a any=local;local<-[]int{8};println(a==any(local),(<-local)[0],(<-wire).(int16))}
`,true},
  {"ordinary-region-global-channel-header-identity-with-worker-snapshot",`package main
type Local chan int
var seed uint16=13
var local=make(Local,2)
var stored any=local
func worker(c chan any){c<-seed}
func main(){wire:=make(chan any,1);go worker(wire);var alias any=local;v,ok:=stored.(Local);println(stored==alias,ok,v==local,(<-wire).(uint16))}
`,false},
  {"region-global-channel-header-real-shared-transport-remains-held",`package main
var local=make(chan int,1)
var stored any=local
func worker(c chan any,d chan bool){v,ok:=(<-c).(chan int);d<-ok&&v!=nil}
func main(){wire:=make(chan any,1);d:=make(chan bool,1);go worker(wire,d);wire<-stored;println(<-d)}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inv.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{if err==nil||plan!=nil{t.Fatal("actual channel transport obtained ordinary identity-only carrier")};return}
  if err!=nil||plan==nil||plan.region==nil{t.Fatalf("missing ordinary/shared channel identity region: %v",err)}
  r:=plan.region;found:=false
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   owned:=r.owns(f)||r.at(f,block.ID,j,i)
   switch i.Op{
   case IRGo,IRGoClosure,IRChanSend,IRChanRecv,IRSelectCommit:
    if owned{t.Fatal("shared transport was granted identity-only ordinary renderer")}
   case IRBox:
    if len(i.Inputs)!=1{continue};source,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil{t.Fatal(e)}
    if _,ok:=types.Unalias(source).Underlying().(*types.Chan);ok{found=true;if !owned{t.Fatal("actual local channel box missing ordinary ownership")}}
   }
  }}}
  if !found{t.Fatal("missing actual channel dynamic identity operation")}
  if row.name=="ordinary-region-global-channel-header-identity-with-worker-snapshot"{
   ordinary:=0;snapshot:=false
   for _,id:=range p.Packages[1].Globals{obj,ok:=p.Symbols[id].Object.(*types.Var);if !ok{t.Fatal("missing actual package variable")}
    switch obj.Name(){
    case "local","stored":ordinary++;if !r.globalSlot(id)||plan.workerGlobals.allows(id){t.Fatal("ordinary channel/header became shared package root")}
    case "seed":snapshot=true;if r.globalSlot(id)||!plan.workerGlobals.allows(id){t.Fatal("independent worker snapshot lost")}
    }
   }
   if ordinary!=2||!snapshot{t.Fatal("missing actual global channel/header or worker root")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,want:=range []string{"crate::go_interface::InterfaceValue","crate::go_channel::Chan<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,want){t.Fatal("missing combined identity carrier "+want)}}
 })}
}
