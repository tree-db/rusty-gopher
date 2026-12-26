package compiler

import ("go/types";"runtime";"strings";"testing")

// Fresh combined source assertions for the independently qualified parent
// startup, method membership, header and worker snapshot capabilities.
func TestTypedIRParentGlobalComposition(t *testing.T){
 rows:=[]struct{name,source string;headerFlow bool;ordinary []string}{
  {"methodful-state-and-blank-startup-with-worker-snapshot",`package main
type Tag interface{Mark()}
type Code uint16
func(Code)Mark(){}
var seed uint16=7
var token Code=11
var header Tag=token
var count uint16
var _=bump()
func bump()uint16{count+=3;return count}
func init(){count+=2}
func check(n uint16)uint16{
 var e any=header
 item,ok:=e.(Code)
 if !ok{return 0};if header!=Code(n){return 0}
 return uint16(item)+count+uint16(token)
}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(check(11),(<-c).(uint16))}
`,false,[]string{"token","header","count"}},
  {"entry-package-header-and-independent-local-pointer",`package main
type Tag interface{Mark()}
type Code uint16
func(Code)Mark(){}
var seed uint16=9
var header Tag=Code(seed)
func worker(c chan any){c<-seed}
func main(){
 p:=6;var local any=&p
 got,ok:=local.(*int);if !ok{return};*got+=4
 m:=map[int]int{1:p};m[1]++
 var e any=header
 tag,ok:=e.(Code);if !ok{return}
 c:=make(chan any,1);go worker(c);println(tag,p,m[1],(<-c).(uint16))
}
`,true,[]string{"header"}},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected callable root",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("membership is not invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  plan,err:=prepareTypedIRSharedPointers(p,q);if err!=nil||plan==nil||plan.workerGlobals==nil{t.Fatalf("missing combined parent/shared witness: %v",err)}
  pkg:=p.SourcePackage(1);if pkg==nil{t.Fatal("missing checked package")}
  actual:=map[string]IRSymbolID{}
  for _,id:=range p.Packages[1].Globals{
   v,ok:=p.Symbols[id].Object.(*types.Var);if !ok{t.Fatal("missing actual global origin")}
   if v.Name()=="_"{if row.headerFlow||!plan.parentCalls.blankGlobal(id)||plan.workerGlobals.allows(id){t.Fatal("blank startup destination became stored root")};continue}
   if pkg.Type.Scope().Lookup(v.Name())!=v{t.Fatal("global origin mismatch")}
   actual[v.Name()]=id
  }
  if actual["seed"]==0||!plan.workerGlobals.allows(actual["seed"]){t.Fatal("actual worker snapshot lost")}
  for _,name:=range row.ordinary{
   id:=actual[name];if id==0||plan.workerGlobals.allows(id){t.Fatal("ordinary state crossed worker boundary")}
   if row.headerFlow{if !plan.headers().globalSlot(id){t.Fatal("missing ordinary global header ownership")}}else if !plan.parentCalls.ordinaryGlobal(id){t.Fatal("missing ordinary startup/helper root")}
  }
  if row.headerFlow{
   if plan.headers().global==nil||len(plan.headers().values)==0{t.Fatal("global and independent local header components must coexist")}
  }else if plan.parentCalls==nil||!plan.parentCalls.owns(p.Function(p.Packages[1].InitFunction))||len(plan.parentCalls.blankGlobals)==0{
   t.Fatal("ordinary startup effect lost")
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,s:=range []string{"crate::go_interface::InterfaceValue","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,s){t.Fatalf("missing generated combined carrier %s",s)}}
 })}
}
