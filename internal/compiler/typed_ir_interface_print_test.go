package compiler

import (
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRInterfaceHeaderDiagnostic(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"ordinary-interface-header-diagnostic-relations",`package main
type Node struct{N int}
type Mark interface{Mark()}
func(*Node)Mark(){}
type Zero struct{}
type Wrap struct{P *Node}
func main(){
 var absent any
 var p *Node
 var nilPtr any=p
 x:=&Node{1};y:=&Node{2}
 var x1 any=x;var x2 any=x;var y1 any=y
 var label Mark=x;var labelAsAny any=label
 var scalar any=uint32(12345);scalarCopy:=scalar
 var slice []int;var nilSlice any=slice
 var nilMap map[int]int;var m0 any=nilMap
 m:=make(map[int]int);var m1 any=m;var m2 any=m
 var nilChan chan int;var c0 any=nilChan
 channel:=make(chan int,2);var c1 any=channel;var c2 any=channel
 z:=&Zero{};var z1 any=z;var z2 any=z
 var w1 any=Wrap{x};var w2 any=Wrap{x};var wn any=Wrap{}
 var a1 any=[1]*Node{x};var a2 any=[1]*Node{x};var an any=[1]*Node{}
 println("nil-and-typed",absent,nilPtr)
 println("direct-pointer",x1,x2,y1)
 println("type-view",label,labelAsAny,x1)
 println("scalar-copy",scalar,scalarCopy)
 println("nil-slice",nilSlice)
 println("map-header",m0,m1,m2)
 println("channel-header",c0,c1,c2)
 println("zero-pointer",z1,z2)
 println("wrapped-pointer",w1,w2,wn)
 println("array-pointer",a1,a2,an)
}
`,false},
  {"shared-interface-header-diagnostic-relations",`package main
func worker(c chan any,p *int){
 var a any=p;c<-a;c<-p
 var nilP *int;c<-nilP;c<-nil
 u:=any(uint16(19));println("worker-copy",u,u);c<-u;c<-u
}
func main(){
 n:=4;wire:=make(chan any,6);go worker(wire,&n)
 a:=<-wire;b:=<-wire
 typedNil:=<-wire;absent:=<-wire
 first:=<-wire;second:=<-wire
 println("shared-pointer",a,b)
 println("shared-nil",absent,typedNil)
 println("shared-copy",first,second)
}
`,false},
  {"mixed-ordinary-and-shared-interface-header-diagnostic-relations",`package main
func worker(c chan any){c<-uint16(23)}
func main(){
 wire:=make(chan any,1);go worker(wire)
 m:=map[int]int{1:2};var a any=m;var localCopy any=a
 println("ordinary-map",a,localCopy)
 got:=<-wire;sharedCopy:=got
 println("shared-scalar",got,sharedCopy)
}
`,false},
  {"interface-header-direct-callable-held",`package main
func main(){var f func();var a any=f;println("direct-callable",a)}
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
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if !typedIRInterfaceHeaderPrintScope(p,q){t.Fatal("fixture lost actual ordinary interface diagnostic scope")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if err!=nil{t.Fatal(err)}
  ordinaryPrints,sharedPrints,checkedOperands,diagnosticRefusals:=0,0,0,0
  sampledShared,unprovedShared:=0,0
  // Directly audit the actual diagnostic emitter at each checked print
  // site. Other ordinary emitter setup can legitimately intern unrelated
  // types, so do not mistake that for diagnostic planner mutation.
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("println"){continue}
   local:=irRustEmitter{p:p,fn:f,interfaces:q,sharedPointers:plan,block:block.ID,instructionIndex:j}
   if plan!=nil&&(plan.parentCalls.owns(f)||plan.region.owns(f)){local.sharedPointers=nil}
   if local.sharedPointers!=nil{local.parentHeader=plan.headers().site(f,block.ID,j,i.Op);if plan.region.at(f,block.ID,j,i){local=local.parentOrdinaryRegion()}}
   actual:=false
   for _,v:=range i.Inputs{typ,e:=irInterfaceValueType(p,f,v);if e!=nil{t.Fatal(e)}
    if _,ok:=typedIRRuntimeInterface(typ);!ok{continue}
    actual=true;checkedOperands++
    beforeTypes,beforeDynamic,beforeMethods,beforeBoxed:=len(p.Types),len(q.dynamic),len(q.methods),len(q.boxed)
    expr,diagnosticErr:=local.interfaceHeaderPrintOperand(v,f.Values[v].Type)
    if beforeTypes!=len(p.Types)||beforeDynamic!=len(q.dynamic)||beforeMethods!=len(q.methods)||beforeBoxed!=len(q.boxed){t.Fatal("actual diagnostic operand emission changed completed inventory")}
    if row.refuse{
     if diagnosticErr==nil||!strings.Contains(diagnosticErr.Error(),"builtin interface diagnostic direct callable"){t.Fatal("unsupported direct callable diagnostic not precisely refused",diagnosticErr)}
     diagnosticRefusals++
    }else if diagnosticErr!=nil||!strings.Contains(expr,"crate::go_interface::diagnostic_header_bytes"){t.Fatal("actual interface diagnostic operand refused",diagnosticErr)}
   }
   if !actual{continue}
   if row.name=="shared-interface-header-diagnostic-relations"{
    // Keep the original measured experimental source. The current
    // conservative proof still accepts the worker's same sampled
    // header; independent received headers have unproved mixed
    // direct/indirect origins and are explicitly held.
    err:=local.interfaceHeaderPrintCallScope(i)
    if f.Symbol==p.Entry{
     if err==nil||!strings.Contains(err.Error(),"independent indirect storage relation not proved"){t.Fatal("independent mixed received headers not specifically held",err)}
     unprovedShared++
    }else{
     if err!=nil{t.Fatal("same sampled worker header copy incorrectly held",err)}
     sampledShared++
    }
   }
   if local.sharedPointers==nil{ordinaryPrints++}else{sharedPrints++}
  }}}
  if ordinaryPrints+sharedPrints==0||checkedOperands==0{t.Fatal("actual checked builtin diagnostic interface operands missing")}
  if row.refuse{
   if diagnosticRefusals!=checkedOperands{t.Fatal("actual refused diagnostic operand not audited")}
   if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"builtin interface diagnostic direct callable"){t.Fatal("unsupported direct callable diagnostic not precisely refused",err)}
   return
  }
  switch row.name{
  case "ordinary-interface-header-diagnostic-relations":if ordinaryPrints!=10||sharedPrints!=0||plan!=nil{t.Fatal("actual ordinary diagnostic sites mismatch")}
  case "shared-interface-header-diagnostic-relations":if ordinaryPrints!=0||sharedPrints!=4||plan==nil{t.Fatal("actual shared diagnostic sites mismatch")}
  case "mixed-ordinary-and-shared-interface-header-diagnostic-relations":if ordinaryPrints!=1||sharedPrints!=1||plan==nil||plan.region==nil{t.Fatal("actual mixed diagnostic sites lack independent representation")}
  }
  if row.name=="shared-interface-header-diagnostic-relations"{
   if sampledShared!=1||unprovedShared!=3{t.Fatalf("actual shared sampled versus independent guard count %d/%d",sampledShared,unprovedShared)}
   if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"independent indirect storage relation not proved"){t.Fatal("unproved mixed diagnostic command emitted or differently refused",err)}
   return
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_interface::diagnostic_header_bytes",".interface_diagnostic_data_address()",".diagnostic_payload_address()"}{if !strings.Contains(rs,marker){t.Fatal("actual header diagnostic renderer missing "+marker)}}
 })}
}
