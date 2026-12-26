package compiler

import ("go/types";"runtime";"testing")

// Test the early mixed-startup root guard itself, not a source program
// refused for having an independently unsupported pointer global. The
// otherwise valid checked graph is sampled before any worker-plan gate.
func TestTypedIRMixedStartupRejectsAddressAtActualRoot(t *testing.T){
 p:=frozenArrayCheckedPhysicalCommand(t,`package main
var workerSeed int16=12
var weights=[]int16{workerSeed,4}
var memo=map[int]int16{}
func score(i int)int16{memo[i]+=weights[i];return memo[i]}
func deliver(c chan any){c<-workerSeed}
func main(){c:=make(chan any,1);go deliver(c);println(score(0),(<-c).(int16))}
`)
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
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 h:=prepareTypedIRParentCalls(p,q)
 init:=p.Function(p.Packages[1].InitFunction)
 if h==nil||init==nil||!h.owns(init)||len(h.exclusive)!=2||len(h.mixedStartup)!=1{t.Fatal("fixture must pass early mixed parent proof")}
 var id IRSymbolID
 for _,x:=range p.Packages[1].Globals{obj,ok:=p.Symbols[x].Object.(*types.Var);if ok&&obj.Name()=="workerSeed"{id=x}}
 if id==0||!h.startupShared(id)||h.ordinaryGlobal(id){t.Fatal("actual worker root identity missing")}
 var candidate *IRInstr
 var root IRPlaceID
 for bi:=range init.Blocks[1:]{block:=&init.Blocks[bi+1];for j:=range block.Instrs{
  i:=&block.Instrs[j]
  if i.Op!=IRLoad||len(i.Places)!=1||init.Places[i.Places[0]].Symbol!=id{continue}
  if candidate!=nil{t.Fatal("expected one exact startup sample")}
  candidate=i;root=i.Places[0]
 }}
 if candidate==nil||root==0{t.Fatal("no real shared-root startup load found")}
 old:=candidate.Op;candidate.Op=IRAddress
 // This deliberately malformed instruction is tested at the early
 // ownership gate, never passed as valid IR or executed.
 rejected:=prepareTypedIRParentCalls(p,q)
 candidate.Op=old
 if rejected!=nil&&rejected.owns(init){t.Fatal("address operation slipped through actual mixed-startup proof")}
 h=prepareTypedIRParentCalls(p,q)
 if h==nil||!h.owns(init)||!h.startupShared(id){t.Fatal("restored exact graph changed ownership")}
 // Separately require the real accepted fixture to reach the complete
 // shared/frozen proof after the mutation has been undone.
 if plan,err:=prepareTypedIRSharedPointers(p,q);err!=nil||plan==nil||!plan.workerGlobals.allows(id){t.Fatalf("restored mixed source not supported: %v",err)}
}
