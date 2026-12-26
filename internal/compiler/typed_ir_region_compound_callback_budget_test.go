package compiler

import(
 "fmt"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRCompoundChannelCallbackExpansionBudget(t *testing.T){
 rows:=[]struct{name string;depth int;refuse bool}{
  {"bounded-comparable-channel-callback",3,false},
  {"expanded-repeated-field-callback-held",10,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  var source strings.Builder
  source.WriteString("package main\ntype T0 [1]chan []int\n")
  for j:=1;j<=row.depth;j++{fmt.Fprintf(&source,"type T%d struct{ A [0]T%d; B [0]T%d }\n",j,j-1,j-1)}
  source.WriteString("func worker(out chan any){out<-uint16(7)}\n")
  fmt.Fprintf(&source,"func main(){out:=make(chan any,1);go worker(out);var value T%d;var x any=value;_,ok:=x.(T%d);println(ok,(<-out).(uint16))}\n",row.depth,row.depth)
  p:=frozenArrayCheckedPhysicalCommand(t,source.String())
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
  owner:=p.SourcePackage(1)
  obj,ok:=owner.Type.Scope().Lookup(fmt.Sprintf("T%d",row.depth)).(*types.TypeName)
  if !ok||!typedIRRegionCompoundChannelComparable(obj.Type(),map[types.Type]bool{})||
     !typedIRRegionCompoundChannelValue(obj.Type()){t.Fatal("actual checked repeated comparable channel type shape missing")}
  if typedIRRegionChannelCallbackBudget(obj.Type())==row.refuse{t.Fatal("different actual callback expansion bound")}
  dynamic:=0
  for _,d:=range q.dynamic{if d!=nil&&q.boxed[d.ID]&&types.Identical(d.Go,obj.Type()){
   if !d.Comparable{t.Fatal("actual Go dynamic descriptor lost comparability")};dynamic++
  }}
  if dynamic!=1{t.Fatal("missing actual unique boxed type")}
  r,err:=prepareTypedIRSharedPointers(p,q)
  if err!=nil||r==nil||r.region==nil{t.Fatal("ordinary component proof should remain distinct from callback resource budget",err)}
  entry:=p.Function(p.Entry);boxes:=0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRBox||!typedIRRegionCompoundChannelInterfaceEffect(p,entry,i){continue}
   src,e:=irInterfaceValueType(p,entry,i.Inputs[0]);if e!=nil||!types.Identical(src,obj.Type()){t.Fatal("different actual channel aggregate box")}
   if !r.region.at(entry,block.ID,j,i)||!typedIRRegionChannelBoxMaterial(p,q,entry,i){t.Fatal("actual independently ordinary region/site not certified")}
   boxes++
  }}
  if boxes!=1{t.Fatal("exact actual compound box not reached")}
  err=emitTypedIR(p,q)
  if row.refuse{
   if err==nil||!strings.Contains(err.Error(),"boxed channel aggregate callback expansion exceeds checked budget"){t.Fatal("over-budget aggregate emitted or wrong refusal",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{".comparable(",".key_validator(",".same("}{if !strings.Contains(rs,marker){t.Fatal("bounded actual channel callback omitted "+marker)}}
 })}
}
