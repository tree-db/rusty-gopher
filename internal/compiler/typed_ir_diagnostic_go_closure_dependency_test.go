package compiler

import "testing"

func TestTypedIRDiagnosticStaticGoClosureReference(t *testing.T){
    const source=`package main
func direct(v int){ go func(){ println(v) }() }
func main(){direct(1)}
`
    p:=diagnosticCheckedCommand(t,source)
    scratch,err:=typedIRNewBodyDiagnosticScratch(p,nil)
    if err!=nil{t.Fatal(err)}
    got,err:=scratch.probe(diagnosticOrigin(t,p,"direct"))
    if err!=nil||got.stage!="local_ir_checked"||got.function==nil||got.bindings==nil{
        t.Fatalf("missing independently verified immutable closure caller: %v %+v",err,got)
    }
    deps,err:=typedIRDiagnosticDirectDependencies(got.bindings,got.function)
    if err!=nil{t.Fatal(err)}
    if len(deps.Known)!=1||len(deps.Unresolved)!=0{t.Fatalf("different actual Go closure dependency census: %+v",deps)}
    edge:=deps.Known[0]
    span:=edge.Span
    if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||span.End<=span.Start||
        span.End>len(p.Files[span.File].Source)||edge.Kind!="go_closure_reference"||
        edge.Target.Role!="closure"||edge.Target.Closure==0||edge.Target.ProbeEligible||
        string(p.Files[span.File].Source[span.Start:span.End])!="func(){ println(v) }()"{
        t.Fatalf("different actual immutable closure source identity: %+v",edge)
    }
}
