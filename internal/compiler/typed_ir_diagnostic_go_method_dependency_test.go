package compiler

import "testing"

func TestTypedIRDiagnosticStaticGoMethodDependency(t *testing.T){
    const source=`package main
type S struct { n int }
func (s S) work(v int){ go println() }
func plain(v int) int{return v+1}
func direct(v int){ go (S{1}).work(plain(v)) }
func main(){direct(1)}
`
    p:=diagnosticCheckedCommand(t,source)
    scratch,err:=typedIRNewBodyDiagnosticScratch(p,nil)
    if err!=nil{t.Fatal(err)}
    got,err:=scratch.probe(diagnosticOrigin(t,p,"direct"))
    if err!=nil||got.stage!="local_ir_checked"||got.function==nil||got.bindings==nil{
        t.Fatalf("missing independent actual method caller: %v %+v",err,got)
    }
    deps,err:=typedIRDiagnosticDirectDependencies(got.bindings,got.function)
    if err!=nil{t.Fatal(err)}
    if len(deps.Known)!=2||len(deps.Unresolved)!=0{t.Fatalf("different Go method dependency census: %+v",deps)}
    seen:=map[string]bool{}
    for _,edge:=range deps.Known{
        span:=edge.Span
        if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source){
            t.Fatalf("invalid actual method invocation source span: %+v",edge)
        }
        source:=string(p.Files[span.File].Source[span.Start:span.End])
        if edge.Kind=="direct_go_method"&&source=="(S{1}).work(plain(v))"&&edge.Target.Role=="method"{
            seen["receiver"]=true
        }else if edge.Kind=="direct_call"&&source=="plain(v)"&&edge.Target.DeclarationID=="go.func/v1:arbitrary/diagnostics#plain"{
            seen["argument"]=true
        }else{t.Fatalf("different actual direct method or argument edge: %+v",edge)}
    }
    if !seen["receiver"]||!seen["argument"]{t.Fatal("missing Go method target or separately sampled argument dependency")}
}
