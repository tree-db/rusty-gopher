package compiler

import (
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRRegionComplexHeaderTransportIsolation(t *testing.T){
 rows:=[]struct{name,payload string;positive bool}{
  {"complex-header-local-integer-transport","uint16(9)",true},
  {"same-complex-header-actual-shared-transport","local",false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  source:=`package main
func worker(c chan any,done chan int){<-c;done<-7}
func main(){c:=make(chan any,1);done:=make(chan int,1);go worker(c,done);var local any=complex64(4+5i);c<-`+row.payload+`;v,ok:=local.(complex64);println(ok,int(real(v)),<-done)}
`
  p:=frozenArrayCheckedPhysicalCommand(t,source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inv.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic callable roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  entry:=p.Function(p.Entry)
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing actual dynamic origin inventory")}
  typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){t.Fatal("missing actual checked type")};return p.Types[id].Go}
  noComplex:=func(id IRTypeID){if typedIRContainsComplex(typ(id),map[types.Type]bool{}){t.Fatal("worker independently uses complex storage")}}
  worker:=0;reads,writes:=0,0
  for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==p.SourcePackage(1).Type.Scope().Lookup("worker"){
   worker++;noComplex(f.Signature)
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{noComplex(p.Symbols[id].Type)}}
   for _,v:=range f.Values[1:]{noComplex(v.Type)}
   for _,pl:=range f.Places[1:]{if pl.Kind!=IRPlaceBlank{noComplex(pl.Type)}}
   for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
    if i.Type!=0{noComplex(i.Type)}
    switch i.Op{case IRChanRecv:reads++;case IRChanSend:writes++}
   }}
  }}
  if worker!=1||reads!=1||writes!=1{t.Fatal("actual scalar-only worker did not receive/discard then signal")}
  wanted:=types.Type(types.Typ[types.Complex64]);if row.positive{wanted=types.Typ[types.Uint16]}
  r:=prepareTypedIRParentRegion(p,q,true)
  seenBox,seenSend:=0,0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRBox&&typedIRComplexOrdinaryInterfaceSite(p,q,entry,i){
    seenBox++
    if r.at(entry,block.ID,j,i)!=row.positive{t.Fatal("actual ordinary complex box did not reflect shared escape")}
   }
   if i.Op!=IRChanSend{continue}
   if len(i.Inputs)!=2{t.Fatal("missing actual parent payload")}
   seenSend++
   n:=o.rows[o.node(entry,i.Inputs[1])]
   if n==nil||n.top{t.Fatal("actual selected parent transport origin not known")}
   found:=0
   for id,set:=range n.tags{if !set||id==0{continue};d:=o.boxed[id];if d==nil||!types.Identical(d.Go,wanted){t.Fatal("different actual selected head tag")};found++}
   if found!=1||r.at(entry,block.ID,j,i)||r.value(entry,i.Inputs[1]){t.Fatal("actual transport payload tag or shared representation mismatch")}
  }}
  if seenBox!=1||seenSend!=1{t.Fatal("actual isolation fixtures missing complex box/shared send")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if err==nil||plan!=nil{t.Fatal("actual boxed complex escape admitted")}
   if err=emitTypedIR(p,q);err==nil{t.Fatal("actual boxed complex escape emitted")};return
  }
  if err!=nil||plan==nil||plan.region==nil{t.Fatalf("matched local complex case not supported: %v",err)}
  if ok,e:=typedIRRegionComplexScalars(p,plan,q);!ok||e!=nil{t.Fatal("matched ordinary local complex proof missing",e)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,m:=range []string{"crate::go_complex_scalar::","crate::go_interface::InterfaceValue","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,m){t.Fatal("missing combined actual emitted representation "+m)}}
 })}
}
