package compiler

import (
 "runtime"
 "strings"
 "testing"
)

// Checked and emitted source-only regression; actual fresh executable
// comparisons belong to the separate new neutral target.
func TestTypedIRSharedEmptyInterfaceSelectBinding(t *testing.T){
 for _,row:=range []struct{name,source string;sites int;refusal string}{
  {"sendOrder",`package main
type A int
func mark(v int) any { println(v); return A(v) }
func worker(n,c,f chan any,done chan bool){
 select {
 case n<-mark(1): println(90)
 case c<-mark(2): println(20)
 case f<-mark(3): println(91)
 }
 done<-true
}
func main(){
 var n chan any
 c:=make(chan any,1);f:=make(chan any,1);done:=make(chan bool,1)
 f<-A(8)
 go worker(n,c,f,done)
 <-done
 println((<-c).(A),(<-f).(A))
}
`,1,""},
  {"receiveTypedNil",`package main
func pick(v int) int {println(v);return v-8}
func worker(c,n chan any,done chan bool){
 var a [2]any
 select {
 case a[pick(8)]=<-c:
  p,ok:=a[0].(*int)
  println(ok,p==nil,a[0]==nil)
 case a[pick(9)]=<-n:println(90)
 }
 select {
 case x,ok:=<-c:println(x==nil,ok)
 default:println(91)
 }
 select {
 case <-n:println(92)
 default:println(30)
 }
 done<-true
}
func main(){
 c:=make(chan any,1);var n chan any;done:=make(chan bool,1)
 var p *int
 c<-p;close(c)
 go worker(c,n,done)
 <-done
}
`,3,""},
  {"mixed",`package main
func worker(c chan any,d chan int,done chan bool){
 select{case c<-3:case d<-4:default:}
 done<-true
}
func main(){c:=make(chan any,1);d:=make(chan int,1);done:=make(chan bool,1);go worker(c,d,done);<-done}
`,0,"unproved finite shared empty-interface select"},
  {"noShared",`package main
func worker(d chan bool){d<-true}
func main(){
 d:=make(chan bool,1);go worker(d);<-d
 c:=make(chan any,1)
 select{case c<-5:default:}
}
`,0,"concurrent select requires Send-compatible checked channel elements"},
  {"nonempty",`package main
type I interface{ M() }
func worker(d chan bool){d<-true}
func main(){d:=make(chan bool,1);go worker(d);<-d;var c chan I;select{case <-c:default:}}
`,0,"concurrent select requires Send-compatible checked channel elements"},
  {"nested",`package main
type R struct{V any}
func worker(d chan bool){d<-true}
func main(){d:=make(chan bool,1);go worker(d);<-d;var c chan R;select{case <-c:default:}}
`,0,"concurrent select requires Send-compatible checked channel elements"},
  {"dynamicEquality",`package main
func worker(c chan any,done chan bool){select{case c<-3:default:};x:=<-c;var y any=3;println(x==y);done<-true}
func main(){c:=make(chan any,1);done:=make(chan bool,1);go worker(c,done);<-done}
`,1,""},
  {"globalWorker",`package main
var x=3
func worker(c chan any){select{case c<-x:default:}}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int))}
`,0,"global or external variable storage"},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{
    if row.refusal!=""&&strings.Contains(err.Error(),row.refusal){return}
    t.Fatal(err)
   }
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{
    if row.refusal!=""&&strings.Contains(err.Error(),row.refusal){return}
    t.Fatal(err)
   }
   plan,err:=prepareTypedIRSharedPointers(p,q)
   if row.refusal!=""{
    if err!=nil&&(plan!=nil||!strings.Contains(err.Error(),row.refusal)){t.Fatalf("different checked carrier refusal: %v",err)}
    if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual emission refusal: %v",err)}
    if _,exists:=p.Compiler.files["src/main.rs"];exists{t.Fatal("refusal emitted command")}
    return
   }
   if err!=nil||plan==nil||!plan.emptyInterface||len(plan.selectSites)!=row.sites{t.Fatalf("different actual shared select carrier: %v",err)}
   count:=0
   for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
    if i.Op!=IRSelectCommit{continue};count++
    if verifyTypedIRSelectCommit(p,f,i)==nil{t.Fatal("ordinary no-carrier verifier admitted interface channel")}
    if err=verifyTypedIRSelectCommitCandidate(p,f,i);err!=nil{t.Fatal(err)}
    if err=plan.verifySelectSite(p,f,i);err!=nil{t.Fatal(err)}
    changed:=i;changed.SelectDefault=!i.SelectDefault
    if plan.verifySelectSite(p,f,changed)==nil{t.Fatal("changed default accepted")}
    changed=i;changed.Inputs=append([]IRValueID(nil),i.Inputs...);changed.Inputs[0]=0
    if plan.verifySelectSite(p,f,changed)==nil{t.Fatal("changed operand accepted")}
    changed=i;changed.SelectCases=append([]IRSelectionCase(nil),i.SelectCases...);changed.SelectCases[0].Channel=0
    if plan.verifySelectSite(p,f,changed)==nil{t.Fatal("changed communication row accepted")}
    changed=i;changed.Results=append([]IRValueID(nil),i.Results...);changed.Results[0]=0
    if plan.verifySelectSite(p,f,changed)==nil{t.Fatal("changed result accepted")}
   }}}
   if count!=row.sites{t.Fatalf("different checked broker census: %d",count)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if row.name=="dynamicEquality"{
    if plan.equal==nil||len(plan.equal.sites)!=1||!strings.Contains(mapped,".equal_concrete::<")||!strings.Contains(mapped,".tag()"){t.Fatal("missing checked worker dynamic equality")}
    for k,site:=range plan.equal.sites{if k.f==p.Function(p.Entry)||len(site.common)!=1{t.Fatal("comparison is not a non-entry received int-tag site")}}
   }
   if strings.Count(mapped,"crate::go_channel::select_ready_case(")!=row.sites{t.Fatal("actual emitted shared select broker missing")}
   for _,path:=range []string{"src/go_shared_memory.rs","src/go_shared_memory_compat.rs","src/go_shared_memory_channel_compat.rs","src/go_shared_empty_interface.rs","src/go_channel.rs"}{
    if _,exists:=p.Compiler.files[path];!exists{t.Fatalf("missing actual shared channel asset %s",path)}
   }
  })
 }
}
