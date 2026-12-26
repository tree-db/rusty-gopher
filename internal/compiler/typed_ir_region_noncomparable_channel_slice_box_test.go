package compiler

import(
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRRegionNoncomparableChannelSliceBox(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"ordinary-local-slice-of-channels-box-roundtrip",`package main
type Ports []chan int
func score()int{ports:=make(Ports,2);var x any=ports;copy,ok:=x.(Ports);if !ok{return -1};return len(copy)}
func worker(c chan any){c<-uint16(7)}
func main(){c:=make(chan any,1);go worker(c);println(score(),(<-c).(uint16))}
`,false},
  {"ordinary-slice-dynamic-equality-still-held",`package main
type Ports []chan int
func score()int{var ports Ports;var x any=ports;var y any=ports;if x==y{return 1};return 0}
func worker(c chan any){c<-uint16(7)}
func main(){c:=make(chan any,1);go worker(c);println(score(),(<-c).(uint16))}
`,true},
  {"boxed-channel-slice-transport-still-held",`package main
type Ports []chan int
func worker(in chan any,out chan int){ports,ok:=(<-in).(Ports);if !ok{out<-0}else{out<-len(ports)}}
func main(){in:=make(chan any,1);out:=make(chan int,1);go worker(in,out);var ports Ports;var x any=ports;in<-x;println(<-out)}
`,true},
  {"channel-slice-projection-still-held",`package main
type Ports []chan int
func score()int{ports:=make(Ports,1);var x any=ports;copy,ok:=x.(Ports);if ok&&copy[0]==nil{return 1};return 0}
func worker(c chan any){c<-uint16(7)}
func main(){c:=make(chan any,1);go worker(c);println(score(),(<-c).(uint16))}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  region:=prepareTypedIRParentRegion(p,q,true)
  var helper *IRFunction;boxes,asserts:=0,0
  for _,f:=range p.Functions{
   if obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func);ok&&obj.Name()=="score"{helper=f}
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    if !typedIRRegionCompoundChannelInterfaceEffect(p,f,i){continue}
    if i.Op==IRBox{
     src,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil||!typedIRRegionCompoundChannelSlice(src)||types.Comparable(src){t.Fatal("different actual noncomparable channel slice")}
     if !typedIRRegionChannelBoxMaterial(p,q,f,i){t.Fatal("actual noncomparable ordinary box material missing")}
     boxes++
    }
    if i.Op==IRTypeAssert{asserts++}
    if !row.refuse&&!(region.owns(f)||region.at(f,block.ID,j,i)){t.Fatal("actual independently ordinary box/assert ownership missing")}
   }}
  }
  if boxes==0{t.Fatal("actual channel-slice box test did not reach its intended shape")}
  if row.name!="ordinary-slice-dynamic-equality-still-held"&&asserts!=1{t.Fatal("actual channel-slice assertion test missing")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if err==nil&&plan!=nil{t.Fatal("real dynamic equality, transport or compound projection gained authority")}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("unsupported channel-slice effect emitted")}
   return
  }
  if err!=nil||plan==nil||plan.region==nil||helper==nil||!plan.region.owns(helper){t.Fatal("whole independent ordinary helper did not retain region",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  saw:=false
  for _,line:=range strings.Split(rs,"\n"){if strings.Contains(line,"BoxBuilder::<")&&strings.Contains(line,"Slice<"){
   if !strings.Contains(line,"comparable: false")||strings.Contains(line,".comparable(")||strings.Contains(line,".key_validator("){t.Fatal("noncomparable slice incorrectly gained comparison/key callbacks")}
   saw=true
  }}
  if !saw||!strings.Contains(rs,".assert_concrete::<")||!strings.Contains(rs,"crate::go_shared_empty_interface"){t.Fatal("actual checked ordinary box/assert or independent shared worker omitted")}
 })}
}
