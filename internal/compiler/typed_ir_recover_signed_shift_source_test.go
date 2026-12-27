package compiler

import(
 "go/token"
 "runtime"
 "strings"
 "testing"
)

// Exact source/emitter qualification for the separate checked signed
// negative shift-count panic class. Fresh execution comes only after
// this actual source gate qualifies.
func TestTypedIRRecoverSignedShiftSource(t *testing.T){
 for _,row:=range []struct{name,source string;qualified bool;operator token.Token}{
 {"signed-left-shift",`package main
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func shift(a int,b,c int16){defer observe("first");defer observe("last");println(a<<b)}
func main(){shift(3,2,7);shift(3,-1,7);println("continued")}
`,true,token.SHL},
 {"named-signed-right-shift",`package main
type word int16
type count int8
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func shift(a word,b,c count){defer observe("first");defer observe("last");println(a>>b)}
func main(){shift(-8,2,7);shift(-8,-1,7);println("continued")}
`,true,token.SHR},
 {"unsigned-count",`package main
func observe(){println(recover()==nil)}
func shift(a int,b uint){defer observe();println(a<<b)}
func main(){shift(3,2)}
`,false,token.ILLEGAL},
 {"unsigned-left",`package main
func observe(){println(recover()==nil)}
func shift(a uint,b int){defer observe();println(a<<b)}
func main(){shift(3,2)}
`,false,token.ILLEGAL},
 {"computed-count",`package main
func observe(){println(recover()==nil)}
func shift(a,b int){defer observe();println(a<<(b+1))}
func main(){shift(3,2)}
`,false,token.ILLEGAL},
 {"compound-assignment",`package main
func observe(){println(recover()==nil)}
func shift(a,b int){defer observe();a <<= b;println(a)}
func main(){shift(3,2)}
`,false,token.ILLEGAL},
 {"deferred-own-trap",`package main
func observe(a,b int){println(recover()==nil);println(a<<b)}
func main(){defer observe(3,2)}
`,false,token.ILLEGAL},
 {"initializer",`package main
var a,b int
func init(){println(a<<b)}
func observe(){println(recover()==nil)}
func main(){defer observe()}
`,false,token.ILLEGAL},
 {"implicit-init-order",`package main
var startupScalar=7
func observe(){println(recover()==nil)}
func shift(a,b int){defer observe();println(a<<b)}
func main(){shift(3,2);println(startupScalar)}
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
   if row.name=="implicit-init-order"&&(len(p.Packages[1].InitFuncs)!=0||len(p.SourcePackage(1).Info.InitOrder)!=1){
    t.Fatal("different actual implicit initialized scalar source")
   }
   plan:=prepareTypedIRRecover(p,q)
   if (plan!=nil)!=row.qualified{t.Fatalf("different actual signed shift recovery source admission %t",plan!=nil)}
   if !row.qualified{return}
   if len(plan.shifts)!=1||len(plan.divisions)!=0||len(plan.named)!=1||len(plan.namedRegistrations)!=2||len(plan.recoverCalls)!=3||len(plan.literals)!=0{
    t.Fatal("different actual private shift/named recovery roster")
   }
   for site,old:=range plan.shifts{
    if !typedIRRecoverSignedShift(p,site,old)||old.Token!=row.operator||site.owner.Decl==nil||
       site.owner.Decl.Name.Name!="shift"||len(site.owner.Params)!=3{
     t.Fatal("different exact checked signed shift")
    }
    leftType,rightType:=site.owner.Values[old.Inputs[0]].Type,site.owner.Values[old.Inputs[1]].Type
    if leftType==rightType{t.Fatal("actual distinct signed value/count types must remain distinct")}
    e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    nonnegative,err:=e.integerShiftNonnegative(old.Token,leftType,e.value(old.Inputs[0]),e.value(old.Inputs[1]))
    if err!=nil{t.Fatal(err)}
    code,handled,err:=e.recoverInstruction(old)
    if err!=nil||!handled||!strings.Contains(code,"if "+e.value(old.Inputs[1])+" < 0")||
       !strings.Contains(code,"recover_negative_shift()")||!strings.Contains(code,nonnegative)||
       strings.Contains(code,"negative Go shift count")||strings.Contains(code,"typed_ir_goexit::negative_shift"){
     t.Fatal("different exact typed guard and ordinary nonnegative shift",err)
    }
    // An actual verifier-valid same-type alternative count slot has
    // identical type, physical source span, order and SSA identities.
    // The checked original source object's exact place must still bind it.
    block:=&site.owner.Blocks[site.block]
    load:=block.Instrs[site.index-1]
    if load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1||load.Results[0]!=old.Inputs[1]{
     t.Fatal("different actual direct sampled signed count")
    }
    place:=&site.owner.Places[load.Places[0]]
    prior:=place.Symbol
    if prior!=site.owner.Params[1]||p.Symbols[site.owner.Params[2]].Type!=place.Type{
     t.Fatal("different actual same-type alternate count source")
    }
    place.Symbol=site.owner.Params[2]
    verifyErr:=verifyTypedIR(p)
    accepted:=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr:=e.recoverInstruction(old)
    place.Symbol=prior
    if verifyErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
     t.Fatal("same typed wrong actual sampled count slot not refused/restored",verifyErr)
    }
    // Independent same-typed physical left/right shift token swap,
    // preserving both sampled source operands and result.
    wrong:=typedIRRecoverCopiedInstruction(old)
    if old.Token==token.SHL{wrong.Token=token.SHR}else{wrong.Token=token.SHL}
    physical:=&block.Instrs[site.index]
    *physical=wrong
    verifyErr=verifyTypedIR(p)
    accepted=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr=e.recoverInstruction(wrong)
    *physical=old
    if verifyErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
     t.Fatal("different actual checked shift operator retained authority",verifyErr)
    }
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(mapped,"recover_negative_shift()")!=1||!strings.Contains(mapped,"observe_recovery(go_recovery)")||
      string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime||
      !strings.Contains(typedIRRecoverRuntime,"GoLanguagePanicKind::NegativeShift")||
      !strings.Contains(typedIRRecoverRuntime,"runtime error: negative shift amount"){
    t.Fatal("different actual source-only private negative shift recovery counterpart")
   }
  })
 }
}
