package compiler
import ("go/types";"runtime";"strings";"testing")

func TestTypedIRExclusiveParentState(t *testing.T){
 rows:=[]struct{name,source string;want bool}{
  {"parent-local-cache-and-slice",`package main
var weights=[]int{6,4,8}
var cache=map[int]int{}
func score(i int)int{cache[i]+=weights[i];weights[i]++;return cache[i]}
func worker(c chan any){c<-int16(7)}
func main(){c:=make(chan any);go worker(c);a:=score(1);b:=score(1);println(a,b,(<-c).(int16))}
`,true},
  {"transitive-parent-config",`package main
var stages=[]uint32{3,7,11}
var marks=map[int]uint32{1:2}
func pulled(i int)uint32 {v:=stages[i]+marks[i];marks[i]=v;return v}
func project(i int)uint32{return pulled(i)+pulled(i)}
func send(c chan any){c<-uint8(15)}
func main(){c:=make(chan any);go send(c);println(project(1),(<-c).(uint8))}
`,true},
  {"global-visible-from-worker",`package main
var weights=[]int{6,4,8}
var cache=map[int]int{}
func score(i int)int{cache[i]+=weights[i];weights[i]++;return cache[i]}
func worker(c chan any){c<-int16(weights[1])}
func main(){c:=make(chan any);go worker(c);w:=(<-c).(int16);a:=score(1);b:=score(1);println(a,b,w)}
`,false},
  {"pointer-bearing-return-boundary",`package main
var weights=[]int{6,4,8}
var cache=map[int]int{}
func score(i int)int{cache[i]+=weights[i];weights[i]++;return cache[i]}
func leak()[]int{return weights}
func worker(c chan any){c<-int16(7)}
func main(){c:=make(chan any);go worker(c);a:=score(1);b:=score(1);println(a,b,leak()[1],(<-c).(int16))}
`,false},
  {"mixed-parent-and-frozen-worker",`package main
var weights=[]int{6,4,8}
var cache=map[int]int{}
func score(i int)int{cache[i]+=weights[i];weights[i]++;return cache[i]}
var workerCode int16=7
func worker(c chan any){c<-workerCode}
func main(){c:=make(chan any);go worker(c);a:=score(1);b:=score(1);println(a,b,(<-c).(int16))}
`,true},
  {"explicit-init-reenters",`package main
var weights=[]int{6,4,8}
var cache=map[int]int{}
func score(i int)int{cache[i]+=weights[i];weights[i]++;return cache[i]}
func init(){main()}
func worker(c chan any){c<-int16(7)}
func main(){c:=make(chan any);go worker(c);a:=score(1);b:=score(1);println(a,b,(<-c).(int16))}
`,false},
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

  h:=prepareTypedIRParentCalls(p,q)
  if !row.want{
   // An independent, older proof may still support a program. The test
   // is that none of these mixed/escaping roots acquire ordinary ownership.
   if h!=nil&&len(h.exclusive)!=0{t.Fatal("unconfined globals incorrectly owned by ordinary parent")}
   return
  }
  if h==nil||len(h.exclusive)!=2||p.Packages[1].InitFunction==0||!h.owns(p.Function(p.Packages[1].InitFunction)){t.Fatal("actual original initializer and both package state roots required")}
  mixed:=row.name=="mixed-parent-and-frozen-worker"
  if mixed&&len(h.mixedStartup)!=1||!mixed&&len(h.mixedStartup)!=0{t.Fatal("different mixed startup root census")}
  for _,id:=range p.Packages[1].Globals{
   obj,ok:=p.Symbols[id].Object.(*types.Var);if !ok||p.SourcePackage(1).Type.Scope().Lookup(obj.Name())!=obj{t.Fatal("different physical Go object")}
   if mixed&&obj.Name()=="workerCode"{if h.ordinaryGlobal(id)||!h.startupShared(id){t.Fatal("worker root must keep its independent carrier")};continue}
   if !h.ordinaryGlobal(id){t.Fatal("ordinary root missing")}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q);if err!=nil||plan==nil||plan.parentCalls==nil||len(plan.parentCalls.exclusive)!=2{t.Fatalf("selected shared/parent plan: %v",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if !strings.Contains(rs,"std::thread::spawn(move ||")||!strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface"){t.Fatal("worker lost its actual shared transport")}
  for _,id:=range p.Packages[1].Globals{
    e:=irRustEmitter{p:p};carrier:="crate::go_memory::Place<"
    if h.startupShared(id){
     if !mixed||!plan.workerGlobals.allows(id){t.Fatal("missing independently proven worker snapshot")}
     carrier="crate::go_shared_memory::SharedPlace<"
    }
    if !strings.Contains(rs,"pub static "+e.unqualified(id)+": "+carrier){t.Fatal("incorrect physical root carrier")}
  }
 })}
}
