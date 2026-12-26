package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRSharedCarrierAlternativeTransactions(t *testing.T){
 rows:=[]struct{name,source string;positive,legacyPartial,generic bool}{
  {"complete-legacy-frozen-worker-first",`package main
var seed uint16=3
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(uint16))}
`,true,false,false},
  {"legacy-snapshot-plus-private-slice-needs-full-region",`package main
var seed uint16=7
func worker(c chan any){c<-seed}
func main(){data:=[]int{4,9};c:=make(chan any,1);go worker(c);data[0]++;println(data[0],data[1],(<-c).(uint16))}
`,true,true,false},
  {"two-physical-parent-generic-instances-with-ordinary-state",`package main
var seed uint16=8
var data=[]int{4}
func score[T ~int|~int16](n T)int{data[0]+=int(n);return data[0]}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(score[int](2),score[int16](3),(<-c).(uint16))}
`,true,false,true},
  {"fallback-does-not-grant-worker-slice-transport",`package main
var seed uint16=7
func worker(c chan any,done chan uint16){v:=(<-c).([]int);done<-seed+uint16(v[0])}
func main(){data:=[]int{9};c:=make(chan any,1);done:=make(chan uint16,1);go worker(c,done);c<-data;println(<-done)}
`,false,false,false},
  {"fallback-does-not-ignore-later-worker-root-write",`package main
var seed uint16=8
func worker(c chan any){c<-seed}
func main(){data:=[]int{3,5};c:=make(chan any,1);go worker(c);v:=(<-c).(uint16);seed=9;println(data[1],v,seed)}
`,false,false,false},
  {"ordinary-generic-helper-cannot-read-frozen-root",`package main
var seed uint16=8
var data=[]int{4}
func score[T ~int|~int16](n T)int{data[0]+=int(n)+int(seed);return data[0]}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(score[int](2),score[int16](3),(<-c).(uint16))}
`,false,false,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable root",err)}
  q,err:=inv.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic callable root",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  ordinary:=prepareTypedIRParentRegion(p,q,true)
  if row.legacyPartial{
   calls:=prepareTypedIRParentCalls(p,q)
   maps:=prepareTypedIRParentMapsWithCalls(p,q,calls)
   old,ok:=prepareTypedIRWorkerGlobalsWithCalls(p,q,maps,calls)
   if !ok||old==nil{t.Fatal("actual old snapshot proof did not reach carrier validation")}
   owners:=map[*types.Package]bool{}
   for _,owner:=range p.Packages[1:]{owners[owner.Source.Type]=true}
   legacy,e:=validateTypedIRSharedCarrier(p,q,true,old,maps,calls,nil,owners,func(s string)(*typedIRSharedPointerPlan,error){return nil,fmt.Errorf("%s",s)})
   if e==nil||legacy!=nil{t.Fatal("partial legacy snapshot unexpectedly passed independent carrier validation")}
   if !ordinary.globalScope(){t.Fatal("actual unified region missing before fallback")}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if err==nil||plan!=nil{t.Fatal("unproved shared effect crossed independent validation")}
   return
  }
  if err!=nil||plan==nil||plan.workerGlobals==nil{t.Fatalf("missing independent actual carrier: %v",err)}
  src:=p.SourcePackage(1)
  seed:=src.Type.Scope().Lookup("seed");seedFound:=false
  for _,id:=range p.Packages[1].Globals{if p.Symbols[id].Object==seed{
   seedFound=true
   if !plan.workerGlobals.allows(id)||plan.region.globalSlot(id){t.Fatal("worker frozen root lost independent representation")}
  }}
  if !seedFound{t.Fatal("missing actual frozen root")}
  if row.legacyPartial||row.generic{
   if !plan.region.globalScope()||plan.parentCalls!=nil||plan.parentMaps!=nil{t.Fatal("region was mixed with legacy authorities")}
  }else if plan.region.globalScope(){t.Fatal("complete legacy carrier lost first preference")}
  if row.generic{
   obj:=src.Type.Scope().Lookup("score")
   frames:=map[*IRFunction]bool{};var body *ast.BlockStmt
   for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==obj{
    if !plan.region.owns(f){t.Fatal("actual generic instance not independently ordinary")}
    if body==nil{body=f.Body}else if f.Body!=body{t.Fatal("generic instances do not share actual lexical body")}
    frames[f]=true
   }}
   if len(frames)!=2||body==nil{t.Fatal("missing two actual physical generic instances")}
   for _,id:=range p.Packages[1].Globals{if p.Symbols[id].Object==src.Type.Scope().Lookup("data"){
    if !plan.region.globalSlot(id)||plan.workerGlobals.allows(id){t.Fatal("ordinary generic state lost independent representation")}
   }}
  }
  if row.name=="complete-legacy-frozen-worker-first"{
   // Deliberately remove one actual discovered inventory entry, then
   // check that a rejected candidate cannot repair/enroll it. Restore
   // immediately; malformed metadata is never emitted.
   var worker *IRFunction;var box IRInstr;count:=0
   for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==src.Type.Scope().Lookup("worker"){
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRBox{worker=f;box=i;count++}}}
   }}
   if count!=1{t.Fatal("missing actual shared box fixture")}
   bind,ok:=plan.interfaceBinding(worker,box);if !ok||bind.dynamic==0||!q.boxed[bind.dynamic]{t.Fatal("missing actual discovered dynamic descriptor")}
   probe:=func()*typedIRSharedPointerPlan{return &typedIRSharedPointerPlan{program:p,emptyInterface:true,interfaceSites:map[typedIRSharedInterfaceSite]typedIRSharedInterfaceBinding{}}}
   delete(q.boxed,bind.dynamic)
   typesBefore,dynamicBefore,methodsBefore,boxedBefore:=len(p.Types),len(q.dynamic),len(q.methods),len(q.boxed)
   check:=probe()
   accepted:=check.bindInterfaceSite(q,worker,box)
   changed:=typesBefore!=len(p.Types)||dynamicBefore!=len(q.dynamic)||methodsBefore!=len(q.methods)||boxedBefore!=len(q.boxed)||q.boxed[bind.dynamic]||len(check.interfaceSites)!=0
   q.boxed[bind.dynamic]=true
   if accepted||changed{t.Fatal("rejected candidate enrolled a removed actual box")}
   saved:=q.dynamic
   q.dynamic=nil
   for _,d:=range saved{if d.ID!=bind.dynamic{q.dynamic=append(q.dynamic,d)}}
   dynamicBefore=len(q.dynamic);boxedBefore=len(q.boxed);check=probe()
   accepted=check.bindInterfaceSite(q,worker,box)
   changed=typesBefore!=len(p.Types)||dynamicBefore!=len(q.dynamic)||methodsBefore!=len(q.methods)||boxedBefore!=len(q.boxed)||!q.boxed[bind.dynamic]||len(check.interfaceSites)!=0
   q.dynamic=saved
   if accepted||changed{t.Fatal("rejected candidate created a removed actual dynamic descriptor")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if !strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface")||!strings.Contains(rs,"let __rg_frozen_array_"){t.Fatal("independent actual worker carrier missing")}
  if (row.legacyPartial||row.generic)&&!strings.Contains(rs,"crate::go_memory::Slice<"){t.Fatal("ordinary local/package slice carrier missing")}
 })}
}
