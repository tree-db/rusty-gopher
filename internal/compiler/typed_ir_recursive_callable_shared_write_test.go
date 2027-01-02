package compiler

import (
 "strings"
 "testing"
)

const rgSharedCallableCopiedCycle = `package main
type F func() F
func seed() F { return F(seed) }
func main(){ var current F=F(seed); tmp:=func()F{return current}; current=F(tmp); println(current!=nil) }
`
const rgSharedCallableMutualCycle = `package main
type F func() F
func main(){ var a,b F; a=func()F{return b}; b=func()F{return a}; println(a!=nil,b!=nil) }
`
const rgSharedCallableAcyclic = `package main
type F func() F
func seed() F { return F(seed) }
func main(){ current:=F(seed); tmp:=func()F{return current}; println(tmp!=nil,current!=nil) }
`
const rgSharedCallableAcyclicCopy = `package main
type F func() F
func seed() F { return F(seed) }
func main(){ current:=F(seed); tmp:=func()F{return current}; other:=F(tmp); current=F(seed); println(other!=nil,current!=nil) }
`

func TestTypedIRRecursiveCallableSharedWriteSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,layout:=range []string{"default","readable"}{
  for _,c:=range []struct{name,source string;refuse bool}{
   {"copied-cycle",rgSharedCallableCopiedCycle,true},
   {"mutual-cycle",rgSharedCallableMutualCycle,true},
   {"acyclic",rgSharedCallableAcyclic,false},
   {"acyclic-copy",rgSharedCallableAcyclicCopy,false},
   {"acyclic-closure-rebind",`package main
type F func() F
func seed() F { return F(seed) }
func main(){ other:=F(seed); current:=F(seed); incoming:=func()F{return other}; hold:=func()F{return current}; current=F(incoming); println(hold!=nil) }
`,true},
   {"nil-rebind",`package main
type F func() F
func seed() F { return F(seed) }
func main(){ current:=F(seed); hold:=func()F{return current}; current=nil; println(hold!=nil) }
`,false},
   {"copy-direct-unproved",`package main
type F func() F
func seed() F { return F(seed) }
func main(){ current:=F(seed); tmp:=F(seed); hold:=func()F{return current}; current=tmp; println(hold!=nil) }
`,true},
   {"borrowed-direct",`package main
type F func() F
func seed() F { return F(seed) }
func main(){ current:=F(seed); hold:=func()F{current=F(seed);return current}; println(hold!=nil) }
`,false},
   {"borrowed-call-unproved",`package main
type F func() F
func seed() F { return F(seed) }
func main(){ current:=F(seed); hold:=func()F{current=seed();return current}; println(hold!=nil) }
`,true},
   {"captured-formal-unproved",`package main
type F func() F
func seed() F { return F(seed) }
func hold(current F) F { tmp:=func()F{return current};return F(tmp) }
func main(){ println(hold(F(seed))!=nil) }
`,true},
  }{t.Run(layout+"-"+c.name,func(t *testing.T){
   p:=readableStraightActualSource(t,c.source);p.Compiler.typedIRReadableLocals=layout=="readable";p.Compiler.typedIRReadableModules=layout=="readable"
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual valid checked source graph",err)}
   b:=q.familyBindings
   if layout=="readable"{
    owner,e:=newTypedIRReadableModuleEmission(p,b)
    if e!=nil||owner==nil||owner.plan==nil{t.Fatal("actual readable owner",e)}
    p.readableModulePlan=owner.plan
   }
   plan,err:=prepareTypedIRRecursiveCallables(p,b);p.readableModulePlan=nil
   if c.refuse{
    if err==nil||plan!=nil||!strings.Contains(err.Error(),"shared capture writes require a proved capture-free source"){t.Fatal("expected conservative related-cell write refusal",err)}
    if len(p.Compiler.files)!=0{t.Fatal("source refusal emitted files")}
    t.Logf("ACTUAL_RECURSIVE_SHARED_WRITE_REFUSAL layout=%s case=%s",layout,c.name);return
   }
   if err!=nil||plan==nil||len(plan.members)!=1||!plan.relatedSharedCallableWrites(){t.Fatal("ordinary capture-free local cell writes",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary source emission",err)}
   counterpart:=string(p.Compiler.files["src/go/main.rs"])
   if p.readableModulePlan!=nil||!strings.Contains(counterpart,"crate::go_memory_types::RecursiveCallable_")||!strings.Contains(counterpart,"crate::go_callable::Func::new(move |"){t.Fatal("ordinary source counterpart/owner")}
   t.Logf("ACTUAL_RECURSIVE_SHARED_WRITE_SOURCE layout=%s case=%s",layout,c.name)
  })}
 }
}
