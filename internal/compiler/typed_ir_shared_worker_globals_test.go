package compiler

import ("runtime";"strings";"testing")

// Exercise the real typed frontend against actual files. The separate target
// runs fresh neutral programs through Go and independent Rust debug/release.
func TestTypedIRSharedWorkerValueSnapshots(t *testing.T){
 rows:=[]struct{name,source string;count int}{
  {"named-array-and-owner",`package main
type Count uint32
type Pair [2]uint64
var size Count = 9
var pair = Pair{40, 7}
var total int
func worker(out chan any) {
 var never chan any
 select {case out <- size:case never <- Count(300):}
 select {case out <- pair:case never <- Pair{2,3}:}
}
func main(){
 total=31
 out:=make(chan any)
 go worker(out)
 total=total+10
 n:= (<-out).(Count)
 a:= (<-out).(Pair)
 println(n,a[0],a[1],total)
}
`,2},
  {"fresh-scalar-per-launch",`package main
type Number int
var value Number = 3
func main(){
 out:=make(chan any)
 value=17
 go func(){var never chan any;select{case out<-value:case never<-Number(50):}}()
 n:= (<-out).(Number)
 println(n)
}
`,1},
  {"wrong-parent-after-spawn",`package main
var n=8
func worker(out chan any){select{case out<-n:}}
func main(){out:=make(chan any);go worker(out);println((<-out).(int));n=11;println(n)}
`,0},
  {"worker-writes",`package main
var n=1
func worker(out chan any){n=3;out<-n}
func main(){out:=make(chan any);go worker(out);println((<-out).(int))}
`,0},
  {"root-address-escapes",`package main
var n=4
func worker(out chan any){out<-n}
func main(){p:=&n;*p=13;out:=make(chan any);go worker(out);println((<-out).(int))}
`,0},
  {"slice-is-not-a-snapshot",`package main
var n=[]int{8,9}
func worker(out chan any){out<-n[0]}
func main(){out:=make(chan any);go worker(out);println((<-out).(int))}
`,0},
  {"nested-reference",`package main
var n int=9
var r=[1]*int{&n}
func worker(out chan any){out<-*r[0]}
func main(){out:=make(chan any);go worker(out);println((<-out).(int))}
`,0},
  {"transitive-helper",`package main
var n=8
func get()int{return n}
func worker(out chan any){out<-get()}
func main(){out:=make(chan any);go worker(out);println((<-out).(int))}
`,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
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
   if row.count==0{
     if err==nil||shared!=nil||!strings.Contains(err.Error(),"global or external variable storage"){t.Fatalf("unexpected negative outcome: %v",err)}
     return
   }
   if err!=nil||shared==nil||shared.workerGlobals==nil{t.Fatalf("missing actual global partition: %v",err)}
   plan:=shared.workerGlobals.frozen;if len(plan.spawns)!=1{t.Fatal("unexpected number of source spawn sites")}
   for site,spawn:=range plan.spawns{
     if len(spawn.roots)!=row.count{t.Fatalf("got %d physical snapshots; want %d",len(spawn.roots),row.count)}
     e:=irRustEmitter{p:p,fn:site.owner,block:site.block,instructionIndex:site.at}
     if _,err=plan.snapshot(e,spawn.instruction);err!=nil{t.Fatal(err)}
     wrong:=spawn.instruction;wrong.Symbol=0
     if _,err=plan.snapshot(e,wrong);err==nil{t.Fatal("different spawn accepted")}
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(rs,"let __rg_frozen_array_")!=row.count||!strings.Contains(rs,"std::thread::spawn(move ||")||!strings.Contains(rs,"slot.store(__rg_frozen_array_0)"){t.Fatal("missing actual worker snapshot in emitted Rust")}
 })}
}
