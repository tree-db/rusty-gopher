package compiler

import(
 "go/ast"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIRRuntimeErrorCommaOKOrdinarySource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 fixture:=filepath.Join("..","..","tooling","ci","testdata","ordinary-runtime-error-comma-ok-recovery-parity")
 mod,err:=os.ReadFile(filepath.Join(fixture,"go.mod"))
 if err!=nil||len(mod)!=59||typedIRManualDigest(mod)!="7ccf961027f4bae6a82d6e940fe28dc0b873b496e9d36d6fd7114c345e90b9ca"{t.Fatal("actual pinned neutral module",err)}
 main,err:=os.ReadFile(filepath.Join(fixture,"main.go"))
 if err!=nil||len(main)!=955||typedIRManualDigest(main)!="f858eed0b379fd678b35a929763325b9e1d7859f7cc37eb9d71b30436cd8c790"{t.Fatal("actual pinned neutral source",err)}
 dir:=t.TempDir()
 for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{if err=os.WriteFile(filepath.Join(dir,name),raw,0600);err!=nil{t.Fatal(err)}}
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil||p.StockProfile==nil{t.Fatal("actual checked neutral source",err)}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||stock.runtimeTarget==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual verified ordinary stock graph",err)}
 var detail string
 plan:=prepareTypedIRRecoverObserved(p,q,func(x string){detail=x})
 if plan==nil{
  typedIRRuntimeErrorTypeDiagnostic(t,p)
  for _,f:=range p.Functions{
   if f.Decl==nil||(f.Decl.Name.Name!="guarded"&&f.Decl.Name.Name!="direct"){continue}
   t.Logf("RUNTIME_ERROR_COMMA_FRAME actual_symbol=%d locals=%v values=%v places=%v",f.Symbol,f.Locals,f.Values,f.Places)
   for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{t.Logf("RUNTIME_ERROR_COMMA_ROW block=%d row=%d op=%+v",block.ID,j,op)}
    t.Logf("RUNTIME_ERROR_COMMA_TERM block=%d term=%+v",block.ID,block.Term)}
   for _,id:=range f.Locals{t.Logf("RUNTIME_ERROR_COMMA_LOCAL symbol=%d row=%+v",id,p.Symbols[id])}
  }
  t.Fatalf("actual scoped runtime.Error comma-ok plan refused: %s",detail)
 }
 if len(plan.errorProjections)!=2||len(plan.errorProjectionSites)!=4||len(plan.namedRegistrations)!=6||
    len(plan.divisions)!=2||len(plan.panicCalls)!=2||len(plan.recoverCalls)!=2||len(plan.literals)!=0||
    len(plan.interfaceFrames)!=0||len(stock.runtimeTarget.errorTypeSites)!=2{
  t.Fatal("different actual complete runtime.Error neutral plan roster")
 }
 seen:=map[string]bool{}
 for f,projection:=range plan.errorProjections{
  if f.Decl==nil||projection==nil||projection.comma==nil||projection.comma.typ!=stock.runtimeTarget.errorType||
     !typedIRRecoverRuntimeErrorCommaOKCurrent(p,q,projection){t.Fatal("missing actual comma-ok source/physical callback receipt")}
  name:=f.Decl.Name.Name
  if seen[name]||name!="guarded"&&name!="direct"{t.Fatal("different actual neutral callback",name)}
  seen[name]=true
  comma:=projection.comma
  _,inverted:=ast.Unparen(comma.condition.Cond).(*ast.UnaryExpr)
  if (name=="guarded")!=inverted||(name=="guarded")!=(projection.nilTest.owner==f)||
     len(projection.assertionOp.Results)!=2||projection.assertionOp.Results[0]!=projection.errorValue||
     projection.assertionOp.Results[1]!=comma.ok||projection.errorCallOp.Inputs[0]!=comma.receiver||
     comma.receiver==projection.errorValue||comma.errorSlot==comma.okSlot{
   t.Fatal("different actual assertion local/Boolean/receiver or true-edge shape",name)
  }
  count:=0
  for _,target:=range plan.namedRegistrations{if target==f{count++}}
  if count!=3{t.Fatal("different actual callback owner count",name,count)}
  // Swap the actual conditional target orientation without changing
  // any producer, assertion, local, receiver or marker instruction.
  // The complete ordinary verifier still accepts this copied geometry;
  // the specialized source/edge proof and live marker must refuse it.
  adverse:=func(id IRBlockID){
   t.Helper()
   if id==0||int(id)>=len(f.Blocks){t.Fatal("different actual guarded block")}
   block:=&f.Blocks[id]
   old:=block.Term
   if old.Kind!=IRBranch||len(old.Targets)!=2||old.Targets[0]==old.Targets[1]{t.Fatal("different actual conditional term")}
   changed:=old
   changed.Targets=append([]IRBlockID(nil),old.Targets...)
   changed.Targets[0],changed.Targets[1]=changed.Targets[1],changed.Targets[0]
   block.Term=changed
   if err:=verifyTypedIR(p);err!=nil{block.Term=old;t.Fatal("counterfactual must remain ordinary verifier-valid",err)}
   if typedIRRecoverRuntimeErrorCommaOKCurrent(p,q,projection)||prepareTypedIRRecover(p,q)!=nil{
    block.Term=old;t.Fatal("source-stale guarded runtime.Error projection accepted",name)
   }
   site:=projection.assertion
   emitter:=irRustEmitter{p:p,fn:f,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
   if code,err:=emitter.recoverErrorObservationInstruction(site,projection.assertionOp);err==nil||code!=""{
    block.Term=old;t.Fatal("live comma-ok marker accepted stale guard",name,err)
   }
   block.Term=old
   if err:=verifyTypedIR(p);err!=nil||!typedIRRecoverRuntimeErrorCommaOKCurrent(p,q,projection){
    t.Fatal("restored original runtime.Error source/physical receipt",name,err)
   }
  }
  adverse(comma.guard.block)
  if name=="guarded"{adverse(projection.nilTest.block)}
  // The actual bound method receiver sample uses the call span,
  // while its whole Place independently retains the identifier span.
  // A structurally valid copied Place with the broad call span must
  // not substitute for that original checked source receiver place.
  var receiverPlace IRPlaceID
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if len(op.Results)!=1||op.Results[0]!=comma.receiver{continue}
   if receiverPlace!=0||op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("different actual receiver load")}
   receiverPlace=op.Places[0]
  }}
  if receiverPlace==0||int(receiverPlace)>=len(f.Places){t.Fatal("missing actual receiver place")}
  originalPlace:=f.Places[receiverPlace]
  if originalPlace.Span==projection.errorCallOp.Span{t.Fatal("receiver place did not retain its distinct source identifier span")}
  changedPlace:=originalPlace
  changedPlace.Span=projection.errorCallOp.Span
  f.Places[receiverPlace]=changedPlace
  if err:=verifyTypedIR(p);err!=nil{f.Places[receiverPlace]=originalPlace;t.Fatal("receiver place counterfactual must remain verifier-valid",err)}
  if typedIRRecoverRuntimeErrorCommaOKCurrent(p,q,projection)||prepareTypedIRRecover(p,q)!=nil{
   f.Places[receiverPlace]=originalPlace;t.Fatal("stale original receiver place source accepted",name)
  }
  site:=projection.errorCall
  emitter:=irRustEmitter{p:p,fn:f,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
  if code,err:=emitter.recoverErrorObservationInstruction(site,projection.errorCallOp);err==nil||code!=""{
   f.Places[receiverPlace]=originalPlace;t.Fatal("live marker accepted stale original receiver place",name,err)
  }
  f.Places[receiverPlace]=originalPlace
  if err:=verifyTypedIR(p);err!=nil||!typedIRRecoverRuntimeErrorCommaOKCurrent(p,q,projection){
   t.Fatal("restored original checked receiver place",name,err)
  }
 }
 if !seen["guarded"]||!seen["direct"]{t.Fatal("incomplete actual neutral callbacks")}
 // Source-only checked adjacent legal program: a Boolean guard exists
 // but the Error() receiver is actually reached after its false-edge
 // join. No recovery emitter or native command is run for this source.
 bad:=typedIRRuntimeErrorTypeFixture(t,`package main
import "runtime"
func observe(){v:=recover();e,ok:=v.(runtime.Error);if ok{println("ok")};println(e.Error())}
func owner(){defer observe();panic("ordinary")}
func main(){owner()}
`)
 badQ,badStock,err:=typedIRErrorsJoinPrepareOrdinary(bad)
 if err!=nil||badQ==nil||badStock==nil||verifyTypedIR(bad)!=nil{t.Fatal("adjacent legal source must first have actual verified ordinary graph",err)}
 detail=""
 if prepareTypedIRRecoverObserved(bad,badQ,func(x string){detail=x})!=nil||!strings.Contains(detail,"actual checked assertion bool guard and success edge"){
  t.Fatal("adjacent false-edge reachable Error must fail the actual success-edge proof",detail)
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual admitted neutral typed source emission before any native parity",err)}
 rust:=string(p.Compiler.files["src/go/main.rs"])
 if strings.Count(rust,".assert_runtime_error()")!=2||strings.Count(rust,".error_text()")!=2||
    len(p.Compiler.files["src/go_recover.rs"])==0||!strings.Contains(rust,"observe_recovery(go_recovery)"){
  t.Fatal("different actual scoped Rust projection markers or linked recovery source")
 }
 t.Log("RUNTIME_ERROR_COMMA_OK_SOURCE actual two scoped callbacks / six registrations / two runtime-error and two String trap sites / exact positive, negative and optional nil guard source+physical control; Go-free Rust source emitted, ordinary execution follows separate maintained hook")
}
