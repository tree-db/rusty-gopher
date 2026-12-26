package compiler

import (
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRParentRecordConflictDemotion(t *testing.T){
 rows:=[]struct{name,source string;refuse,parentHelper,nested bool}{
  {"direct-independent-record-keeps-slice",`package main
type Packet struct{ C chan int }
func worker(done chan any){var received Packet; copy:=received;_=copy;done<-uint16(7)}
func main(){done:=make(chan any,1);go worker(done);var local Packet;copied:=local;_=copied;s:=[]int{3,4};s[0]=8;println(s[0],(<-done).(uint16))}
`,false,false,false},
  {"nested-record-ancestor-keeps-independent-slice",`package main
type Packet struct{ C chan int }
type Outer struct{ Value Packet }
func worker(done chan any){var packet Packet;copied:=packet;_=copied;done<-uint16(9)}
func main(){done:=make(chan any,1);go worker(done);var outer Outer;copy:=outer;_=copy;s:=[]int{5,6};s[1]=11;println(s[1],(<-done).(uint16))}
`,false,false,true},
  {"whole-helper-record-demotion-retains-unrelated-region",`package main
type Packet struct{ C chan int }
func worker(done chan any){var packet Packet;copy:=packet;_=copy;done<-uint16(4)}
func parentRecord()int{var packet Packet;copy:=packet;_=copy;return 13}
func localSlice(n int)int{s:=[]int{n,n+2};return s[1]}
func main(){done:=make(chan any,1);go worker(done);n:=parentRecord();s:=[]int{n,3};println(localSlice(s[0]),(<-done).(uint16))}
`,false,true,false},
  {"record-with-nonsend-field-stays-held",`package main
type Packet struct{ M map[int]int }
func worker(done chan any){var packet Packet;copy:=packet;_=copy;done<-uint16(5)}
func main(){done:=make(chan any,1);go worker(done);var packet Packet;copy:=packet;_=copy;s:=[]int{1,2};println(s[1],(<-done).(uint16))}
`,true,false,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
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
  actualType:=func(name string)IRTypeID{
   obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName);if !ok{t.Fatal("missing actual named record "+name)}
   var found IRTypeID
   for _,typ:=range p.Types[1:]{if typ.Go!=nil&&types.Identical(typ.Go,obj.Type()){if found!=0{t.Fatal("duplicate canonical record "+name)};found=typ.ID}}
   if found==0{t.Fatal("missing actual IR record "+name)};return found
  }
  entry:=p.Function(p.Entry);packet:=actualType("Packet")
  // Observe the actual initial conflict before recomputing it. The
  // ordinary region had a material slice, but previously returned nil
  // after rejecting this double-sided record census.
  conflicts:=map[IRTypeID]bool{}
  first:=prepareTypedIRParentRegionCandidate(p,q,true,conflicts)
  if row.refuse{
   if first!=nil||len(conflicts)!=0||typedIRSharedCarrierValue(p.Types[packet].Go,p.GoSizes,map[types.Type]bool{},true,true){t.Fatal("unshared record falsely treated as shared-compatible demotion")}
   if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("unshared record candidate admitted")}
   if plan,e:=prepareTypedIRSharedPointers(p,q);e==nil||plan!=nil{t.Fatal("unshared worker record incorrectly granted")}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("unshared worker record emitted")};return
  }
  if first!=nil||!conflicts[packet]||!typedIRSharedCarrierValue(p.Types[packet].Go,p.GoSizes,map[types.Type]bool{},true,true){t.Fatal("missing actual shared-compatible dual record conflict")}
  blocked,ok:=typedIRRegionBlockedTypeClosure(p,conflicts);if !ok||!blocked[packet]{t.Fatal("actual record ancestry closure missing")}
  if row.nested{outer:=actualType("Outer");if !blocked[outer]||conflicts[outer]{t.Fatal("ordinary ancestor not transitively demoted from a true nested record conflict")}}
  plan,err:=prepareTypedIRSharedPointers(p,q);if err!=nil||plan==nil||plan.region==nil{t.Fatal("independent ordinary slice lost on record conflict",err)}
  r:=plan.region
  if r.record(packet){t.Fatal("double-sided record declaration stayed ordinary")}
  if row.nested&&r.record(actualType("Outer")){t.Fatal("record ancestor declaration stayed ordinary")}
  sliceSites,recordSites:=0,0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   touchesRecord:=blocked[i.Type]
   for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){
    if v==0||int(v)>=len(entry.Values){continue}
    id:=entry.Values[v].Type;if blocked[id]{touchesRecord=true;if r.value(entry,v){t.Fatal("record-dependent SSA stayed ordinary")}}
    if p.Types[id].Go==nil{continue}
    if x,yes:=types.Unalias(p.Types[id].Go).Underlying().(*types.Slice);yes&&types.Identical(x.Elem(),types.Typ[types.Int]){
     if !r.value(entry,v)||!r.at(entry,block.ID,j,i){t.Fatal("independent local slice component lost ordinary ownership")};sliceSites++
    }
   }
   for _,v:=range i.Places{if v!=0&&int(v)<len(entry.Places)&&blocked[entry.Places[v].Type]{touchesRecord=true;if r.place(entry,v){t.Fatal("record-dependent place stayed ordinary")}}}
   if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&blocked[p.Symbols[i.Symbol].Type]{touchesRecord=true;if r.slot(entry,i.Symbol){t.Fatal("record-dependent slot stayed ordinary")}}
   if touchesRecord{recordSites++;if r.at(entry,block.ID,j,i){t.Fatal("actual record-dependent operation stayed ordinary")}}
  }}
  if sliceSites==0||!row.parentHelper&&recordSites==0{t.Fatal("actual independent slice or record operations missing")}
  if row.parentHelper{
   foundRecord,foundSlice:=false,false
   for _,f:=range p.Functions{obj,_:=p.Symbols[f.Symbol].Object.(*types.Func);if obj==nil{continue}
    switch obj.Name(){
    case "parentRecord":foundRecord=true;if r.owns(f){t.Fatal("record-dependent helper remained ordinary")}
    case "localSlice":foundSlice=true;if !r.owns(f){t.Fatal("independent ordinary helper discarded")}
    }
   }
   if !foundRecord||!foundSlice{t.Fatal("actual parent helper pair missing")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_memory::Slice<i64>","std::thread::spawn(move ||"}{if !strings.Contains(rs,marker){t.Fatal("actual emitted independent slice and shared worker missing "+marker)}}
 })}
}
