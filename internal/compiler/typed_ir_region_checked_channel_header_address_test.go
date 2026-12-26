package compiler

import(
 "go/token"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRRegionCheckedChannelHeaderAddress(t *testing.T){
 rows:=[]struct{name,source string;refuse,field,address bool}{
  {"ordinary-local-channel-header-field-address",`package main
type Box struct{ C chan []int; N int }
func worker(out chan any){out<-uint16(7)}
func main(){out:=make(chan any,1);go worker(out);var b Box;ptr:=&b.C;println(ptr!=nil,(<-out).(uint16))}
`,false,true,true},
  {"ordinary-whole-local-channel-header-address",`package main
func worker(out chan any){out<-uint16(8)}
func main(){out:=make(chan any,1);go worker(out);var c chan []int;ptr:=&c;println(ptr!=nil,(<-out).(uint16))}
`,false,false,true},
  {"actual-worker-channel-header-address-transport-held",`package main
type Box struct{ C chan []int; N int }
func worker(out chan any,p *chan []int){if p!=nil{out<-uint16(1)}else{out<-uint16(0)}}
func main(){out:=make(chan any,1);var b Box;go worker(out,&b.C);println((<-out).(uint16))}
`,true,true,true},
  {"mixed-channel-field-value-projection-still-held",`package main
type Box struct{ C chan []int; N int }
func worker(out chan any){out<-uint16(9)}
func main(){out:=make(chan any,1);go worker(out);var b Box;println(b.C==nil,(<-out).(uint16))}
`,true,true,false},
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
  entry:=p.Function(p.Entry)
  r:=prepareTypedIRParentRegion(p,q,true)
  saw:=0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if row.address&&i.Op==IRAddress{
    if !typedIRRegionOrdinaryChannelAddress(p,entry,i)||!typedIRRegionOrdinaryEffect(p,entry,i){t.Fatal("actual checked channel-header place address not eligible")}
    if row.field!=(entry.Places[i.Places[0]].Kind==IRPlaceField){t.Fatal("actual field versus whole local place mismatch")}
    if r.at(entry,block.ID,j,i)==row.refuse{t.Fatal("actual address eligibility wrongly became independent ordinary ownership")}
    saw++
   }
   if !row.address&&i.Op==IRLoad&&len(i.Places)==1{
    place:=entry.Places[i.Places[0]]
    if place.Kind!=IRPlaceField{continue}
    ty:=p.Types[place.Type].Go;if _,ok:=types.Unalias(ty).Underlying().(*types.Chan);!ok{continue}
    if typedIRRegionOrdinaryEffect(p,entry,i){t.Fatal("mixed channel field load wrongly gained address permission")}
    saw++
   }
  }}
  if saw!=1{t.Fatalf("actual intended place operation count %d",saw)}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if err==nil&&plan!=nil{t.Fatal("actual worker-visible address or mixed field load gained storage authority")}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("unsupported shared/projection effect emitted")}
   return
  }
  if err!=nil||plan==nil||plan.region==nil{t.Fatal("independent ordinary channel-header address lost region",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{".address()","crate::go_memory::Ptr<","crate::go_shared_empty_interface"}{if !strings.Contains(rs,marker){t.Fatal("actual channel address/independent worker emission missing "+marker)}}
 })}
}

func TestTypedIRCompoundChannelComparableDAG(t *testing.T){
 // Forty levels with two references to the very same checked element
 // each turn. The physical type graph is linear; expanded paths are
 // exponential. Zero-length array fields need no runtime allocation.
 leaf:=types.NewChan(types.SendRecv,types.NewSlice(types.Typ[types.Int]))
 var tGo types.Type=types.NewArray(leaf,1)
 for j:=0;j<40;j++{
  shared:=types.NewArray(tGo,0)
  tGo=types.NewStruct([]*types.Var{types.NewField(token.NoPos,nil,"A",shared,false),types.NewField(token.NoPos,nil,"B",shared,false)},nil)
 }
 if !typedIRRegionCompoundChannelComparable(tGo,map[types.Type]bool{})||!typedIRRegionCompoundChannelValue(tGo){t.Fatal("valid repeated comparable channel type graph lost eligibility")}
 bad:=types.NewStruct([]*types.Var{types.NewField(token.NoPos,nil,"Good",tGo,false),types.NewField(token.NoPos,nil,"Bad",types.NewArray(types.NewMap(types.Typ[types.Int],types.Typ[types.Int]),0),false)},nil)
 if typedIRRegionCompoundChannelComparable(bad,map[types.Type]bool{}){t.Fatal("memoized traversal granted an actual incomparable leaf")}
}
