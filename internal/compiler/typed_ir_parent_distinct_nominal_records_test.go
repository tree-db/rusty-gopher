package compiler

import (
 "go/types"
 "runtime"
 "slices"
 "strings"
 "testing"
)

func TestTypedIRParentDistinctNominalRecordLayouts(t *testing.T){
 p:=frozenArrayCheckedPhysicalCommand(t,`package main
type WorkerRecord struct{ Channel chan int }
type ParentRecord struct{ Channel chan int }
func worker(done chan any){var record WorkerRecord;copied:=record;_=copied;done<-uint16(5)}
func useParent(s []int)int{var record ParentRecord;copied:=record;_=copied;return s[0]+s[1]}
func main(){done:=make(chan any,1);go worker(done);s:=[]int{9,4};println(useParent(s),(<-done).(uint16))}
`)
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
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 pkg:=p.SourcePackage(1)
 actual:=func(name string)IRTypeID{
  typ,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName);if !ok{t.Fatal("missing actual nominal record "+name)}
  var id IRTypeID
  for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,typ.Type()){if id!=0{t.Fatal("different canonical record identity")};id=row.ID}}
  if id==0{t.Fatal("missing actual IR record "+name)};return id
 }
 a,c:=actual("WorkerRecord"),actual("ParentRecord")
 if a==c||p.Types[a].Kind!=IRTypeNamed||p.Types[c].Kind!=IRTypeNamed||p.Types[a].Underlying==0||p.Types[a].Underlying!=p.Types[c].Underlying||
   !types.Identical(p.Types[a].Go.Underlying(),p.Types[c].Go.Underlying()){t.Fatal("fixture does not exercise shared actual interned underlying shape")}
 common:=p.Types[a].Underlying
 for _,id:=range []IRTypeID{a,c}{deps,ok:=typedIRRegionTypeDependencies(p,id);if !ok||slices.Contains(deps,common)||len(deps)!=1{t.Fatal("nominal layout wrongly depends on separate underlying record declaration")}}
 blocked,ok:=typedIRRegionBlockedTypeClosure(p,map[IRTypeID]bool{a:true})
 if !ok||!blocked[a]||blocked[c]||blocked[common]{t.Fatal("one nominal record demoted another declaration with same shape")}
 conflicts:=map[IRTypeID]bool{}
 r:=prepareTypedIRParentRegionCandidate(p,q,true,conflicts)
 if r==nil||len(conflicts)!=0||r.record(a)||!r.record(c){t.Fatal("distinct actual nominal records falsely conflict")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.region.record(a)||!plan.region.record(c){t.Fatal("actual shared/ordinary nominal record layout lost",err)}
 var worker,parent *IRFunction
 for _,f:=range p.Functions{obj,_:=p.Symbols[f.Symbol].Object.(*types.Func);if obj==nil{continue};switch obj.Name(){case "worker":worker=f;case "useParent":parent=f}}
 if worker==nil||parent==nil||plan.region.owns(worker)||!plan.region.owns(parent){t.Fatal("independent actual parent slice helper incorrectly demoted")}
 entry:=p.Function(p.Entry);seenCall:=false
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  target,ok:=typedIRRegionDirectTarget(b,entry,i);if !ok||target!=parent{continue}
  if len(i.Inputs)!=1||!plan.region.at(entry,block.ID,j,i)||!plan.region.value(entry,i.Inputs[0]){t.Fatal("actual parent slice reference ABI lost")};seenCall=true
 }}
 if !seenCall{t.Fatal("actual unique parent invocation missing")}
 em:=irRustEmitter{p:p,interfaces:q,sharedPointers:plan}
 if em.memoryRecordName(a)==em.memoryRecordName(c){t.Fatal("actual generated record declaration identities collapsed")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 if !strings.Contains(string(p.Compiler.files["src/go/program.rs"]),"crate::go_memory::Slice<i64>"){t.Fatal("ordinary slice helper not emitted")}
}
