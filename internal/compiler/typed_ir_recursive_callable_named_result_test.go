package compiler

import (
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

const rgNamedResultCallableCorrectionOriginal = `package main
 type F func() F
 func seed() F { return F(seed) }
 func makeF() (out F) { out = F(seed); return out() }
 func main() { println(makeF()!=nil) }
`
const rgNamedResultCallableCorrectionRenamed = `package main
 type Link func() Link
 func next() Link { return Link(next) }
 func build() (result Link) { other := Link(next); result=other; return result() }
 func main() { println(build()!=nil) }
`

func TestTypedIRRecursiveCallableNamedResultSource(t *testing.T) {
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,layout:=range []string{"default","readable"}{for _,c:=range []struct{name,source,fn string}{
  {"original",rgNamedResultCallableCorrectionOriginal,"makeF"},
  {"renamed",rgNamedResultCallableCorrectionRenamed,"build"},
 }{t.Run(layout+"-"+c.name,func(t *testing.T){
  p:=readableStraightActualSource(t,c.source)
  p.Compiler.typedIRReadableLocals=layout=="readable"
  p.Compiler.typedIRReadableModules=layout=="readable"
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked named-result graph",err)}
  b:=q.familyBindings
  if layout=="readable"{
   owner,err:=newTypedIRReadableModuleEmission(p,b)
   if err!=nil||owner==nil||owner.plan==nil{t.Fatal("actual readable module owner",err)}
   p.readableModulePlan=owner.plan
  }
  plan,err:=prepareTypedIRRecursiveCallables(p,b)
  if err!=nil||plan==nil||len(plan.members)!=1{t.Fatal("actual named-result recursive callable",err)}
  n,controls:=0,0
  for _,f:=range p.Functions{
   if f==nil||f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name!=c.fn{continue}
   source:=p.SourcePackage(f.Package)
   checked,ok:=source.Info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("actual checked function")}
   sig,ok:=checked.Type().(*types.Signature);if !ok||sig.Results().Len()!=1||len(f.Results)!=1{t.Fatal("actual checked result")}
   obj:=sig.Results().At(0);slot:=b.locals[f.Instance][obj]
   if slot==0||f.Results[0]!=slot||p.Symbols[slot].Object!=obj{t.Fatal("actual physical named result")}
   for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
    if op.Op!=IRCall||op.Callee==0{continue}
    expr,owner,_,ok:=typedIRWorkerLocalSource(b,f,op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
    if !ok||owner!=source{t.Fatal("actual checked named-result call")}
    ident,ok:=expr.(*ast.CallExpr).Fun.(*ast.Ident)
    if !ok||source.Info.Uses[ident]!=obj||!plan.localCallableSample(f,op.Callee,source,ident){t.Fatal("exact sampled named-result callable")}
    n++
    results,locals,params:=f.Results,f.Locals,f.Params
    // Alter only a copied roster and restore it before any other check.
    f.Results=nil
    if plan.localCallableSample(f,op.Callee,source,ident){t.Fatal("missing physical result roster admitted")};f.Results=results;controls++
    f.Locals=append(append([]IRSymbolID(nil),locals...),slot)
    if plan.localCallableSample(f,op.Callee,source,ident){t.Fatal("duplicate local roster admitted")};f.Locals=locals;controls++
    f.Params=append(append([]IRSymbolID(nil),params...),slot)
    if plan.localCallableSample(f,op.Callee,source,ident){t.Fatal("extra parameter membership admitted")};f.Params=params;controls++
    if c.name=="renamed"{
     other:=IRSymbolID(0)
     for _,id:=range locals{if id!=slot&&p.Symbols[id].Type==p.Symbols[slot].Type{if other!=0{t.Fatal("different local roster")};other=id}}
     if other==0{t.Fatal("missing same-type unrelated lexical local")}
     f.Results=[]IRSymbolID{other}
     if plan.localCallableSample(f,op.Callee,source,ident){t.Fatal("same-type result retarget admitted")};f.Results=results;controls++
    }
    if !plan.localCallableSample(f,op.Callee,source,ident)||verifyTypedIR(p)!=nil{t.Fatal("restored actual result slot lost")}
   }}
  }
  want:=3;if c.name=="renamed"{want=4};if n!=1||controls!=want{t.Fatal("different actual named-result/copy geometry",n,controls)}
  p.readableModulePlan=nil
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary named-result source emission",err)}
  carrier:=string(p.Compiler.files["src/go_memory_types.rs"])
  if !strings.Contains(carrier,"pub struct RecursiveCallable_"){t.Fatal("missing actual recursive carrier")}
  t.Logf("ACTUAL_NAMED_RESULT_CALLABLE_SOURCE layout=%s case=%s samples=%d copied=%d",layout,c.name,n,controls)
 })}}
}
