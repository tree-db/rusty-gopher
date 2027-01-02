package compiler

import (
    "strings"
    "testing"
)

func TestTypedIRRecursiveCallableCaptureReadableSource(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,c:=range []struct{name,source string}{
        {"original",rgRecursiveCaptureOriginal},
        {"renamed-shared-cell-rebind",rgRecursiveCaptureNeutral},
        {"ordinary-captured-callable",rgRecursiveCaptureOrdinary},
    } { t.Run(c.name,func(t *testing.T){
        p:=readableStraightActualSource(t,c.source)
        p.Compiler.typedIRReadableLocals=true
        p.Compiler.typedIRReadableModules=true
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err!=nil||q==nil||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual readable checked ordinary graph",err)}
        b:=q.familyBindings
        // Setting flags alone cannot authorize the ordinary readable
        // recursive carrier; the ordinary module owner is mandatory.
        if r,err:=prepareTypedIRRecursiveCallables(p,b);err==nil||r!=nil{t.Fatal("unowned readable recursive plan admitted")}
        owner,err:=newTypedIRReadableModuleEmission(p,b)
        if err!=nil||owner==nil||owner.plan==nil{t.Fatal("actual readable module owner",err)}
        p.readableModulePlan=owner.plan
        r,err:=prepareTypedIRRecursiveCallables(p,b)
        if c.name!="ordinary-captured-callable"{
            if err==nil||r!=nil||!strings.Contains(err.Error(),"directly retains its own shared capture cell"){t.Fatal("actual known direct self-retaining readable closure must be refused",err)}
            p.readableModulePlan=nil
            if len(p.Compiler.files)!=0{t.Fatal("source-only refusal emitted files")}
            t.Logf("ACTUAL_RECURSIVE_DIRECT_SELF_CAPTURE_REFUSAL case=%s layout=readable",c.name)
            return
        }
        if err!=nil||r==nil||len(r.members)!=1||!r.readableLayoutOwnership(){t.Fatal("actual checked readable recursive family",err)}
        p.readableModulePlan=nil
        if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary readable recursive source emission",err)}
        if p.readableModulePlan!=nil{t.Fatal("readable module ownership leaked")}
        carrier:=string(p.Compiler.files["src/go_memory_types.rs"])
        counterpart:=string(p.Compiler.files["src/go/main.rs"])
        root:=string(p.Compiler.files["src/main.rs"])
        alias:=owner.plan.packages[1]
        if alias==""||len(p.Compiler.files["src/"+alias+".rs"])==0||!strings.Contains(root,"mod "+alias+";")||
            !strings.Contains(carrier,"pub struct RecursiveCallable_")||
            !strings.Contains(counterpart,"crate::go_memory_types::RecursiveCallable_")||
            !strings.Contains(counterpart,"crate::go_callable::Func::new(move |"){t.Fatal("different ordinary readable recursive carrier/owner source")}
        t.Logf("ACTUAL_RECURSIVE_READABLE_SOURCE case=%s module=%s members=%d carrier=true closure=true ownerCleared=true",c.name,alias,len(r.members))
    }) }
    for _,c:=range []struct{name,source string}{
        {"aggregate",`package main
type F func()F
func f()F{return F(f)}
func main(){var x []F; x=append(x,F(f));println(x[0]!=nil)}
`},
        {"interface",`package main
type F func()F
func f()F{return F(f)}
func main(){var x any=F(f);println(x!=nil)}
`},
        {"defer",`package main
type F func()F
func f()F{return F(f)}
func main(){x:=F(f);defer x()}
`},
    } { t.Run(c.name,func(t *testing.T){
        p:=readableStraightActualSource(t,c.source)
        p.Compiler.typedIRReadableLocals=true
        p.Compiler.typedIRReadableModules=true
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{err=emitTypedIR(p,q)}
        if err==nil{t.Fatal("adjacent ordinary readable recursive callable admitted")}
    }) }
}
