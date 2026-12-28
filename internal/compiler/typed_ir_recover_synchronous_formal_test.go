package compiler

import (
 "strings"
 "testing"
)

// Distinct source-only neutral: immutable func() first formal, two
// captured scalar helper formals, and two exact direct caller closures.
const typedIRRecoverSynchronousNeutralSource=`package main
func helper(action func(),tag,other string){
 defer func(){println(tag,other,recover()!=nil)}()
 action()
}
func main(){
 n,m:=2,7
 helper(func(){n++},"first","safe")
 helper(func(){m--;panic("stop")},"second","trap")
 println(n,m)
}
`
func TestTypedIRRecoverSynchronousFormalReceipt(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRRecoverSynchronousNeutralSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary checked synchronous source",err)}
 helper:=readableStraightActualFunction(t,p,"helper")
 prove:=func()(*typedIRRecoverSynchronousFormalReceipt,error){return prepareTypedIRRecoverSynchronousFormalTargets(p,q.familyBindings,helper)}
 receipt,e:=prove()
 if e!=nil||receipt==nil||receipt.program!=p||receipt.helper!=helper||receipt.argument!=0||receipt.formal!=helper.Params[0]||
     receipt.observer==nil||len(receipt.observerCaptures)!=2||receipt.observerCaptures[0]!=helper.Params[1]||receipt.observerCaptures[1]!=helper.Params[2]||
     !typedIRRecoverSynchronousBefore(receipt.observerFormation,receipt.registration)||!typedIRRecoverSynchronousBefore(receipt.registration,receipt.invocation)||
     len(receipt.targets)!=2{t.Fatal("different exact checked finite recovery source receipt",e)}
 first,second:=receipt.targets[0],receipt.targets[1]
 if first.target==nil||second.target==nil||first.target==second.target||first.target==receipt.observer||second.target==receipt.observer||
    len(first.captures)!=1||len(second.captures)!=1||first.captures[0]==second.captures[0]||
    !typedIRRecoverSynchronousBefore(first.formation,first.transfer)||!typedIRRecoverSynchronousBefore(second.formation,second.transfer)||
    !typedIRRecoverSynchronousBefore(first.transfer,second.formation){t.Fatal("different exact distinct caller targets")}
 for _,tc:=range []struct{name string;site typedIRRecoverSite;change func(*IRInstr)}{
  {"second-uses-earlier-same-signature-closure",second.transfer,func(op *IRInstr){op.Inputs[0]=first.value}},
  {"observer-capture-order",receipt.observerFormation,func(op *IRInstr){op.Places[0],op.Places[1]=op.Places[1],op.Places[0]}},
  {"second-capture-same-type-slot",second.formation,func(op *IRInstr){
   prior:=first.formation.owner.Blocks[first.formation.block].Instrs[first.formation.index]
   op.Places[0]=prior.Places[0]
  }},
 }{t.Run(tc.name,func(t *testing.T){
  ptr:=&tc.site.owner.Blocks[tc.site.block].Instrs[tc.site.index]
  old:=*ptr;copy:=typedIRRecoverCopiedInstruction(old);tc.change(&copy);*ptr=copy
  ordinary:=verifyTypedIR(p);bad,badErr:=prove();*ptr=old
  if ordinary!=nil||badErr==nil||bad!=nil{t.Fatalf("different actual verifier-valid copied synchronous source refusal: %v / %v",ordinary,badErr)}
  restored,restoreErr:=prove()
  if verifyTypedIR(p)!=nil||restoreErr!=nil||restored==nil||len(restored.targets)!=2{t.Fatal("restored exact finite source",restoreErr)}
 })}
 t.Logf("actual source-only synchronous formal=%d observer=%d captured=%v caller targets=%d/%d",receipt.formal,receipt.observer.Symbol,receipt.observerCaptures,first.target.Symbol,second.target.Symbol)
}
func TestTypedIRRecoverSynchronousFormalAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const original=typedIRRecoverSynchronousNeutralSource
 cases:=[]struct{name,source string}{
  {"stored-callback",strings.Replace(original,`helper(func(){n++},"first","safe")`,`stored:=func(){n++};helper(stored,"first","safe")`,1)},
  {"formal-reassigned",strings.Replace(original," action()"," action=func(){};action()",1)},
  {"helper-reference",strings.Replace(original,`helper(func(){n++},"first","safe")`,`alias:=helper;alias(func(){n++},"first","safe")`,1)},
  {"deferred-formal-capture",strings.Replace(original,"println(tag,other,recover()!=nil)","println(tag,other,action==nil,recover()!=nil)",1)},
  {"global-callback-store",strings.Replace(strings.Replace(original,"package main","package main\nvar outside int",1),"n++","n++;outside++",1)},
  {"opaque-callback-storage",strings.Replace(original,"n++","n++;var boxed any=n;_ = boxed",1)},
  {"reentered-transfer",strings.Replace(original,`helper(func(){n++},"first","safe")`,`for i:=0;i<2;i++{helper(func(){n++},"first","safe")}`,1)},
  {"recursive-entry",strings.Replace(original," println(n,m)"," if n<0{main()};println(n,m)",1)},
  {"entry-reference",strings.Replace(original," println(n,m)"," _=main;println(n,m)",1)},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  p:=readableStraightActualSource(t,tc.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil{t.Logf("actual adjacent ordinary preparation refused before any source authority: %v",e);return}
  if q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("invalid adjacent prepared source")}
  f:=readableStraightActualFunction(t,p,"helper")
  out,e:=prepareTypedIRRecoverSynchronousFormalTargets(p,q.familyBindings,f)
  if e==nil||out!=nil{t.Fatal("adjacent legal source acquired finite synchronous formal receipt")}
  t.Logf("actual ordinary verified adjacent source refused: %v",e)
 })}
}

