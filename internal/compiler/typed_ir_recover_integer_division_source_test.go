package compiler

import(
 "runtime"
 "strings"
 "testing"
)

// Exact source-only quotient admission, with actual independent
// sampled operand identities and the existing named recovery slot.
// A later distinct command measures runtime parity.
func TestTypedIRRecoverIntegerDivisionSource(t *testing.T){
 for _,row:=range []struct{name,source string;qualified bool}{
 {"integer-quotient",`package main
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func quotient(a,b int){defer observe("first");defer observe("last");println(a/b)}
func main(){quotient(-7,3);quotient(7,0);println("continued")}
`,true},
 {"deferred-own-trap",`package main
func observe(a,b int){println(recover()==nil);println(a/b)}
func main(){defer observe(1,2)}
`,false},
 {"floating",`package main
func observe(){println(recover()==nil)}
func quotient(a,b float64){defer observe();println(a/b)}
func main(){quotient(1,2)}
`,false},
 {"remainder",`package main
func observe(){println(recover()==nil)}
func quotient(a,b int){defer observe();println(a%b)}
func main(){quotient(1,2)}
`,false},
 {"computed-operand",`package main
func observe(){println(recover()==nil)}
func quotient(a,b int){defer observe();println((a+1)/b)}
func main(){quotient(1,2)}
`,false},
 {"initializer",`package main
var a,b int
func init(){println(a/b)}
func observe(){println(recover()==nil)}
func main(){defer observe()}
`,false},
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
   if (plan!=nil)!=row.qualified{t.Fatalf("different actual integer quotient recovery admission %t",plan!=nil)}
   if !row.qualified{return}
   if len(plan.divisions)!=1||len(plan.named)!=1||len(plan.namedRegistrations)!=2||len(plan.recoverCalls)!=3||len(plan.literals)!=0{
    t.Fatal("different exact quotient and named recovery roster")
   }
   for site,old:=range plan.divisions{
    if !typedIRRecoverIntegerDivision(p,site,old)||site.owner.Decl==nil||site.owner.Decl.Name.Name!="quotient"||old.Inputs[0]==old.Inputs[1]{
     t.Fatal("different actual checked integer quotient")
    }
    e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    code,handled,err:=e.recoverInstruction(old)
    if err!=nil||!handled||!strings.Contains(code,"if "+e.value(old.Inputs[1])+" == 0")||
       !strings.Contains(code,"recover_integer_divide_by_zero()")||!strings.Contains(code,e.value(old.Inputs[0])+".wrapping_div("+e.value(old.Inputs[1])+")"){
     t.Fatal("different checked zero-divisor marker or ordinary quotient expression",err)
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
     t.Fatal("same typed actual quotient operand swap not refused and restored",changedErr)
    }
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(mapped,"recover_integer_divide_by_zero()")!=1||!strings.Contains(mapped,".wrapping_div(")||
      !strings.Contains(mapped,"observe_recovery(go_recovery)")||
      string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime||
      !strings.Contains(typedIRRecoverRuntime,"GoLanguagePanicKind::IntegerDivideByZero"){
    t.Fatal("different actual source-only private integer division recovery counterpart")
   }
  })
 }
}
