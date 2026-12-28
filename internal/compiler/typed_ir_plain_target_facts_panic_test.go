package compiler

import (
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// Fresh target-constant source only, followed by actual native and
// Go-free generated fatal/normal controls. No recovery or foreign
// callable ownership is granted by the import leaf.
func TestTypedIRPlainPanicTargetConstantsActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const fatal=`package main
import r "runtime"
func checked(n int){
 if r.GOARCH=="amd64" && r.GOOS=="linux" && n<0{panic(n)}
 println(n)
}
func main(){checked(-19)}
`
 const marker="std::process::exit(2)"
 for _,row:=range []struct{name,source string;fatal bool}{
  {"fatal",fatal,true},
  {"normal-dot",strings.ReplaceAll(strings.Replace(strings.Replace(fatal,"r \"runtime\""," . \"runtime\"",1),"checked(-19)","checked(13)",1),"r.GO","GO"),false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked target-only plain panic source",e)}
  f:=readableStraightActualFunction(t,p,"checked")
  source:=p.SourcePackage(f.Package);target:=stock.runtimeTarget
  if source==nil||source.Info==nil||target==nil||target.stock==nil||len(source.Type.Imports())!=1||source.Type.Imports()[0]!=target.stock{
   t.Fatal("different actual target-only plain panic owner")
  }
  receipt,ok:=target.owners[source.Type]
  if !ok||receipt.imports!=1||receipt.goarch!=1||receipt.goos!=1||receipt.gosched!=0||
      !typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,target.stock){t.Fatal("different actual canonical target-only panic receipt")}
  if e=typedIRPlainStringPanicScope(p,q,f);e!=nil{t.Fatal("actual no-unwind target-only panic scope",e)}
  if typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,types.NewPackage("runtime","runtime")){t.Fatal("unrelated runtime package identity acquired panic authority")}
  stale:=receipt;stale.goos++
  target.owners[source.Type]=stale
  if typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,target.stock){t.Fatal("stale target receipt grants plain panic ownership")}
  target.owners[source.Type]=receipt
  var id *ast.Ident
  ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.Ident);ok&&source.Info.Uses[x]==target.stock.Scope().Lookup("GOARCH"){id=x};return true})
  if id==nil{t.Fatal("missing actual target source identifier")}
  original:=source.Info.Uses[id];source.Info.Uses[id]=types.Universe.Lookup("len")
  if typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,target.stock){t.Fatal("stale actual target checker identity grants panic ownership")}
  source.Info.Uses[id]=original
  if verifyTypedIR(p)!=nil||!typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,target.stock){t.Fatal("restored target-only panic receipt")}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual target-only source emission",e)}
  if strings.Count(readableStraightFunctionText(t,p,f),marker)!=1{t.Fatal("different sole actual plain panic exit")}
  if row.fatal{
   want:="panic: -19\n"
   typedIRNumericProductionParityCheckedStreams(t,"example.test/target-fact-plain-fatal",row.source,1,"",&want,typedIRNumericFatalObservation{markers:[]string{"panic: ",marker}})
  }else{
   typedIRNumericProductionParityExactStreams(t,"example.test/target-fact-plain-normal",row.source,"","13\n")
  }
 })}
 // A genuinely authenticated scheduler receipt is an adjacent stock
 // source positive but must never be a target-constants-only panic leaf.
 scheduler:=strings.Replace(strings.Replace(fatal,"func main(){","func worker(){}\nfunc main(){",1),"checked(-19)","go worker();r.Gosched();checked(-19)",1)
 p:=readableStraightActualSource(t,scheduler)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent scheduler stock preparation",e)}
 f:=readableStraightActualFunction(t,p,"checked")
 target:=stock.runtimeTarget;source:=p.SourcePackage(f.Package)
 if source==nil||target==nil||target.scheduler==nil||len(target.schedulerCalls)!=1||target.revalidate(p,p.StockProfile)!=nil{
  t.Fatal("missing actual adjacent canonical scheduler receipt")
 }
 if typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,target.stock){t.Fatal("scheduler acquired target-only plain panic ownership")}
 if e=typedIRPlainStringPanicScope(p,q,f);e==nil||!strings.Contains(e.Error(),"opaque imported package runtime"){t.Fatal("scheduler acquired plain panic scope",e)}
 // An actual entered defer in the panic owner remains outside the
 // existing plain no-unwind route even with the valid target receipt.
 active:=strings.Replace(strings.Replace(fatal,"func checked(n int){","func worker(){}\nfunc checked(n int){\n defer worker()",1),"checked(-19)","checked(-21)",1)
 p=readableStraightActualSource(t,active)
 q,stock,e=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent active defer source",e)}
 f=readableStraightActualFunction(t,p,"checked");source=p.SourcePackage(f.Package);target=stock.runtimeTarget
 if source==nil||target==nil||!typedIRPlainPanicTargetConstantsLeaf(p,q,source.Type,target.stock){t.Fatal("missing actual active-defer target receipt")}
 if e=typedIRPlainStringPanicScope(p,q,f);e==nil||!strings.Contains(e.Error(),"deferred registration requires the unwind owner"){t.Fatal("target facts widened actual active-defer authority",e)}
}