// Both source/physical invocation boundaries must be independently
// rejoined even when ordinary typed verification still accepts copies.
func TestTypedIRRecoverSynchronousEntryAndImmediateTransfer(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRRecoverSynchronousNeutralSource)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked entry control source",e)}
 helper:=readableStraightActualFunction(t,p,"helper")
 prove:=func()(*typedIRRecoverSynchronousFormalReceipt,error){return prepareTypedIRRecoverSynchronousFormalTargets(p,q.familyBindings,helper)}
 if out,e:=prove();out==nil||e!=nil{t.Fatal("actual original once-only transfer source",e)}
 entry:=p.Function(p.Entry);if entry==nil||entry.Package==0||int(entry.Package)>=len(p.Packages){t.Fatal("missing actual entry package")}
 pkg:=&p.Packages[entry.Package]
 old:=pkg.InitFuncs
 pkg.InitFuncs=append(append([]IRSymbolID(nil),old...),p.Entry)
 ordinary:=verifyTypedIR(p);out,bad:=prove();pkg.InitFuncs=old
 if ordinary!=nil||out!=nil||bad==nil||!strings.Contains(bad.Error(),"entry in package initializer roster"){t.Fatal("copied verifier-valid initializer roster admitted entry",ordinary,bad)}
 if out,e:=prove();verifyTypedIR(p)!=nil||out==nil||e!=nil{t.Fatal("restored actual entry transfer receipt",e)}
 // The actual recursive entry source must reach the receipt; an
 // unrelated ordinary preparation error is not this source proof.
 recursive:=strings.Replace(typedIRRecoverSynchronousNeutralSource," println(n,m)"," if n<0{main()};println(n,m)",1)
 p=readableStraightActualSource(t,recursive)
 q,stock,e=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual legal recursive entry source",e)}
 helper=readableStraightActualFunction(t,p,"helper")
 if out,e:=prove();out!=nil||e==nil||!strings.Contains(e.Error(),"other checked entry source reference"){t.Fatal("recursive entry acquired once-only source receipt",e)}
 // A distinct legal source defer has identical argument/span custody;
 // changing only the opcode must not grant immediate transfer.
 deferred:=strings.Replace(typedIRRecoverSynchronousNeutralSource,`helper(func(){n++},"first","safe")`,`defer helper(func(){n++},"first","safe")`,1)
 p=readableStraightActualSource(t,deferred)
 q,stock,e=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual legal deferred transfer source",e)}
 helper=readableStraightActualFunction(t,p,"helper");entry=p.Function(p.Entry)
 var copied *IRInstr
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRDefer&&op.Symbol==helper.Symbol{if copied!=nil{t.Fatal("duplicate actual deferred helper source")};copied=&entry.Blocks[block.ID].Instrs[j]}
 }}
 if copied==nil{t.Fatal("missing actual direct deferred helper transfer")}
 if out,e:=prove();out!=nil||e==nil{t.Fatal("actual deferred transfer acquired source receipt")}
 oldOp:=*copied;copied.Op=IRCall
 ordinary=verifyTypedIR(p);out,bad=prove();*copied=oldOp
 if ordinary!=nil||out!=nil||bad==nil||!strings.Contains(bad.Error(),"checked immediate caller expression statement"){t.Fatal("copied verifier-valid defer-to-call source authority",ordinary,bad)}
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual deferred source IR")}
 if out,e:=prove();out!=nil||e==nil{t.Fatal("restored deferred transfer acquired synchronous receipt")}
}
