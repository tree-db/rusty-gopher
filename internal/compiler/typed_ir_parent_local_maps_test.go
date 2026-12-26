package compiler

import ("go/types";"runtime";"strings";"testing")

// Exercise the real typed frontend against actual files. The separate target
// runs fresh neutral programs through Go and independent Rust debug/release.
func TestTypedIRSharedParentLocalMaps(t *testing.T){
 rows:=[]struct{name,source string;count int}{
  {"owner-alias-across-launch",`package main
type Count uint32
type Ledger map[int]int
var cache = Ledger{2:9}
var signal Count = 8
func emit(ch chan any){ ch <- signal }
func main(){
 alias:=cache
 alias[2]=31
 ch:=make(chan any)
 go emit(ch)
 alias[2]=alias[2]+2
 v,ok:=cache[2]
 println((<-ch).(Count),v,ok)
}
`,1},
  {"local-map-detached-channel",`package main
func main(){
 m:=make(map[uint16]uint64)
 m[7]=21
 a:=m
 ch:=make(chan any)
 go func(){ch<-int32(-2)}()
 a[7]=a[7]+9
 println((<-ch).(int32),m[7])
}
`,0},
  {"disjoint-roots-two-workers",`package main
type Left uint32
type Right int64
var left Left = 19
var right Right = -5
var logbook = map[int]int{1:1}
func l(c chan any){c<-left}
func r(c chan any){c<-right}
func main(){
 alias:=logbook
 a:=make(chan any);b:=make(chan any)
 go l(a)
 right=-8
 go r(b)
 alias[1]=17
 println((<-a).(Left),(<-b).(Right),logbook[1])
}
`,2},
  {"worker-reads-map",`package main
var m=map[int]int{1:7}
func worker(c chan any){ c<-m[1] }
func main(){c:=make(chan any);go worker(c);println((<-c).(int))}
`,-1},
  {"closure-captures-alias",`package main
var m=map[int]int{1:7}
func main(){a:=m;c:=make(chan any);go func(){c<-a[1]}();println((<-c).(int))}
`,-1},
  {"map-in-channel-interface",`package main
var m=map[int]int{1:7}
func recv(c chan any,done chan int){ x:=(<-c).(map[int]int);done<-x[1] }
func main(){c:=make(chan any);done:=make(chan int);go recv(c,done);c<-m;println(<-done)}
`,-1},
  {"address-of-map-header",`package main
var m=map[int]int{1:7}
func worker(c chan any){c<-int(2)}
func main(){p:=&m;(*p)[1]=9;c:=make(chan any);go worker(c);println((<-c).(int),m[1])}
`,-1},
  {"map-with-reference-value",`package main
var n=9
var m=map[int]*int{1:&n}
func worker(c chan any){c<-int(2)}
func main(){c:=make(chan any);go worker(c);println((<-c).(int),*m[1])}
`,-1},
  {"map-escapes-to-unknown-call",`package main
var m=map[int]int{1:7}
func keep(a map[int]int)int{a[1]=12;return a[1]}
func worker(c chan any){c<-int(2)}
func main(){c:=make(chan any);go worker(c);println((<-c).(int),keep(m))}
`,-1},
  {"array-payload-not-in-scalar-family",`package main
var m=map[int]int{1:5}
func send(ch chan any){ch<-[2]int{3,4}}
func main(){c:=make(chan any);go send(c);x:=(<-c).([2]int);println(x[1],m[1])}
`,-1},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   err=lowerTypedIRInstances(p,b)
   if row.name=="closure-captures-alias"{
     if err==nil||!strings.Contains(err.Error(),"go closure capture is not a checked immutable Send value"){t.Fatalf("different lowering-stage map capture result: %v",err)}
     return
   }
   if err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if row.count<0{
     switch row.name{
     case "address-of-map-header":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       entry:=p.Function(p.Entry)
       w.op(entry,IRAddress,func(i IRInstr)bool{return len(i.Places)==1&&entry.Places[i.Places[0]].Symbol==w.globals["m"]})
       w.emit("crate::go_memory::Ptr<","crate::go_map::Map<")
       return
     case "map-with-reference-value":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m","n")
       w.op(w.r.census.init,IRAddress,func(i IRInstr)bool{return len(i.Places)==1&&w.r.census.init.Places[i.Places[0]].Symbol==w.globals["n"]})
       w.emit("crate::go_memory::Ptr<","crate::go_map::Map<")
       return
     case "map-escapes-to-unknown-call":
       // Actual keep is an independently checked direct source helper.
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       w.call(p.Function(p.Entry),w.fn("keep"),true)
       w.emit("crate::go_map::Map<")
       return
     case "array-payload-not-in-scalar-family":
       // The ordinary map region is separate from the independently
       // checked general shared array payload binding.
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       w.send(w.fn("send"),types.NewArray(types.Typ[types.Int],2),false,false,false,1)
       w.emit("crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface::boxed")
       return
     }
     if err==nil||shared!=nil{t.Fatalf("unexpected admission of map escape: %v",err)}
     return
   }
   if err!=nil||shared==nil||shared.parentMaps==nil{t.Fatalf("missing checked local map: %v",err)}
   m:=shared.parentMaps
   expectedCases:=1;if row.name=="disjoint-roots-two-workers"{expectedCases=2}
   if len(m.slots)==0||len(m.cases)!=expectedCases{t.Fatalf("bad map/Send inventory slots=%d, crossing concrete=%d",len(m.slots),len(m.cases))}
   for f,maps:=range m.values{if len(maps)>0&&f!=p.Function(p.Entry)&&!f.InitOwner{t.Fatal("map value outside entry/startup")}}
   for id:=range m.slots{
     e:=irRustEmitter{p:p,sharedPointers:shared}
     if e.slotCarrier(id)!="crate::go_memory::Place"{t.Fatal("local map received shared carrier")}
   }
   if row.name=="disjoint-roots-two-workers"{
     fr:=shared.workerGlobals.frozen
     if len(fr.workers)!=2||len(fr.spawns)!=2{t.Fatal("lost one of two workers")}
     unique:=map[IRSymbolID]bool{}
     for site,r:=range fr.spawns{
       if len(r.roots)!=1||unique[r.roots[0]]{t.Fatal("global snapshot wrongly shared between different workers")}
       unique[r.roots[0]]=true
       w:=p.Function(r.instruction.Symbol)
       if !fr.root(w,r.roots[0])||len(fr.workers[w])!=1||site.owner!=p.Function(p.Entry){t.Fatal("different worker/global source ownership")}
     }
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(rs,"crate::go_map::Map<")||!strings.Contains(rs,"crate::go_memory::Place<crate::go_map::Map<")||strings.Contains(rs,"SharedPlace<crate::go_map::Map<")||strings.Count(rs,"let __rg_frozen_array_")!=row.count{t.Fatal("wrong local map/snapshot source ownership")}
 })}
}
