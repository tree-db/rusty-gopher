package compiler
import ("go/types";"runtime";"strings";"testing")

func TestTypedIRMixedParentSnapshotState(t *testing.T){
 rows:=[]struct{name,source string;roots int}{
  {"startup-value-dependency-with-worker-snapshot",`package main
var code uint16=8
var weights=[]uint16{code,3}
var cache=map[int]uint16{0:code}
func score(i int)uint16{cache[i]+=weights[i];weights[i]++;return cache[i]}
func deliver(c chan any){c<-code}
func main(){c:=make(chan any,1);go deliver(c);println(score(0),score(0),(<-c).(uint16))}
`,1},
  {"mixed-two-disjoint-snapshots",`package main
type Pair [2]int16
var token uint16=11
var pair=Pair{-4,9}
var values=[]int{2,7}
var memo=map[int]int{}
func revise(i int)int{memo[i]+=values[i];values[i]++;return memo[i]}
func left(c chan any){c<-token}
func right(c chan any){c<-pair}
func main(){
 a:=make(chan any,1);b:=make(chan any,1)
 token=13;pair=Pair{-6,10}
 go left(a);go right(b)
 x:=revise(1);y:=revise(1)
 k:=(<-a).(uint16);p:=(<-b).(Pair)
 println(k,p[0],p[1],x,y)
}
`,2},
  {"helper-touches-worker-root-before-launch",`package main
var code int16=4
var values=[]int{1,7}
var memo=map[int]int{}
func revise(i int)int{memo[i]+=values[i];code++;return memo[i]}
func deliver(c chan any){c<-code}
func main(){v:=revise(1);c:=make(chan any,1);go deliver(c);println(v,(<-c).(int16))}
`,0},
  {"later-synchronized-write-is-not-a-frozen-snapshot",`package main
var code int16=4
var values=[]int{1,7}
var memo=map[int]int{}
func revise(i int)int{memo[i]+=values[i];return memo[i]}
func deliver(c chan any,g chan bool){<-g;c<-code}
func main(){c:=make(chan any,1);gate:=make(chan bool,1);go deliver(c,gate);v:=revise(1);code=9;gate<-true;println(v,(<-c).(int16))}
`,0},
  {"startup-worker-global-address-is-not-a-value",`package main
var code int16=4
var link=&code
var values=[]int{1,7}
var memo=map[int]int{}
func revise(i int)int{memo[i]+=values[i];return memo[i]+int(*link)}
func deliver(c chan any){c<-code}
func main(){v:=revise(1);c:=make(chan any,1);go deliver(c);println(v,(<-c).(int16))}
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
   plan,err:=prepareTypedIRSharedPointers(p,q)
   if row.roots==0{if err==nil||plan!=nil{t.Fatal("unproved shared root effect granted")};return}
   if err!=nil||plan==nil||plan.parentCalls==nil||plan.workerGlobals==nil||plan.workerGlobals.frozen==nil{t.Fatalf("missing checked mixed state effect partition: %v",err)}
   h,w:=plan.parentCalls,plan.workerGlobals
   if len(h.exclusive)!=2||len(h.mixedStartup)!=row.roots||len(w.roots)!=row.roots||len(w.frozen.spawns)!=row.roots||!h.owns(p.Function(p.Packages[1].InitFunction)){t.Fatal("different actual mixed root/spawn census")}
   seen:=map[IRSymbolID]bool{}
   for _,spawn:=range w.frozen.spawns{
    if len(spawn.roots)!=1{t.Fatal("each actual worker needs its own root, not all shared state")}
    id:=spawn.roots[0]
    if seen[id]||h.ordinaryGlobal(id)||!h.startupShared(id)||!w.allows(id){t.Fatal("wrong disjoint snapshot identity")}
    seen[id]=true
   }
   for _,id:=range p.Packages[1].Globals{
    obj,ok:=p.Symbols[id].Object.(*types.Var);if !ok||p.SourcePackage(1).Type.Scope().Lookup(obj.Name())!=obj{t.Fatal("different actual package object")}
    if h.ordinaryGlobal(id)==w.allows(id){t.Fatal("root must have exactly one physical carrier")}
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(rs,"std::thread::spawn(move ||")||!strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface"){t.Fatal("missing actual spawned transport")}
   for _,id:=range p.Packages[1].Globals{
    e:=irRustEmitter{p:p};carrier:="crate::go_memory::Place<"
    if w.allows(id){carrier="crate::go_shared_memory::SharedPlace<"}
    if !strings.Contains(rs,"pub static "+e.unqualified(id)+": "+carrier){t.Fatal("different emitted root representation")}
   }
 })}
}
