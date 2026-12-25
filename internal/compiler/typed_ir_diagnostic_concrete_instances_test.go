package compiler

import (
	"strings"
	"testing"
)

func TestTypedIRDiagnosticObservedConcreteMethodAndGenericInstances(t *testing.T) {
	const source=`package main
type Gauge[T any] struct { Value T }
func (g Gauge[T]) Broken() T { select { default: return g.Value } }
func (g *Gauge[T]) Fine() T { return g.Value }
func Generic[T any](v T) T { select { default: return v } }
func Pass[T any](v T) T { return v }
type Plain struct { Value int }
func (p Plain) Broken() int { select { default: return p.Value } }
func (p *Plain) Fine() int { return p.Value }
func local() { type Local int; println(Generic(Local(1))) }
func main() {
	a:=Gauge[int]{Value:1}; b:=Gauge[string]{Value:"x"}
	println(a.Broken(), b.Broken(), a.Fine(), b.Fine(), Generic(2), Generic("ok"), Pass(3))
	p:=Plain{Value:9}; println(p.Broken(),p.Fine())
	local()
}
`
	p:=diagnosticCheckedCommand(t,source)
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	roots:=typedIRDiagnosticConcreteRoots(b)
	tx:=&typedIRDiagnosticTxn{program:p,root:p.Compiler.root,concreteProbeRoots:roots}
	funcID:=func(name string)string{return "go.func/v1:arbitrary/diagnostics#"+name}
	methodID:=func(name string)string{return "go.method/v1:arbitrary/diagnostics#Gauge."+name}
	for _,want:=range []struct{id string; args,failures,successes,unprobed int}{
		{funcID("Generic"),1,2,0,1},
		{funcID("Pass"),1,0,1,0},
		{methodID("Broken"),1,2,0,0},
		{methodID("Fine"),1,0,2,0},
		{"go.method/v1:arbitrary/diagnostics#Plain.Broken",0,1,0,0},
		{"go.method/v1:arbitrary/diagnostics#Plain.Fine",0,0,1,0},
	}{
		sources:=roots[want.id]
		if len(sources)!=want.failures+want.successes+want.unprobed{
			t.Fatalf("different actual observed instance count %s: %+v",want.id,sources)
		}
		d:=sources[0].decl
		if d.ProbeEligible||d.ManualContract!=nil{
			t.Fatal("concrete probe incorrectly widened original declaration/manual eligibility")
		}
		rows:=tx.probeConcreteDiagnosticRows(d)
		counts:=map[string]int{}
		instanceIDs:=map[IRInstanceID]bool{}
		for _,row:=range rows{
			counts[row.Status]++
			if row.Instance.DeclarationID!=want.id||instanceIDs[row.Instance.Instance]||len(row.Instance.TypeArguments)!=want.args{
				t.Fatalf("concrete identities were merged or lost: %+v",row)
			}
			instanceIDs[row.Instance.Instance]=true
			switch row.Status{
			case "direct_failure":
				f:=row.Failure
				if f==nil||f.Stage!="lower"||f.Reject.Detail!="select needs the IR channel selection runtime"||
					f.Span.File==0||int(f.Span.File)>=len(p.Files)||f.Span.Start<0||
					f.Span.End>len(p.Files[f.Span.File].Source)||f.Span.End<=f.Span.Start||
					!strings.HasPrefix(string(p.Files[f.Span.File].Source[f.Span.Start:f.Span.End]),"select {"){
					t.Fatalf("different actual independent concrete source refusal: %+v",row)
				}
			case "local_ir_checked":
				if row.Failure!=nil||row.Dependencies==nil{t.Fatalf("missing local concrete body receipt: %+v",row)}
			case "unprobed":
				if row.Failure!=nil||!strings.Contains(row.Reason,"local nominal"){
					t.Fatalf("unproved concrete nominal improperly admitted: %+v",row)
				}
			default:t.Fatalf("unknown concrete diagnostic outcome: %+v",row)
			}
		}
		if counts["direct_failure"]!=want.failures||counts["local_ir_checked"]!=want.successes||counts["unprobed"]!=want.unprobed{
			t.Fatalf("different independent concrete outcomes %s: %+v (%+v)",want.id,counts,rows)
		}
		group:=typedIRDiagnosticFunctionRow{typedIRDiagnosticDeclaration:d,Status:"unprobed"}
		var normal Reject
		for _,row:=range rows{if row.Failure!=nil{normal=row.Failure.Reject;break}}
		matched:=typedIRDiagnosticGroupConcrete(&group,rows,normal,"lower")
		if len(group.InstanceDiagnostics)!=len(rows)||group.ManualContract!=nil||group.Dependencies!=nil||
			matched!=(want.failures>0)||group.Status!=map[bool]string{true:"direct_failure",false:"local_ir_checked"}[want.failures>0]{
			t.Fatalf("different declaration grouping of exact instance results: %+v",group)
		}
	}
	// A captured source/instance is single-use and cannot be swapped
	// for another observed instance in an already-created scratch.
	broken:=roots[methodID("Broken")]
	scratch,err:=typedIRNewConcreteBodyDiagnosticScratch(p,broken[0])
	if err!=nil{t.Fatal(err)}
	if _,err=scratch.probeConcrete(broken[1]);err==nil||!scratch.used||scratch.p!=nil||scratch.b!=nil{
		t.Fatal("concrete diagnostic scratch accepted different observed root")
	}
	for _,f:=range p.Functions{
		if !typedIRDiagnosticPristine(f){t.Fatal("original demand graph was lowered or mutated by a scratch")}
	}
}
