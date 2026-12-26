package compiler

import ("runtime";"strings";"testing")

// Source-only recurring composition of independently qualified ordinary
// carrier features. These fresh programs are not the prior native workload
// corpus. Verify that the actual combined compiler emits compatible source
// and does not reclassify an ordinary header as a worker payload.
func TestTypedIRSharedParentComposition(t *testing.T){
 rows:=[]struct{name,source string;parentState bool}{
  {"mixed-root-parent-and-selected-bool",`package main
type Tag int16
type Other int16
var workerCode Tag=12
var weights=[]int{3,8}
var memo=map[int]int{}
func score(i int)int{memo[i]+=weights[i];weights[i]++;return memo[i]}
func sender(c chan any){select{case c<-workerCode:}}
func main(){
 c:=make(chan any,1);go sender(c);value:=score(1)
 select{case got,ok:=<-c:if got==Tag(12)&&got!=Other(12){println(value,ok)}}
}
`,true},
  {"local-header-copy-with-selected-bool",`package main
type First interface{}
type Second interface{}
func sender(c chan any){c<-uint16(6)}
func main(){
 x:=int32(4);var a First=&x;var plain any=a;var b Second=plain
 p,ok:=b.(*int32);if ok{*p=7}
 c:=make(chan any,1);go sender(c)
 select{case got:=<-c:if got==uint16(6)&&got!=uint16(7){println(x,*p)}}
}
`,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local dynamic roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic method roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if err!=nil||plan==nil||plan.equal==nil||len(plan.equal.sites)!=2||len(plan.selectSites)==0{t.Fatalf("combined checked shared select/equality proof failed: %v",err)}
  if len(prepareTypedIRSharedBoolTemps(p,q).slots[p.Function(p.Entry)])==0{t.Fatal("missing actual private bool join")}
  if row.parentState{
   if plan.parentCalls==nil||len(plan.parentCalls.exclusive)!=2||plan.workerGlobals==nil||plan.workerGlobals.frozen==nil||len(plan.workerGlobals.frozen.spawns)!=1{t.Fatal("missing disjoint parent and worker state")}
  }else{
   if plan.headers()==nil||len(plan.headers().slots)<3{t.Fatal("missing ordinary pointer-header component across rebox")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  mapped:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"std::thread::spawn(move ||",".equal_concrete::<","crate::go_channel::select_ready_case("}{if !strings.Contains(mapped,marker){t.Fatal("missing emitted combined carrier: "+marker)}}
  if row.parentState{
   if !strings.Contains(mapped,"crate::go_memory::Place<crate::go_map::Map<")||!strings.Contains(mapped,"let __rg_frozen_array_"){t.Fatal("missing independent state/snapshot renderer")}
  }else if !strings.Contains(mapped,"crate::go_interface::InterfaceValue"){t.Fatal("missing local ordinary header renderer")}
 })}
}
