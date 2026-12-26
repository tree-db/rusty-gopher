package compiler

import (
 "go/token"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRRegionChannelContainerAndMateriality(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"ordinary-parent-local-channel-slice-header-operations",`package main
func worker(c chan any){c<-int16(8)}
func main(){wire:=make(chan any,1);go worker(wire);s:=make([]chan int,2,4);t:=s;println(len(t),cap(t),len(s),cap(s),(<-wire).(int16))}
`,false},
  {"ordinary-local-boxed-send-compatible-channel-requires-identity-region",`package main
func worker(c chan any){c<-uint16(9)}
func main(){wire:=make(chan any,1);go worker(wire);local:=make(chan int,1);var a any=local;var b any=local;var other any=make(chan int,1);var nilCh chan int;var n any=nilCh;v,ok:=a.(chan int);println(a==b,a==other,n==nil,n==any(nilCh),ok,v==local,(<-wire).(uint16))}
`,false},
  {"compound-nonsend-channel-array-dynamic-box-held",`package main
type Bag [1]chan []int
func worker(c chan any){c<-uint16(5)}
func main(){wire:=make(chan any,1);go worker(wire);b:=Bag{make(chan []int,1)};var a any=b;println(a==a,(<-wire).(uint16))}
`,true},
  {"direct-channel-projection-from-nonsend-container-held",`package main
func worker(c chan any){c<-int16(6)}
func main(){wire:=make(chan any,1);go worker(wire);s:=make([]chan []int,1);s[0]=make(chan []int,1);v:=s[0];var a any=v;println(a==any(v),(<-wire).(int16))}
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
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic callable roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  entry:=p.Function(p.Entry)
  r:=prepareTypedIRParentRegion(p,q,true)
  actualOrdinary:=func(f *IRFunction,block IRBlockID,j int,i IRInstr)bool{return r.owns(f)||r.at(f,block,j,i)}
  counter,eq,mixedFormation:=0,0,0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if row.name=="compound-nonsend-channel-array-dynamic-box-held"&&i.Op==IRComposite&&len(i.Results)==1{
    t0:=p.Types[entry.Values[i.Results[0]].Type].Go
    if hit,valid:=typedIRRegionChannelShape(t0);hit&&!valid{
     for _,input:=range i.Inputs{ty:=p.Types[entry.Values[input].Type].Go;if _,direct:=types.Unalias(ty).Underlying().(*types.Chan);direct{
      mixedFormation++;if typedIRRegionOrdinaryEffect(p,entry,i)||actualOrdinary(entry,block.ID,j,i){t.Fatal("direct/compound channel formation incorrectly ordinary")}
     }}
    }
   }
   switch row.name{
   case "ordinary-parent-local-channel-slice-header-operations":
    if i.Op!=IRMake&&i.Op!=IRLen&&i.Op!=IRCap{continue}
    var typ types.Type
    if i.Op==IRMake&&len(i.Results)==1{typ=p.Types[entry.Values[i.Results[0]].Type].Go}
    if (i.Op==IRLen||i.Op==IRCap)&&len(i.Inputs)==1{typ=p.Types[entry.Values[i.Inputs[0]].Type].Go}
    if typ==nil{continue}
    hit,valid:=typedIRRegionChannelShape(typ);if !hit||valid{continue}
    counter++
    if !typedIRRegionOrdinaryEffect(p,entry,i)||!actualOrdinary(entry,block.ID,j,i){t.Fatal("prior ordinary compound-only container header effect lost")}
   case "ordinary-local-boxed-send-compatible-channel-requires-identity-region":
    if typedIRRegionChannelBoxMaterial(p,q,entry,i){
     counter++
     for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){
      typ:=p.Types[entry.Values[v].Type].Go
      if !typedIRSharedCarrierValue(typ,p.GoSizes,map[types.Type]bool{},false,true){t.Fatal("fixture depends on an otherwise unshared carrier type")}
     }
     if !actualOrdinary(entry,block.ID,j,i){t.Fatal("ordinary direct-channel material identity not retained")}
    }
    if i.Op==IRBinary&&(i.Token==token.EQL||i.Token==token.NEQ)&&len(i.Inputs)==2{
     iface:=true
     for _,v:=range i.Inputs{if _,ok:=typedIRRuntimeInterface(p.Types[entry.Values[v].Type].Go);!ok{iface=false}}
     if iface{eq++;if !actualOrdinary(entry,block.ID,j,i){t.Fatal("actual boxed local channel equality lost ordinary carrier")}}
    }
   case "compound-nonsend-channel-array-dynamic-box-held":
    if i.Op!=IRBox||len(i.Inputs)!=1{continue}
    typ:=p.Types[entry.Values[i.Inputs[0]].Type].Go
    if hit,valid:=typedIRRegionChannelShape(typ);!hit||valid{continue}
    counter++
    if !typedIRRegionOrdinaryEffect(p,entry,i)||actualOrdinary(entry,block.ID,j,i){t.Fatal("compound-only box eligibility bypassed actual shared component")}
   case "direct-channel-projection-from-nonsend-container-held":
    if i.Op!=IRLoad||len(i.Results)!=1||len(i.Places)!=1{continue}
    pl:=entry.Places[i.Places[0]]
    if pl.Kind!=IRPlaceIndex||pl.Base==0{continue}
    typ:=p.Types[entry.Values[i.Results[0]].Type].Go
    base:=p.Types[entry.Values[pl.Base].Type].Go
    hit,valid:=typedIRRegionChannelShape(base)
    if _,direct:=types.Unalias(typ).Underlying().(*types.Chan);!direct||!hit||valid{continue}
    counter++
    if typedIRRegionOrdinaryEffect(p,entry,i)||actualOrdinary(entry,block.ID,j,i){t.Fatal("direct nested channel identity projection incorrectly ordinary")}
   }
  }}
  if counter==0||row.name=="compound-nonsend-channel-array-dynamic-box-held"&&mixedFormation==0{t.Fatal("actual source control did not exercise intended operation and mixed formation")}
  if row.name=="ordinary-local-boxed-send-compatible-channel-requires-identity-region"&&(eq==0||r==nil||r.globalScope()&&len(r.globals)!=0){t.Fatal("fixture did not require ordinary local identity alone")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if err==nil||plan!=nil{t.Fatal("unsupported compound channel exposure acquired a complete carrier")}
   return
  }
  if err!=nil||plan==nil||plan.region==nil{t.Fatalf("ordinary container or identity region missing: %v",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,m:=range []string{"crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||","crate::go_channel::Chan<"}{if !strings.Contains(rs,m){t.Fatal("actual combined carrier missing "+m)}}
  if row.name=="ordinary-parent-local-channel-slice-header-operations"{
   if !strings.Contains(rs,"crate::go_memory::Slice<crate::go_channel::Chan<"){t.Fatal("actual ordinary local channel container renderer missing")}
  }else if !strings.Contains(rs,"crate::go_interface::InterfaceValue")||!strings.Contains(rs,".go_equal("){t.Fatal("actual ordinary local channel equality renderer missing")}
 })}
}
