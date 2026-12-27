package compiler

import(
 "go/token"
 "runtime"
 "strings"
 "testing"
)

// Exact source-only integer quotient and remainder admission, with actual independent
// sampled operand identities and the existing named recovery slot.
// A later distinct command measures runtime parity.
func TestTypedIRRecoverIntegerDivisionSource(t *testing.T){
 for _,row:=range []struct{name,source string;qualified bool;operator token.Token}{
 {"integer-quotient",`package main
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func quotient(a,b int){defer observe("first");defer observe("last");println(a/b)}
func main(){quotient(-7,3);quotient(7,0);println("continued")}
`,true,token.QUO},
 {"integer-remainder",`package main
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func remainder(a,b int){defer observe("first");defer observe("last");println(a%b)}
func main(){remainder(-7,3);remainder(7,0);println("continued")}
`,true,token.REM},
 {"named-unsigned-remainder",`package main
type word uint64
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func remainder(a,b word){defer observe("first");defer observe("last");println(a%b)}
func main(){remainder(17,3);remainder(17,0);println("continued")}
`,true,token.REM},
 {"deferred-own-trap",`package main
func observe(a,b int){println(recover()==nil);println(a/b)}
func main(){defer observe(1,2)}
`,false,token.ILLEGAL},
 {"deferred-own-remainder-trap",`package main
func observe(a,b int){println(recover()==nil);println(a%b)}
func main(){defer observe(1,2)}
`,false,token.ILLEGAL},
 {"floating",`package main
func observe(){println(recover()==nil)}
func quotient(a,b float64){defer observe();println(a/b)}
func main(){quotient(1,2)}
`,false,token.ILLEGAL},
 {"computed-remainder",`package main
func observe(){println(recover()==nil)}
func remainder(a,b int){defer observe();println((a+1)%b)}
func main(){remainder(1,2)}
`,false,token.ILLEGAL},
 {"computed-operand",`package main
func observe(){println(recover()==nil)}
func quotient(a,b int){defer observe();println((a+1)/b)}
func main(){quotient(1,2)}
`,false,token.ILLEGAL},
 {"initializer",`package main
var a,b int
func init(){println(a/b)}
func observe(){println(recover()==nil)}
func main(){defer observe()}
`,false,token.ILLEGAL},
 {"remainder-initializer",`package main
var a,b int
func init(){println(a%b)}
func observe(){println(recover()==nil)}
func main(){defer observe()}
`,false,token.ILLEGAL},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   plan:=prepareTypedIRRecover(p,q)
   if (plan!=nil)!=row.qualified{t.Fatalf("different actual integer division-operation recovery admission %t",plan!=nil)}
   if !row.qualified{return}
   if len(plan.divisions)!=1||len(plan.named)!=1||len(plan.namedRegistrations)!=2||len(plan.recoverCalls)!=3||len(plan.literals)!=0{
    t.Fatal("different exact division-operation and named recovery roster")
   }
   method,name:="wrapping_div","quotient"
   if row.operator==token.REM{method,name="wrapping_rem","remainder"}
   for site,old:=range plan.divisions{
    if !typedIRRecoverIntegerDivision(p,site,old)||site.owner.Decl==nil||site.owner.Decl.Name.Name!=name||old.Token!=row.operator||old.Inputs[0]==old.Inputs[1]{
     t.Fatal("different actual checked integer division operation")
    }
    e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    code,handled,err:=e.recoverInstruction(old)
    if err!=nil||!handled||!strings.Contains(code,"if "+e.value(old.Inputs[1])+" == 0")||
       !strings.Contains(code,"recover_integer_divide_by_zero()")||!strings.Contains(code,e.value(old.Inputs[0])+"."+method+"("+e.value(old.Inputs[1])+")"){
     t.Fatal("different checked zero-divisor marker or ordinary division-operation expression",err)
    }
    wrong:=typedIRRecoverCopiedInstruction(old)
    wrong.Inputs[0],wrong.Inputs[1]=wrong.Inputs[1],wrong.Inputs[0]
    physical:=&site.owner.Blocks[site.block].Instrs[site.index]
    *physical=wrong
    changedErr:=verifyTypedIR(p)
    accepted:=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr:=e.recoverInstruction(wrong)
    *physical=old
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
     t.Fatal("same typed actual division operand swap not refused and restored",changedErr)
    }
    // QUO and REM preserve operand/result types and source spans. A
    // verifier-valid token substitution must still fail both the fresh
    // plan and the original at-use receipt independently.
    wrong=typedIRRecoverCopiedInstruction(old)
    if old.Token==token.QUO{wrong.Token=token.REM}else{wrong.Token=token.QUO}
    *physical=wrong
    changedErr=verifyTypedIR(p)
    accepted=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr=e.recoverInstruction(wrong)
    *physical=old
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
     t.Fatal("same typed actual quotient/remainder token substitution not refused and restored",changedErr)
    }
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(mapped,"recover_integer_divide_by_zero()")!=1||!strings.Contains(mapped,"."+method+"(")||
      !strings.Contains(mapped,"observe_recovery(go_recovery)")||
      string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime||
      !strings.Contains(typedIRRecoverRuntime,"GoLanguagePanicKind::IntegerDivideByZero"){
    t.Fatal("different actual source-only private integer division recovery counterpart")
   }
  })
 }
}
