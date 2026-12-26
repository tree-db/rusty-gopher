package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// The separate maintained runtime witness must actually exercise the
// certified direct method region; byte-identical output by some other
// emitter path would not establish this source/ownership boundary.
func TestTypedIRParentImmediateMethodParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-immediate-method-parity","main.go"))
 if err!=nil||len(raw)!=762{t.Fatal("different fresh direct method source fixture",err)}
 git:=fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))
 if git!="ab395d010a0ce24a334916989b8c8414ed95ba01"{t.Fatal("different checked direct method source identity")}
 p:=frozenArrayCheckedPhysicalCommand(t,string(raw))
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic local roots",err)}
 q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
 if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
 roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic method roots",err)}
 if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
 if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=6||len(targets)!=3{t.Fatal("actual three method formation/call pairs missing",len(edges),len(targets))}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.workerGlobals==nil{t.Fatal("actual ordinary method/shared worker plan missing",err)}
 r:=plan.region;entry:=p.Function(p.Entry)
 names:=map[string]bool{}
 for target:=range targets{
  if target.Decl==nil||target.Decl.Name==nil||target.Receiver==0||!r.owns(target){t.Fatal("actual method target not independently ordinary")}
  name:=target.Decl.Name.Name;if names[name]{t.Fatal("duplicate actual method target",name)};names[name]=true
  receiver:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
  if receiver==nil{t.Fatal("missing actual receiver type")}
  _,pointer:=types.Unalias(receiver).Underlying().(*types.Pointer)
  if pointer!=(name=="Bump"||name=="Score"){t.Fatal("actual value/pointer receiver shape differs",name)}
 }
 if !names["Add"]||!names["Score"]||!names["Bump"]{t.Fatal("different actual direct method targets",names)}
 for site,target:=range edges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if site.f==entry{
   if !r.at(entry,site.b,site.j,i)||r.immediateMethodTarget(entry,site.b,site.j,i)!=target{t.Fatal("actual entry mixed method site not ordinary")}
  }else if !r.owns(site.f){t.Fatal("actual nested method caller not wholly ordinary")}
 }
 var delta,totals IRSymbolID
 for _,sy:=range p.Symbols[1:]{if !sy.Global||sy.Object==nil{continue};switch sy.Object.Name(){case "delta":delta=sy.ID;case "totals":totals=sy.ID}}
 if delta==0||totals==0||!r.globalSlot(totals)||r.globalSlot(delta)||!plan.workerGlobals.allows(delta)||plan.workerGlobals.allows(totals){
  t.Fatal("actual parent map and frozen worker scalar partition differs")
 }
 worker:=false
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"&&plan.workerGlobals.frozen.root(f,delta){
  if r.owns(f){t.Fatal("actual shared worker became ordinary")};worker=true
 }}
 if !worker{t.Fatal("actual frozen worker root missing")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","_g_receiver","crate::go_map::Map<i64, i64>","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary method/shared worker emission missing "+marker)}
 }
}
