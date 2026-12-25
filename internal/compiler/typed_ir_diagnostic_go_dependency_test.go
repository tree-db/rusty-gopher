package compiler

import "testing"

func TestTypedIRDiagnosticStaticGoDependency(t *testing.T){
    const source = `package main
func broken(v int) int { go println(); return v }
func plain(v int) int { return v+2 }
func direct(v int) { go broken(plain(v)) }
func main(){ direct(1) }
`
    p:=diagnosticCheckedCommand(t,source)
    id:=func(name string)string{return "go.func/v1:arbitrary/diagnostics#"+name}
    scratch,err:=typedIRNewBodyDiagnosticScratch(p,nil)
    if err!=nil{t.Fatal(err)}
    failed,err:=scratch.probe(diagnosticOrigin(t,p,"broken"))
    if err!=nil||failed.stage!="lower"||failed.failure==nil{
        t.Fatalf("did not observe independent actual worker refusal: %v %+v",err,failed)
    }
    scratch,err=typedIRNewBodyDiagnosticScratch(p,nil)
    if err!=nil{t.Fatal(err)}
    caller,err:=scratch.probe(diagnosticOrigin(t,p,"direct"))
    if err!=nil||caller.stage!="local_ir_checked"||caller.function==nil||caller.bindings==nil{
        t.Fatalf("missing independently verified Go caller: %v %+v",err,caller)
    }
    deps,err:=typedIRDiagnosticDirectDependencies(caller.bindings,caller.function)
    if err!=nil{t.Fatal(err)}
    if len(deps.Known)!=2||len(deps.Unresolved)!=0{t.Fatalf("different actual Go target census: %+v",deps)}
    found:=map[string]bool{}
    for _,edge:=range deps.Known{
        span:=edge.Span
        if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source){
            t.Fatalf("invalid actual invocation span: %+v",edge)
        }
        raw:=string(p.Files[span.File].Source[span.Start:span.End])
        if edge.Kind=="direct_go"&&edge.Target.DeclarationID==id("broken")&&raw=="broken(plain(v))"{
            found["go"]=true
        }else if edge.Kind=="direct_call"&&edge.Target.DeclarationID==id("plain")&&raw=="plain(v)"{
            found["argument"]=true
        }else{t.Fatalf("different ordinary/Go source identity: %+v",edge)}
    }
    if !found["go"]||!found["argument"]{t.Fatal("missing actual Go worker dependency or sampled argument call")}
    paths:=typedIRDiagnosticKnownBlocked(id("direct"),map[string]typedIRDiagnosticDependencies{id("direct"):deps},map[string]bool{id("broken"):true})
    if len(paths)!=1||paths[0].FailedDeclarationID!=id("broken")||len(paths[0].Path)!=2||
        paths[0].Path[0]!=id("direct")||paths[0].Path[1]!=id("broken"){
        t.Fatalf("missing deterministic blocked path through actual direct Go invocation: %+v",paths)
    }
}
