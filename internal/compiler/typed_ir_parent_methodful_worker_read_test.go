package compiler

import ("go/types";"runtime";"testing")

// A worker's actual methodful package header read cannot disappear behind
// the fact that its eventual sent value is merely a scalar.
func TestTypedIRParentMethodfulGlobalWorkerReadRefused(t *testing.T){
 p:=frozenArrayCheckedPhysicalCommand(t,`package main
type Badge interface{Mark()}
type Word uint16
func(Word) Mark(){}
var header Badge=Word(17)
func score(n uint16)uint16{ if header==Word(n){return n+1};return 0 }
func worker(c chan any){v,ok:=header.(Word);if ok{c<-uint16(v)}else{c<-uint16(0)}}
func main(){c:=make(chan any,1);go worker(c);println(score(17),(<-c).(uint16))}
`)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local roots",err)}
 q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
 if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
 roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic invocation",err)}
 if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
 if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 var root IRSymbolID
 for _,id:=range p.Packages[1].Globals{obj,ok:=p.Symbols[id].Object.(*types.Var);if ok&&obj.Name()=="header"{root=id}}
 if root==0{t.Fatal("actual methodful package root missing")}
 var worker *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"{worker=f}}
 if worker==nil{t.Fatal("actual reached worker missing")}
 read,assert,send:=false,false,false
 for _,block:=range worker.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op==IRLoad&&len(i.Places)==1&&worker.Places[i.Places[0]].Symbol==root{read=true}
  if i.Op==IRTypeAssert&&len(i.Results)==2{assert=true}
  if i.Op==IRChanSend&&len(i.Inputs)==2{send=true}
 }}
 if !read||!assert||!send{t.Fatal("adverse fixture did not exercise actual global assertion then scalar send")}
 if candidate:=prepareTypedIRParentCalls(p,q);candidate!=nil&&candidate.ordinaryGlobal(root){t.Fatal("worker-visible methodful root acquired ordinary parent storage")}
 if shared,err:=prepareTypedIRSharedPointers(p,q);err==nil||shared!=nil{t.Fatal("worker-visible methodful package header entered shared carrier")}
}
