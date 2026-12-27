package compiler

import(
 "go/types"
 "runtime"
 "strings"
 "testing"
)

// Actual new source-only scope. The same named target has three
// distinct, direct registrations with sampled scalar arguments. LIFO
// execution and the actual one-shot result are a later fresh witness.
func TestTypedIRNamedDeferredRecoverySource(t *testing.T){
 for _,row:=range []struct{name,source string;qualified bool}{
 {"direct-sampled",`package main
func noContext(){println(recover()==nil)}
func observe(a,b int,label string){noContext();r:=recover();println(label,a,b,r!=nil)}
func normal(){n:=3;defer observe((n),(4),"normal");n=9}
func crash(){n:=5;defer observe(n,6,"older");n=7;defer observe(n,8,"newer");n=10;panic("stop")}
func main(){normal();crash();println(11)}
`,true},
 {"command-entry-implicit-reference",`package main
func init(){defer main()}
func main(){println(recover()==nil)}
`,false},
 {"ordinary-reference",`package main
func observe(n int){println(n,recover()==nil)}
func main(){defer observe(1);observe(2)}
`,false},
 {"retained-reference",`package main
func observe(){println(recover()==nil)}
func main(){defer observe();f:=observe;f()}
`,false},
 {"unentered-reference",`package main
func observe(n int){println(n,recover()==nil)}
func unused(){observe(2)}
func main(){defer observe(1)}
`,false},
 {"reentered-registration",`package main
func observe(n int){println(n,recover()==nil)}
func main(){for n:=0;n<2;n++{defer observe(n)}}
`,false},
 {"nested-defer",`package main
func note(){}
func observe(n int){defer note();println(n,recover()==nil)}
func main(){defer observe(1)}
`,false},
 {"replacement-panic",`package main
func observe(n int){println(n,recover()==nil);panic("replacement")}
func main(){defer observe(1);panic("first")}
`,false},
 {"nil-signal-combination",`package main
func observe(n int){println(n,recover()==nil)}
func main(){defer observe(1);var f func();defer f()}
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
   if (plan!=nil)!=row.qualified{t.Fatalf("different actual named recover admission %t",plan!=nil)}
   if !row.qualified{return}
   if len(plan.named)!=1||len(plan.namedRegistrations)!=3||len(plan.literals)!=0||len(plan.recoverCalls)!=2{t.Fatal("different actual named context and ordinary helper roster")}
   var target *IRFunction
   for f:=range plan.named{target=f}
   pkg:=p.SourcePackage(target.Package)
   if target.Decl==nil||pkg.Info.Defs[target.Decl.Name]!=pkg.Type.Scope().Lookup("observe")||!plan.directContext(target)||len(target.Params)!=3{t.Fatal("different actual checked named target")}
   seen:=map[string]int{}
   var changedSite typedIRRecoverSite
   for site,f:=range plan.namedRegistrations{
    if f!=target||site.owner==nil||site.owner.Decl==nil{t.Fatal("different exact direct registration frame")}
    op:=site.owner.Blocks[site.block].Instrs[site.index]
    if op.Op!=IRDefer||len(op.Inputs)!=3||typedIRRecoverDirect(p,q,site.owner,op)!=target{t.Fatal("different actual sampled direct registration")}
    source:=typedIRRecoverSourceCall(p,site.owner,op,true)
    if source==nil||len(source.Args)!=3||!types.Identical(pkg.Info.TypeOf(source.Args[0]),types.Typ[types.Int]){t.Fatal("different actual checked scalar arguments")}
    seen[site.owner.Decl.Name.Name]++
    changedSite=site
    e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    code,err:=e.recoverDeferredCall(op)
    if err!=nil||!strings.Contains(code,"move |go_recovery|")||!strings.Contains(code,e.symbol(target.Symbol)+"(")||
       !strings.Contains(code,", go_recovery);"){t.Fatal("different actual named recovery closure emission",err)}
    for _,id:=range op.Inputs{if !strings.Contains(code,"let "+e.value(id)+" = "+e.value(id)+".clone()") {t.Fatal("missing sampled scalar clone",id)}}
    wrong:=typedIRRecoverCopiedInstruction(op);wrong.Inputs[0],wrong.Inputs[1]=wrong.Inputs[1],wrong.Inputs[0]
    if _,err=e.recoverDeferredCall(wrong);err==nil{t.Fatal("changed same-typed sampled registration accepted")}
   }
   if seen["normal"]!=1||seen["crash"]!=2{t.Fatal("different actual independent registration site census",seen)}
   // A same-type SSA operand swap stays verifier-valid but no
   // longer matches the checked original sampled source order.
   physical:=&changedSite.owner.Blocks[changedSite.block].Instrs[changedSite.index]
   saved:=physical.Inputs;physical.Inputs=append([]IRValueID(nil),saved...)
   physical.Inputs[0],physical.Inputs[1]=physical.Inputs[1],physical.Inputs[0]
   changedErr:=verifyTypedIR(p)
   acceptedWrong:=prepareTypedIRRecover(p,q)!=nil
   physical.Inputs=saved
   if changedErr!=nil||acceptedWrong||prepareTypedIRRecover(p,q)==nil{t.Fatal("same-typed physical sampled swap was not independently refused and restored",changedErr)}
   for site:=range plan.recoverCalls{
    e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    op:=site.owner.Blocks[site.block].Instrs[site.index]
    code,handled,err:=e.recoverInstruction(op)
    if err!=nil||!handled||strings.Contains(code,"observe_recovery(go_recovery)")!=(site.owner==target)||
       strings.Contains(code,"observe_no_recovery()")!=(site.owner!=target){t.Fatal("different direct/nondirect recovery permissions",err)}
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(mapped,"go_recovery: &mut crate::go_recover::RecoverySlot")!=1||
      strings.Count(mapped,"move |go_recovery|")!=3||!strings.Contains(mapped,"observe_no_recovery()")||
      !strings.Contains(mapped,"observe_recovery(go_recovery)")||strings.Contains(mapped,"RecoveryLiteral::formed()")||
      string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime{t.Fatal("different actual source-only named recovery output")}
  })
 }
}
