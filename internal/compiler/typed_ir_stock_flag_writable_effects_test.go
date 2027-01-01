package compiler

import (
    "strings"
    "testing"
)

// This deliberately leaves actual stock action and runtime output
// authority absent. It checks the independent source receipt only.
func TestTypedIRFlagWritableEffectSourceCensus(t *testing.T){
    p,plan:=typedIRFlagBoundaryProgram(t,"")
    r,err:=prepareTypedIRFlagWritableEffects(plan)
    if err!=nil{t.Fatal(err)}
    if r.plan!=plan||r.stderr.Pkg()!=plan.os||r.fmtPkg!=plan.console||r.errorsPkg.Path()!="errors"||
        r.ioPkg.Path()!="io"||r.streamCensus==""||!r.flagInventory.same(plan.stock.inventory){
        t.Fatal("different actual flag writable effect receipt")
    }
    stale:=*r
    stale.streamCensus="different physical stock inventory"
    if err:=stale.revalidate(plan);err==nil{t.Fatal("accepted stale flag writable effect receipt")}
    if err:=r.revalidateFinal(nil,plan);err==nil||len(p.Compiler.files)!=0{
        t.Fatal("source-only flag writable receipt acquired runtime authority")
    }
}

func TestTypedIRFlagWritableEffectOtherSourceStderrRefused(t *testing.T){
    p,plan:=typedIRFlagBoundaryProgram(t,"import \"os\"\nfunc dormantStderr(){ _ = os.Stderr }")
    if r,err:=prepareTypedIRFlagWritableEffects(plan);err==nil||r!=nil||
        !strings.Contains(err.Error(),"additional actual source stderr observer"){
        t.Fatal("additional real source handle observer accepted",err)
    }
    if len(p.Compiler.files)!=0{t.Fatal("refused flag writable receipt emitted output")}
}
