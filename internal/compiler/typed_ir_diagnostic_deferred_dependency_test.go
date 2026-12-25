package compiler

import (
	"testing"
)

func TestTypedIRDiagnosticStaticDeferredDependency(t *testing.T) {
	const source = `package main
func broken(v int) int { select { default: return v } }
func plain(v int) int { return v+2 }
func direct(v int) { defer broken(plain(v)) }
func indirect(f func(int)int,v int) { defer f(v) }
func main(){ direct(1); indirect(broken,2) }
`
	p := diagnosticCheckedCommand(t,source)
	id := func(name string) string {return "go.func/v1:arbitrary/diagnostics#"+name}
	direct := diagnosticOrigin(t,p,"direct")
	indirect := diagnosticOrigin(t,p,"indirect")
	broken := diagnosticOrigin(t,p,"broken")

	scratch,err := typedIRNewBodyDiagnosticScratch(p,nil)
	if err!=nil {t.Fatal(err)}
	failed,err := scratch.probe(broken)
	if err!=nil||failed.stage!="lower"||failed.failure==nil{
		t.Fatalf("did not observe independent actual refusal in deferred target: %v %+v",err,failed)
	}

	checked := map[string]typedIRDiagnosticDependencies{}
	for _,name:=range []string{"direct","indirect"} {
		origin:=direct
		if name=="indirect"{origin=indirect}
		scratch,err=typedIRNewBodyDiagnosticScratch(p,nil)
		if err!=nil{t.Fatal(err)}
		result,err:=scratch.probe(origin)
		if err!=nil||result.stage!="local_ir_checked"||result.function==nil||result.bindings==nil{
			t.Fatalf("missing locally verified caller %s: %v %+v",name,err,result)
		}
		deps,err:=typedIRDiagnosticDirectDependencies(result.bindings,result.function)
		if err!=nil{t.Fatal(err)}
		checked[id(name)]=deps
		if name=="direct"{
			if len(deps.Known)!=2||len(deps.Unresolved)!=0{
				t.Fatalf("different actual static target census: %+v",deps)
			}
			found:=map[string]bool{}
			for _,edge:=range deps.Known{
				span:=edge.Span
				if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||
					span.End<=span.Start||span.End>len(p.Files[span.File].Source){
					t.Fatalf("invalid actual call span: %+v",edge)
				}
				raw:=string(p.Files[span.File].Source[span.Start:span.End])
				if edge.Kind=="direct_defer"&&edge.Target.DeclarationID==id("broken")&&raw=="broken(plain(v))"{
					found["defer"]=true
				}else if edge.Kind=="direct_call"&&edge.Target.DeclarationID==id("plain")&&raw=="plain(v)"{
					found["argument"]=true
				}else{t.Fatalf("different ordinary/deferred source identity: %+v",edge)}
			}
			if !found["defer"]||!found["argument"]{t.Fatal("missing direct defer or its separately evaluated argument")}
		}else if len(deps.Known)!=0||len(deps.Unresolved)!=1||deps.Unresolved[0].Kind!="deferred_call"{
			t.Fatalf("indirect deferred call incorrectly assigned a known target: %+v",deps)
		}
	}
	paths:=typedIRDiagnosticKnownBlocked(id("direct"),checked,map[string]bool{id("broken"):true})
	if len(paths)!=1||paths[0].FailedDeclarationID!=id("broken")||
		len(paths[0].Path)!=2||paths[0].Path[0]!=id("direct")||paths[0].Path[1]!=id("broken"){
		t.Fatalf("missing deterministic known blocked path through actual static defer: %+v",paths)
	}
	if got:=typedIRDiagnosticKnownBlocked(id("indirect"),checked,map[string]bool{id("broken"):true});len(got)!=0{
		t.Fatal("inferred dependency through unproved indirect defer")
	}
}
