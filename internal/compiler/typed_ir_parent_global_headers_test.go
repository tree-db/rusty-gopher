package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRGlobalParentHeaderFlow(t *testing.T){
 rows:=[]struct{name,source string;refuse bool;globals int}{
  {"global-header-init-copies-frozen-scalar",`package main
var seed int32=7
var header any=seed
var shadow any=header
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(header==int32(7),shadow==header,(<-c).(int32))}
`,false,2},
  {"global-methodful-header-shares-only-value",`package main
type Tag interface{Mark()}
type Word uint32
func(Word) Mark(){}
var seed=Word(19)
var first Tag=seed
var second any=first
func worker(c chan any){c<-seed}
func main(){
 c:=make(chan any,1);go worker(c)
 x,ok:=second.(Tag);v,exact:=x.(Word)
 println(ok,exact,first==Word(19),v,(<-c).(Word))
}
`,false,2},
  {"global-boxed-array-value-and-mutation",`package main
type Pair [2]int16
var data=Pair{2,3}
var saved any=data
func worker(c chan any){c<-uint16(5)}
func main(){
 c:=make(chan any,1);go worker(c)
 data=Pair{9,3}
 println(saved==Pair{2,3},saved==data)
 saved=Pair{9,3}
 println(saved==data,(<-c).(uint16))
}
`,false,1},
  {"global-header-does-not-cross-channel",`package main
var seed int16=3
var header any=seed
func worker(c chan any,done chan int16){v:=<-c;done<-v.(int16)}
func main(){c:=make(chan any,1);done:=make(chan int16,1);go worker(c,done);c<-header;println(<-done)}
`,true,0},
  {"global-header-does-not-cross-worker",`package main
var seed int16=3
var header any=seed
func worker(c chan any){c<-header.(int16)}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int16))}
`,true,0},
  {"global-boxed-pointer-not-a-plain-value",`package main
var n int=3
var header any=&n
func deliver(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go deliver(c);p,ok:=header.(*int);println(ok,*p,(<-c).(uint16))}
`,true,0},
  {"global-methodful-invocation-not-membership",`package main
type Badge interface{Code()uint16}
type Word uint16
func(w Word)Code()uint16{return uint16(w)+1}
var header Badge=Word(3)
func deliver(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go deliver(c);println(header.Code(),(<-c).(uint16))}
`,true,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil{t.Fatal(err)}
   if len(roots)!=0&&!row.refuse{t.Fatal("unexpected demanded method roots")}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
   if len(roots)!=0&&!row.refuse{t.Fatal("unexpected method invocation")}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   // Actual invocation adverse adds concrete method shells; lower the
   // newly reachable real bodies before common IR verification.
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   proof:=prepareTypedIRParentGlobalHeaders(p,q,p.Function(p.Entry))
   plan,err:=prepareTypedIRSharedPointers(p,q)
   if row.refuse{
    if row.name=="global-boxed-pointer-not-a-plain-value"{
     if proof!=nil{t.Fatal("old scalar-only header proof broadened")}
     w:=requireTypedIRGlobalRegionRegression(t,p,q,plan,err,"n","header")
     w.op(w.r.census.init,IRAddress,func(i IRInstr)bool{return len(i.Places)==1&&w.r.census.init.Places[i.Places[0]].Symbol==w.globals["n"]})
     w.op(w.r.census.init,IRBox,nil)
     w.op(p.Function(p.Entry),IRTypeAssert,func(i IRInstr)bool{return len(i.Results)==2})
     w.emit("crate::go_memory::Ptr<","crate::go_interface::InterfaceValue")
     return
    }
    if err==nil||plan!=nil{t.Fatal("unproved global dynamic header ownership granted")}
    if proof!=nil{t.Fatal("escaping/unsupported global header falsely owned")}
    return
   }
   if err!=nil||plan==nil||plan.headers()==nil||plan.headers().global==nil||proof==nil{t.Fatalf("missing checked parent header flow: %v",err)}
   g:=plan.headers().global
   if len(g.globals)!=row.globals||len(proof.globals)!=row.globals||g.init!=p.Function(p.Packages[1].InitFunction)||len(g.initRHS)==0{t.Fatal("different actual header/global/startup census")}
   for id:=range g.globals{
    obj,ok:=p.Symbols[id].Object.(*types.Var)
    if !ok||p.SourcePackage(1).Type.Scope().Lookup(obj.Name())!=obj||plan.workerGlobals.allows(id)||!plan.headers().globalSlot(id){t.Fatal("ordinary header entered frozen worker root inventory")}
   }
   if len(g.values[g.entry])==0||len(g.values[g.init])==0{t.Fatal("missing actual entry/startup header values")}
   for site,op:=range g.sites{
    if site.f!=g.entry&&site.f!=g.init||!plan.headers().site(site.f,site.b,site.j,op){t.Fatal("wrong header instruction owner")}
    if op==IRChanSend||op==IRChanRecv||op==IRSelectCommit||op==IRGo||op==IRGoClosure{t.Fatal("ordinary header graph crossed transport")}
   }
   for id:=range g.globals{
    source:=p.Symbols[id]
    // A counterfeit package storage identity cannot obtain the same flow.
    p.Symbols[id].External=true
    forged:=prepareTypedIRParentGlobalHeaders(p,q,g.entry)
    p.Symbols[id]=source
    if forged!=nil&&forged.globals[id]{t.Fatal("external header root admitted")}
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   for _,s:=range []string{"crate::go_interface::InterfaceValue","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,s){t.Fatalf("missing generated carrier %s",s)}}
   for id:=range g.globals{
    e:=irRustEmitter{p:p};if !strings.Contains(rs,"pub static "+e.unqualified(id)+": crate::go_memory::Place<crate::go_interface::InterfaceValue>"){t.Fatal("different emitted parent global header storage")}
   }
 })}
}
