package compiler

import(
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// This tracked combined fixture is also translated and Cargo-checked by
// the maintained normal parity verifier; neither Go nor Rust application
// for this fixture is executed. Keep actual ownership witnesses independent of compilation.
func TestTypedIRRecordDemotionFreshCompileWitness(t *testing.T){
 source,err:=os.ReadFile(filepath.Join("..","..","testdata","typed_ir","record-demotion-fresh-check","main.go.txt"));if err!=nil{t.Fatal(err)}
  p:=frozenArrayCheckedPhysicalCommand(t,string(source))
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
 pkg:=p.SourcePackage(1)
 actualType:=func(name string)IRTypeID{
  obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName);if !ok{t.Fatal("missing actual record",name)}
  var found IRTypeID
  for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,obj.Type()){if found!=0{t.Fatal("duplicate record",name)};found=row.ID}}
  if found==0{t.Fatal("missing physical record",name)}
  return found
 }
 parcel,envelope:=actualType("Parcel"),actualType("Envelope")
 conflicts:=map[IRTypeID]bool{}
 if result:=prepareTypedIRParentRegionCandidate(p,q,true,conflicts);result!=nil||!conflicts[parcel]||conflicts[envelope]{t.Fatal("missing actual shared/ordinary record conflict and distinct local ancestor")}
 blocked,ok:=typedIRRegionBlockedTypeClosure(p,conflicts)
 if !ok||!blocked[parcel]||!blocked[envelope]{t.Fatal("transitive emitted record demotion missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.region.record(parcel)||plan.region.record(envelope){t.Fatal("independent ordinary component or correct shared record layout lost",err)}
 entry:=p.Function(p.Entry);sites,slices:=0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){
   if v==0||int(v)>=len(entry.Values){continue}
   id:=entry.Values[v].Type
   if blocked[id]{if plan.region.at(entry,block.ID,j,i)||plan.region.value(entry,v){t.Fatal("demoted record operation remained ordinary")};sites++}
   if p.Types[id].Go==nil{continue}
   if x,ok:=types.Unalias(p.Types[id].Go).Underlying().(*types.Slice);ok&&types.Identical(x.Elem(),types.Typ[types.Int]){
    if !plan.region.at(entry,block.ID,j,i)||!plan.region.value(entry,v){t.Fatal("independent actual slice lost ordinary ownership")};slices++
   }
  }
 }}
 if sites==0||slices==0{t.Fatal("missing actual entry record/slice effects")}
 helpers:=map[string]bool{}
 for _,f:=range p.Functions{
  obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func);if !ok{continue}
  switch obj.Name(){
  case "recordScore":if plan.region.owns(f){t.Fatal("record-dependent helper improperly ordinary")};helpers[obj.Name()]=true
  case "scratch":if !plan.region.owns(f){t.Fatal("unrelated ordinary helper lost")};helpers[obj.Name()]=true
  }
 }
 if len(helpers)!=2{t.Fatal("missing checked helper bodies")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_memory::Slice<i64>","std::thread::spawn(move ||"}{if !strings.Contains(rs,marker){t.Fatal("actual complete emitted crate witness missing "+marker)}}
}
