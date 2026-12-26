package compiler

import(
 "go/token"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRRegionCompoundBoxAndComplexMaterial(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"ordinary-compound-zero-channel-box-and-assert",`package main
type Bag [1]chan []int
func worker(wire chan any){wire<-uint16(7)}
func main(){wire:=make(chan any,1);go worker(wire);var b Bag;var a any=b;copied,ok:=a.(Bag);_=copied;println(ok,(<-wire).(uint16))}
`,false},
  {"ordinary-helper-compound-box-equality-map-key",`package main
type Bag [1]chan []int
func score()int{var a,b Bag;var x any=a;var y any=b;m:=make(map[any]int);m[x]=23;v,ok:=m[y];if x==y&&ok{return v};return -1}
func worker(wire chan any){wire<-uint16(7)}
func main(){wire:=make(chan any,1);go worker(wire);println(score(),(<-wire).(uint16))}
`,false},
  {"compound-channel-box-really-crosses-worker-held",`package main
type Bag [1]chan []int
func worker(wire chan any,done chan int){v,ok:=(<-wire).(Bag);_=v;if ok{done<-1}else{done<-0}}
func main(){wire:=make(chan any,1);done:=make(chan int,1);go worker(wire,done);var b Bag;var a any=b;wire<-a;println(<-done)}
`,true},
  {"ordinary-nonconstant-complex-startup-and-frozen-worker",`package main
var x float64=2
var z=complex(x,3)
var projection=real(z)
var frozen uint16=11
func worker(wire chan any){wire<-frozen}
func main(){wire:=make(chan any,1);go worker(wire);println(int(projection),int(imag(z)),(<-wire).(uint16))}
`,false},
  {"ordinary-helper-only-complex-material",`package main
func score(x float64)int{z:=complex(x,1);return int(real(z))}
func worker(wire chan any){wire<-uint16(9)}
func main(){wire:=make(chan any,1);go worker(wire);println(score(8),(<-wire).(uint16))}
`,false},
  {"worker-reaches-complex-helper-held",`package main
func score(x float64)int{z:=complex(x,1);return int(real(z))}
func worker(wire chan any){wire<-score(6)}
func main(){wire:=make(chan any,1);go worker(wire);println((<-wire).(int))}
`,true},
  {"worker-reads-complex-startup-held",`package main
var x float64=2
var z=complex(x,3)
func worker(wire chan any){wire<-int(real(z))}
func main(){wire:=make(chan any,1);go worker(wire);println((<-wire).(int))}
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
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected callable roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  entry:=p.Function(p.Entry)
  r:=prepareTypedIRParentRegion(p,q,true)
  if row.name=="ordinary-compound-zero-channel-box-and-assert"||row.name=="compound-channel-box-really-crosses-worker-held"{
   boxes,asserts:=0,0
   for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
    if !typedIRRegionCompoundChannelInterfaceEffect(p,entry,i){continue}
    if i.Op==IRBox{boxes++;if !typedIRRegionChannelBoxMaterial(p,q,entry,i){t.Fatal("checked compound ordinary box material identity missing")}}
    if i.Op==IRTypeAssert{asserts++}
    if !typedIRRegionOrdinaryEffect(p,entry,i){t.Fatal("compound-only actual box or assertion no longer eligible")}
    if r.at(entry,block.ID,j,i)==row.refuse{t.Fatal("actual compound ownership not checked independently of effect")}
   }}
   if boxes!=1||!row.refuse&&asserts!=1{t.Fatal("missing exact compound box/assertion")}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if err==nil&&plan!=nil{if ok,e:=typedIRRegionComplexScalars(p,plan,q);ok||e==nil{t.Fatal("unsupported worker component acquired complex region")}}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("unsupported actual worker component emitted")};return
  }
  if err!=nil||plan==nil||plan.region==nil{t.Fatal("actual ordinary compound/complex region discarded",err)}
  r=plan.region
  if row.name=="ordinary-nonconstant-complex-startup-and-frozen-worker"{
   if typedIRSharedChannelStartupNoWorkers(p)||!typedIRRegionStartupNoWorkers(p)||!r.globalScope(){t.Fatal("exact region-only scalar startup allowance missing")}
   owner:=p.SourcePackage(1);checkedNames:=map[string]bool{}
   for _,s:=range p.Symbols[1:]{obj,ok:=s.Object.(*types.Var);if !ok||!s.Global||owner.Type.Scope().Lookup(obj.Name())!=obj{continue}
    switch obj.Name(){
    case "x","z","projection":if !r.globalSlot(s.ID){t.Fatal("actual ordinary startup root left region",obj.Name())};checkedNames[obj.Name()]=true
    case "frozen":if r.globalSlot(s.ID)||!plan.workerGlobals.allows(s.ID){t.Fatal("actual worker frozen root lost its independent snapshot")};checkedNames[obj.Name()]=true
    }
   }
   if len(checkedNames)!=4{t.Fatal("actual initializer roots missing")}
  }
  if row.name=="ordinary-helper-only-complex-material"{
   found:=false
   for _,f:=range p.Functions{obj,_:=p.Symbols[f.Symbol].Object.(*types.Func);if obj==nil||obj.Name()!="score"{continue};found=true
    if !r.owns(f){t.Fatal("helper-local complex storage lost its ordinary region")}
    for _,ids:=range [][]IRSymbolID{f.Params,f.Results}{for _,id:=range ids{if typedIRComplexKind(p.Types[p.Symbols[id].Type].Go)!=types.Invalid{t.Fatal("fixture unexpectedly material through complex ABI")}}}
   }
   if !found{t.Fatal("actual scalar ABI helper missing")}
  }
  if row.name=="ordinary-helper-compound-box-equality-map-key"{
   var helper *IRFunction
   for _,f:=range p.Functions{obj,_:=p.Symbols[f.Symbol].Object.(*types.Func);if obj!=nil&&obj.Name()=="score"{if helper!=nil{t.Fatal("ambiguous helper")};helper=f}}
   if helper==nil||!r.owns(helper){t.Fatal("compound key helper lost ordinary ownership")}
   boxes,equality,stores,lookups:=0,0,0,0
   for _,block:=range helper.Blocks[1:]{for j,i:=range block.Instrs{
    if i.Op==IRBox&&typedIRRegionCompoundChannelInterfaceEffect(p,helper,i){
     if !typedIRRegionChannelBoxMaterial(p,q,helper,i)||!(r.owns(helper)||r.at(helper,block.ID,j,i)){t.Fatal("ordinary compound box material/ownership missing")};boxes++
    }
    if i.Op==IRBinary&&i.Token==token.EQL&&len(i.Inputs)==2{
     a,_:=irInterfaceValueType(p,helper,i.Inputs[0]);b,_:=irInterfaceValueType(p,helper,i.Inputs[1])
     if _,ok:=typedIRRuntimeInterface(a);ok{if _,yes:=typedIRRuntimeInterface(b);yes{equality++}}
    }
    if i.Op==IRMapLookup{lookups++}
    if i.Op==IRStore{for _,id:=range i.Places{if helper.Places[id].Kind==IRPlaceIndex{stores++}}}
   }}
   if boxes!=2||equality!=1||stores!=1||lookups!=1{t.Fatalf("missing actual compound box/equality/map effects: %d %d %d %d",boxes,equality,stores,lookups)}
  }
  if strings.Contains(row.name,"complex"){
   if ok,e:=typedIRRegionComplexScalars(p,plan,q);!ok||e!=nil{t.Fatal("separate actual complex carrier validation refused",e)}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if row.name=="ordinary-compound-zero-channel-box-and-assert"{
   if !strings.Contains(rs,"crate::go_interface::BoxBuilder")||!strings.Contains(rs,".assert_concrete::<")||!strings.Contains(rs,".same("){t.Fatal("actual aggregate ordinary box/assertion identity missing")}
  }else if row.name=="ordinary-helper-compound-box-equality-map-key"{
   for _,part:=range []string{"crate::go_interface::BoxBuilder",".same(",".go_equal(",".map_key_validate()",".put(",".lookup(","crate::go_shared_empty_interface"}{if !strings.Contains(rs,part){t.Fatalf("actual helper or independent shared transport emission missing %s",part)}}
  }else if !strings.Contains(rs,"crate::go_complex_scalar::C128"){t.Fatal("separate actual complex renderer missing")}
 })}
}
