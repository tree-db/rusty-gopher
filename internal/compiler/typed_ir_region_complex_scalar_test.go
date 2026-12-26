package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRRegionComplexScalarComposition(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"ordinary-complex-region-after-worker-local-helper-and-box",`package main
type Wide complex128
type Other complex128
func add(z Wide,n Wide)Wide{return z+n}
func worker(c chan any){c<-uint16(6)}
func main(){c:=make(chan any,1);go worker(c);z:=add(Wide(2+3i),Wide(1+4i));var a any=z;var b any=Wide(3+7i);var other any=Other(3+7i);x,ok:=a.(Wide);_,bad:=a.(Other);println(a==b,a==other,ok,bad,int(real(complex128(x))),int(imag(complex128(x))),(<-c).(uint16))}
`,false},
  {"region-complex-local-ieee-and-named-tag",`package main
type Wide complex128
func worker(c chan any){c<-int16(8)}
func main(){c:=make(chan any,1);go worker(c);zero:=float64(0);nan:=zero/zero;var a any=Wide(complex(nan,zero));var b any=Wide(complex(zero,-zero));var d any=Wide(complex(-zero,zero));v,ok:=a.(Wide);println(a==a,a!=a,b==d,ok,v==v,(<-c).(int16))}
`,false},
  {"region-complex-aggregate-held",`package main
func worker(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go worker(c);a:=[1]complex64{2+3i};println(int(real(a[0])),(<-c).(uint16))}
`,true},
  {"region-complex-worker-dynamic-transport-held",`package main
func worker(c chan any){c<-complex128(2+3i)}
func main(){c:=make(chan any,1);go worker(c);v,ok:=(<-c).(complex128);println(ok,int(real(v)))}
`,true},
  {"region-complex-parent-header-enters-channel-held",`package main
func worker(c chan any,done chan int){v,ok:=(<-c).(complex64);if ok{done<-int(real(v))}else{done<-0}}
func main(){c:=make(chan any,1);done:=make(chan int,1);go worker(c,done);var a any=complex64(4+5i);c<-a;println(<-done)}
`,true},
  {"region-complex-one-result-assertion-held",`package main
func worker(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go worker(c);var a any=complex64(2+3i);v:=a.(complex64);println(int(real(v)),(<-c).(uint16))}
`,true},
  {"ordinary-complex-global-membership-and-independent-frozen-worker",`package main
type Mark interface{Tag()}
type Value complex64
func(Value)Tag(){}
var seed uint16=11
var raw Value=Value(4+5i)
var stored Mark=raw
var erased any=stored
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);v,ok:=erased.(Value);m,tag:=erased.(Mark);println(ok,tag,stored==m,int(real(complex64(v))),int(imag(complex64(v))),(<-c).(uint16))}
`,false},
  {"ordinary-global-complex-and-channel-identities-compose-with-frozen-select",`package main
type Complex complex128
type Local chan int
var frozen uint32=17
var z Complex=2+4i
var local=make(Local,3)
var first any=z
var second any=local
func choose(a any,b any)any{return b}
func worker(c chan any){select{case c<-frozen:}}
func main(){wire:=make(chan any,1);go worker(wire);var copied any=z;v,ok:=first.(Complex);h,yes:=second.(Local);picked:=choose(first,second);y,got:=picked.(Local);println(copied==first,ok,int(real(complex128(v))),int(imag(complex128(v))),yes,h==local,got,y==h,len(y),cap(y),(<-wire).(uint32))}
`,false},
  {"global-complex-storage-read-by-worker-remains-held",`package main
type Number complex128
var raw Number=2+5i
var boxed any=raw
func worker(c chan any){c<-int(real(complex128(raw)))}
func main(){wire:=make(chan any,1);go worker(wire);x,ok:=boxed.(Number);println(ok,int(imag(complex128(x))),(<-wire).(int))}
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
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if err==nil&&plan!=nil{if ok,e:=typedIRRegionComplexScalars(p,plan,q);ok||e==nil{t.Fatal("unproved complex region admitted")}}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("unproved complex carrier emitted")};return
  }
  if err!=nil||plan==nil||plan.region==nil{t.Fatalf("missing actual ordinary/shared region: %v",err)}
  if ok,e:=typedIRRegionComplexScalars(p,plan,q);!ok||e!=nil{t.Fatalf("ordinary complex region profile refused: %v",e)}
  seenBox,seenAssert,seenWorker,seenChannel:=false,false,false,false
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRGo{
    if plan.region.owns(f)||plan.region.at(f,block.ID,j,i)||!typedIRGoArgumentsSendWithProfiles(p,f,i,plan,false)||typedIRGoArgumentsSendWithProfiles(p,f,i,plan,true){t.Fatal("actual direct spawn acquired ordinary or direct complex-channel transport")}
    if e:=typedIRGoWorkerGraphWithShared(p,p.Function(i.Symbol),false,false,b,plan);e!=nil{t.Fatal(e)}
    seenWorker=true
   }
   if i.Op==IRBox&&len(i.Inputs)==1{
    typ,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil{t.Fatal(e)}
    if _,ok:=types.Unalias(typ).Underlying().(*types.Chan);ok{
     if !plan.region.owns(f)&&!plan.region.at(f,block.ID,j,i){t.Fatal("actual channel identity box crossed region")}
     seenChannel=true
    }
   }
   if !typedIRComplexOrdinaryInterfaceSite(p,q,f,i){continue}
   if !plan.region.owns(f)&&!plan.region.at(f,block.ID,j,i){t.Fatal("complex dynamic site crossed region")}
   if i.Op==IRBox{seenBox=true};if i.Op==IRTypeAssert{seenAssert=true}
  }}}
  if !seenBox||!seenAssert||!seenWorker{t.Fatal("actual checked complex dynamic operations or shared worker missing")}
  if row.name=="ordinary-complex-global-membership-and-independent-frozen-worker"||row.name=="ordinary-global-complex-and-channel-identities-compose-with-frozen-select"{
   names:=map[string]bool{}
   seed:="seed"
   if row.name=="ordinary-complex-global-membership-and-independent-frozen-worker"{for _,s:=range []string{"raw","stored","erased"}{names[s]=true}}else{
    for _,s:=range []string{"z","local","first","second"}{names[s]=true};seed="frozen"
    if !seenChannel||len(plan.selectSites)==0{t.Fatal("missing actual ordinary channel identity and independent select")}
   }
   snapshot:=false
   for _,id:=range p.Packages[1].Globals{obj,ok:=p.Symbols[id].Object.(*types.Var);if !ok{t.Fatal("missing actual global object")}
    if names[obj.Name()]{if !plan.region.globalSlot(id)||plan.workerGlobals.allows(id){t.Fatal("ordinary package scalar/header crossed worker ownership")};delete(names,obj.Name())}
    if obj.Name()==seed{snapshot=true;if plan.region.globalSlot(id)||!plan.workerGlobals.allows(id){t.Fatal("missing independent frozen worker root")}}
   }
   if len(names)!=0||!snapshot{t.Fatal("missing actual ordinary or worker package roots")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,want:=range []string{"crate::go_complex_scalar::","crate::go_interface::InterfaceValue","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,want){t.Fatal("missing actual combined carrier "+want)}}
 })}
}
