package compiler

import (
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// A distinct recursive named pointer program composes only the already
// authenticated runtime target constants. No runtime operation or
// foreign ownership is added by the pointer planner.
func TestTypedIRRecursivePointerTargetConstantsSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const positive=`package main
import r "runtime"
type Link *Link
func push(old *Link)*Link{fresh:=new(Link);*fresh=old;return fresh}
func main(){
 one:=push(nil)
 two:=push(one)
 println(r.GOARCH=="amd64",r.GOOS=="linux",*two==one,*one==nil)
}
`
 for _,row:=range []struct{name,src string;accept bool}{
  {"target",positive,true},
  {"dot-target",strings.ReplaceAll(strings.Replace(positive,"r \"runtime\"",". \"runtime\"",1),"r.GO","GO"),true},
  {"foreign-stock",strings.Replace(strings.Replace(positive,"import r \"runtime\"","import r \"runtime\"\nimport \"fmt\"",1),"println(","fmt.Println(",1),false},
  {"runtime-call",strings.Replace(strings.Replace(positive,"func main(){","func worker(){}\nfunc main(){",1),"println(","go worker();r.Gosched();println(",1),false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.src)
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil{
   if row.accept||row.name=="runtime-call"{t.Fatal("actual target constant or scheduler source preparation",err)}
   t.Logf("adjacent checked preparation refusal: %v",err);return
  }
  if q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different actual prepared recursive pointer graph")}
  b:=q.familyBindings
  if row.name=="runtime-call"{
   target:=stock.runtimeTarget
   f:=readableStraightActualFunction(t,p,"main")
   source:=p.SourcePackage(f.Package)
   if source==nil||target==nil||target.scheduler==nil||len(target.schedulerCalls)!=1||target.revalidate(p,p.StockProfile)!=nil{t.Fatal("missing actual canonical scheduler preparation")}
   receipt,ok:=target.owners[source.Type]
   if !ok||receipt.imports!=1||receipt.goarch!=1||receipt.goos!=1||receipt.gosched!=1{t.Fatal("different actual scheduler owner census",receipt)}
   scheduler,workers:=0,0
   for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
    if op.Op==IRGo{workers++}
    if target.schedulerSymbol(op.Symbol){if err:=target.checkSchedulerCall(f,op);err!=nil{t.Fatal("different actual canonical scheduler call",err)};scheduler++}
   }}
   if scheduler!=1||workers!=1{t.Fatal("different actual scheduler call/worker roster",scheduler,workers)}
  }
  plan,err:=prepareTypedIRRecursivePointers(p,nil,nil,false,b,q)
  if !row.accept{
   if err==nil||plan!=nil{t.Fatal("other actual source import acquired recursive pointer ownership")}
   t.Logf("adjacent checked pointer refusal: %v",err);return
  }
  if err!=nil||plan==nil||len(plan.members)!=1{t.Fatal("actual target-only recursive pointer source",err)}
  if old,e:=prepareTypedIRRecursivePointers(p,nil,nil,false,b);e==nil||old!=nil{t.Fatal("import acquired pointer authority without checked planner")}
  target:=stock.runtimeTarget
  f:=readableStraightActualFunction(t,p,"main")
  source:=p.SourcePackage(f.Package)
  if target==nil||source==nil||source.Info==nil||len(source.Type.Imports())!=1||
     source.Type.Imports()[0]!=target.stock||target.scheduler!=nil||len(target.schedulerCalls)!=0{t.Fatal("different actual canonical target provider")}
  receipt,ok:=target.owners[source.Type]
  if !ok||receipt.imports!=1||receipt.goarch!=1||receipt.goos!=1||receipt.gosched!=0{t.Fatal("different exact source target constant census",receipt)}
  stale:=receipt;stale.goarch++;target.owners[source.Type]=stale
  bad,badErr:=prepareTypedIRRecursivePointers(p,nil,nil,false,b,q)
  target.owners[source.Type]=receipt
  if badErr==nil||bad!=nil{t.Fatal("stale copied target receipt acquired pointer authority")}
  // Actual checked target constant source identity is sampled anew.
  var use *ast.Ident
  ast.Inspect(f.Body,func(n ast.Node)bool{
   id,ok:=n.(*ast.Ident);if ok&&source.Info.Uses[id]==target.stock.Scope().Lookup("GOARCH"){use=id};return true
  })
  if use==nil{t.Fatal("missing exact checked target constant identifier")}
  old:=source.Info.Uses[use];source.Info.Uses[use]=types.Universe.Lookup("len")
  bad,badErr=prepareTypedIRRecursivePointers(p,nil,nil,false,b,q)
  source.Info.Uses[use]=old
  if badErr==nil||bad!=nil||verifyTypedIR(p)!=nil{t.Fatal("stale checked target identity acquired pointer authority")}
  restored,e:=prepareTypedIRRecursivePointers(p,nil,nil,false,b,q)
  if e!=nil||restored==nil{t.Fatal("restored checked source target pointer plan",e)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual source-only recursive pointer target emission",e)}
  raw:=string(p.Compiler.files["src/go_memory_types.rs"])
  if strings.Count(raw,"pub struct RecursivePointer_")!=1{t.Fatal("different actual finite pointer shell")}
  t.Logf("actual checked target constant imports=%d GOARCH=%d GOOS=%d nominal pointer SCC=%d, source emitted only",receipt.imports,receipt.goarch,receipt.goos,len(restored.members))
 })}
}
