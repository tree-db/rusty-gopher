package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "strings"
 "testing"
)

const typedIRRecoverSynchronousActiveNeutralSource=`package main
func run(action func(),label,detail string){
 defer func(){println(label,detail,recover()!=nil)}()
 action()
}
func main(){
 n,m:=4,11
 run(func(){n++;m++},"normal","steady")
 run(func(){m--;panic("edge")},"panic","changed")
 println(n,m)
}
`

func TestTypedIRRecoverSynchronousActiveActual(t *testing.T){
 // Preserve optional local use, but CI's maintained source observation
 // cannot succeed by skipping its required pinned profile.
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true")
 const source=typedIRRecoverSynchronousActiveNeutralSource
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked synchronous active source",e)}
 var why string
 prove:=func()*typedIRRecoverPlan{return prepareTypedIRRecoverObserved(p,q,func(s string){why=s})}
 plan:=prove()
 if plan==nil||plan.synchronous==nil||!plan.synchronous.current(p,q){t.Fatal("actual synchronous active recovery source refused",why)}
 receipt:=plan.synchronous.formal
 if len(receipt.targets)!=2||len(receipt.observerCaptures)!=2||!plan.directContext(receipt.observer)||len(plan.defers)!=1||
    len(plan.recoverCalls)!=1||len(plan.panicCalls)!=1||len(plan.nilCalls)!=0{t.Fatal("different actual active recovery context roster")}
 first,second:=receipt.targets[0].target,receipt.targets[1].target
 if len(first.Captures)!=2||len(second.Captures)!=1||first.Captures[1]!=second.Captures[0]{t.Fatal("different actual shared captured cell roster")}
 var firstStores []typedIRRecoverSite
 for _,b:=range first.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRStore{firstStores=append(firstStores,typedIRRecoverSite{first,b.ID,j})}
   if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("panic"){t.Fatal("unexpected panic in normal callback")}
 }}
 var panicSite typedIRRecoverSite
 for site:=range plan.panicCalls{panicSite=site}
 if panicSite.owner!=second||len(firstStores)!=2{t.Fatal("different actual callback store/panic roster")}
 var sourcePanic *ast.CallExpr
 ast.Inspect(second.Body,func(n ast.Node)bool{if c,ok:=n.(*ast.CallExpr);ok{if id,ok:=c.Fun.(*ast.Ident);ok&&id.Name=="panic"{sourcePanic=c}};return true})
 if sourcePanic==nil||second.Blocks[panicSite.block].Instrs[panicSite.index].Span!=p.SpanNode(sourcePanic){t.Fatal("different actual second source panic")}
 var printSite,nilSite typedIRRecoverSite
 for _,b:=range receipt.observer.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRIsNil{nilSite=typedIRRecoverSite{receipt.observer,b.ID,j}}
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){printSite=typedIRRecoverSite{receipt.observer,b.ID,j}}
 }}
 if printSite.owner==nil||nilSite.owner==nil||len(receipt.observer.Blocks[printSite.block].Instrs[printSite.index].Inputs)!=3{t.Fatal("missing actual captured label/recover print")}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual synchronous active source emission",e)}
 sourceBody:=readableStraightFunctionText(t,p,receipt.helper)
 if !strings.Contains(sourceBody,"go_deferred.push")||!strings.Contains(sourceBody,"recover_nil_call")||!strings.Contains(sourceBody,"_go_recover_capture_0"){t.Fatal("different actual synchronized recovery registration/invocation")}
 secondStore:=first.Blocks[firstStores[1].block].Instrs[firstStores[1].index]
 for _,tc:=range []struct{site typedIRRecoverSite;change func(*IRInstr)}{
  {firstStores[0],func(op *IRInstr){op.Places[0]=secondStore.Places[0]}},
  {printSite,func(op *IRInstr){op.Inputs[0],op.Inputs[1]=op.Inputs[1],op.Inputs[0]}},
  {nilSite,func(op *IRInstr){op.Token=token.EQL}},
  {panicSite,func(op *IRInstr){op.Span=p.SpanNode(second.Body.List[0])}},
 }{
  actual:=&tc.site.owner.Blocks[tc.site.block].Instrs[tc.site.index]
  old:=*actual;copy:=typedIRRecoverCopiedInstruction(old);tc.change(&copy);*actual=copy
  ordinary:=verifyTypedIR(p);fresh:=prove();current:=plan.synchronous.current(p,q)
  *actual=old
  if ordinary!=nil||fresh!=nil||current{t.Fatalf("different verifier-valid copied active recovery effect refusal: ordinary=%v current=%v reason=%s",ordinary,current,why)}
  if verifyTypedIR(p)!=nil||prove()==nil||!plan.synchronous.current(p,q){t.Fatal("restored actual active recovery proof")}
 }
 // Source/physical admission is complete before any application runs.
 const expected="normal steady false\npanic changed true\n5 11\n"
 typedIRNumericProductionParityExactStreams(t,"example.test/synchronous-active-recovery",source,"",expected)
}
