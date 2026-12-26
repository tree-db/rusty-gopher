package compiler

import(
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// Only new checked source/emitter controls; no old original runtime.
func TestTypedIRBoundedDirectNilCallableRecovery(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned ordinary Go compiler")}
 actual,err:=exec.Command(filepath.Join(runtime.GOROOT(),"bin","go"),"env","GOOS","GOARCH","GOAMD64").Output()
 if err!=nil{t.Fatalf("cannot verify actual Go target: %v",err)}
 if string(actual)!="linux\namd64\nv1\n"{t.Skip("requires actual linux/amd64/v1 compiler target")}
 rows:=[]struct{name,source string;qualified bool}{
  {"direct-nil-same-frame-recovery",`package main
func note(){println("last")}
func main(){
 defer note()
 defer func(){
  r:=recover();println("caught",r!=nil)
  if r==nil{panic("missing")}
  println("again",recover()==nil)
 }()
 println("before")
 var f func()
 f()
 println("unreached")
}
`,true},
  {"direct-nil-propagated-to-caller",`package main
func child(){println("child");var f func();f();println("unreached child")}
func parent(){defer func(){println("parent",recover()!=nil)}();child();println("unreached parent")}
func main(){parent();println("continued")}
`,true},
  {"ordinary-known-nonnil-call",`package main
func hit(){println("hit")}
func main(){defer func(){println("recover",recover()==nil)}();f:=hit;f();println("after")}
`,true},
  {"nonzero-signature-nil-call-refused",`package main
func main(){defer func(){println(recover()!=nil)}();var f func(int);f(2)}
`,false},
  {"callable-parameter-refused",`package main
func invoke(f func()){f()}
func main(){defer func(){println(recover()!=nil)}();var f func();invoke(f)}
`,false},
  {"multiple-ordinary-call-sites-refused",`package main
func hit(){}
func main(){defer func(){println(recover()!=nil)}();f:=hit;f();f=nil;f()}
`,false},
  {"single-ordinary-call-in-reentered-block-refused",`package main
func main(){defer func(){println(recover()!=nil)}();var f func();for i:=0;i<2;i++{f()}}
`,false},
  {"mixed-ordinary-call-and-nil-defer-refused",`package main
func main(){defer func(){println(recover()!=nil)}();var f func();defer f();f()}
`,false},
  {"mixed-ordinary-call-and-explicit-panic-refused",`package main
func main(){defer func(){println(recover()!=nil)}();n:=0;if n==1{panic("other")};var f func();f()}
`,false},
  {"ordinary-nil-call-in-deferred-literal-refused",`package main
func body(){defer func(){var f func();f()}()}
func main(){defer func(){println(recover()!=nil)}();body()}
`,false},
  {"unconsumed-direct-nil-signal",`package main
func observe(){println(recover()==nil)}
func main(){defer func(){observe()}();var f func();f()}
`,false},
  {"escaped-nil-signal-replacement",`package main
func main(){defer func(){if recover()!=nil{panic("replacement")}}();var f func();f()}
`,false},
 }
 for _,row:=range rows{
  t.Run(row.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   plan:=prepareTypedIRRecover(p,q)
   if (plan!=nil)!=row.qualified{t.Fatalf("unexpected actual direct nil-call recovery profile: %t",plan!=nil)}
   if row.qualified{
    if len(plan.nilCalls)!=1||len(plan.literals)==0||len(plan.recoverCalls)==0{t.Fatal("missing exact direct nil-call recovery ownership")}
    for site,actual:=range plan.nilCalls{
     e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
     code,handled,err:=e.recoverInstruction(actual)
     if err!=nil||!handled||!strings.Contains(code,".call_or((), crate::go_recover::recover_nil_call)"){t.Fatalf("missing actual ordinary nil-call renderer: %v",err)}
     wrong:=actual;wrong.Callee=0
     if _,_,err=e.recoverInstruction(wrong);err==nil{t.Fatal("changed sampled ordinary callable accepted")}
    }
   }
   err=emitTypedIR(p,q)
   if !row.qualified{
    if err==nil||len(p.Compiler.files["src/go/program.rs"])!=0{t.Fatalf("unsupported direct nil-call scope emitted: %v",err)}
    return
   }
   if err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(mapped,".call_or((), crate::go_recover::recover_nil_call)")||
      !strings.Contains(mapped,"observe_recovery(go_recovery)")||len(p.Compiler.files["src/go_recover.rs"])==0{t.Fatal("missing actual bounded direct nil-call source")}
  })
 }
}
