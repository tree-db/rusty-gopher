package compiler

// One emitter-local admission of an otherwise unowned direct fmt
// import, relative to the already bound ordinary original unit testing
// baseline. This is not a native fmt operation or a stock action.
import (
 "fmt"
 "go/types"
 "strings"
)

type typedIRTestingFmtRelativeStartupReceipt struct {
 p *IRProgram
 q *typedIRInterfacePlanner
 bindings *typedIRInstanceBindings
 stock *preparedTypedIRStock
 source *Package
 dep *types.Package
 lexical *rgUnitDormantFmtProof
 baseline *typedIRTestingFmtBaseline
 consumed, observedMain bool
 main string
}

func typedIRTestingFmtRelativeScope(e irRustEmitter)bool{
 p,q:=e.p,e.interfaces
 if p==nil||q==nil||p.Compiler==nil||q.familyBindings==nil||q.familyBindings.Graph==nil||
  q.familyBindings.Program!=p||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||
  q.stock.bindings!=q.familyBindings||!typedIRMathPureOrdinaryUnit(p,p.StockProfile)||
  !typedIRChannelOrdinaryOwnership(p)||p.pureSDKDiagnostic!=nil||
  p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
  p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
  p.readableModulePlan!=nil||p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||
  p.Compiler.heapClasses!=""||p.constantEarlyReturnExplicitAppend||p.selectedSourceModules!=nil||
  p.manualManifestPath!=""||len(p.manualInitializerOwners)!=0||e.ordinaryResource!=nil||
  q.familyBindings.Graph.archiveCutObservation!=nil||q.familyBindings.Graph.selectedSourceProgram!=nil||
  q.familyBindings.Graph.manualPlan!=nil{return false}
 return true
}

func prepareTypedIRTestingFmtRelativeStartup(e irRustEmitter,source *Package,dep *types.Package)(*typedIRTestingFmtRelativeStartupReceipt,error){
 bad:=func(why string)(*typedIRTestingFmtRelativeStartupReceipt,error){return nil,fmt.Errorf("unproved ordinary unit relative fmt edge: %s",why)}
 if !typedIRTestingFmtRelativeScope(e)||source==nil||source.Type==nil||dep==nil||dep.Path()!="fmt"{
  return bad("different actual ordinary unit source/stock scope")
 }
 p,q:=e.p,e.interfaces
 if q.standardUses[source.Type][dep]||q.ownsStandardImport(source.Type,dep){return bad("existing direct operation owns import")}
 if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 lexical,err:=rgUnitDormantFmtSource(p,q.familyBindings)
 if err!=nil{return nil,err}
 if lexical==nil||lexical.owner!=source||lexical.imported!=dep||lexical.final(q)!=nil{return bad("different complete dormant source/IR owner")}
 baseline,err:=prepareTypedIRTestingFmtBaseline(q.stock,source)
 if err!=nil{return nil,err}
 if baseline==nil||baseline.fmtPkg!=dep||baseline.stock!=q.stock||baseline.source!=source||baseline.iter!=q.stock.iterStartup{
  return bad("different existing testing startup baseline")
 }
 r:=&typedIRTestingFmtRelativeStartupReceipt{p:p,q:q,bindings:q.familyBindings,stock:q.stock,
  source:source,dep:dep,lexical:lexical,baseline:baseline}
 if err=r.revalidate(e);err!=nil{return nil,err}
 return r,nil
}

func(r *typedIRTestingFmtRelativeStartupReceipt) revalidate(e irRustEmitter)error{
 bad:=func()error{return fmt.Errorf("different final ordinary unit relative fmt transaction")}
 if r==nil||!typedIRTestingFmtRelativeScope(e)||r.p!=e.p||r.q!=e.interfaces||
  r.bindings!=r.q.familyBindings||r.stock!=r.q.stock||r.source==nil||r.source.Type==nil||r.dep==nil||
  r.lexical==nil||r.lexical.p!=r.p||r.lexical.b!=r.bindings||r.lexical.owner!=r.source||r.lexical.imported!=r.dep||
  r.baseline==nil||r.baseline.stock!=r.stock||r.baseline.source!=r.source||r.baseline.fmtPkg!=r.dep||
  r.baseline.iter==nil||r.baseline.iter!=r.stock.iterStartup||
  r.q.standardUses[r.source.Type][r.dep]||r.q.ownsStandardImport(r.source.Type,r.dep){return bad()}
 if err:=r.p.checkSourceSnapshot();err!=nil{return err}
 if err:=r.lexical.final(r.q);err!=nil{return err}
 return r.baseline.revalidate(r.stock,r.source)
}

func(r *typedIRTestingFmtRelativeStartupReceipt) consume(e irRustEmitter,source *Package,dep *types.Package)error{
 if r==nil||r.consumed||r.observedMain||r.source!=source||r.dep!=dep{return fmt.Errorf("different actual relative fmt import consumption")}
 if err:=r.revalidate(e);err!=nil{return err}
 r.consumed=true
 return nil
}

// Reuse the existing actual scheduler and original sequential Test
// harness. startupCode is a pure checked rendering, not a second action.
func(r *typedIRTestingFmtRelativeStartupReceipt) observeMain(e irRustEmitter,actual string)error{
 if r==nil||!r.consumed||r.observedMain||r.main!=""{return fmt.Errorf("missing single actual relative fmt import before test harness")}
 if err:=r.revalidate(e);err!=nil{return err}
 code,err:=r.baseline.iter.startupCode(e);if err!=nil{return err}
 if code==""||!strings.HasSuffix(code,"\n")||strings.Count(actual,code)!=1||
  !strings.HasPrefix(actual,"fn main() {\n"+code+"    let suite = crate::go_testing::Suite::default();\n"){
  return fmt.Errorf("different actual existing iter-before-Test startup emission")
 }
 r.main=actual;r.observedMain=true
 return nil
}

func(r *typedIRTestingFmtRelativeStartupReceipt) finish(e irRustEmitter,out map[string][]byte)error{
 if r==nil{return nil}
 if !r.consumed||!r.observedMain||r.main==""||!strings.HasSuffix(string(out["src/go_test_main.rs"]),r.main){
  return fmt.Errorf("missing complete relative fmt ordinary test emission")
 }
 if err:=r.revalidate(e);err!=nil{return err}
 code,err:=r.baseline.iter.startupCode(e);if err!=nil{return err}
 if strings.Count(string(out["src/go_test_main.rs"]),code)!=1{return fmt.Errorf("different final once-only existing iter startup")}
 return nil
}
