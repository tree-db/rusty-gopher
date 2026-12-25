package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedIRDiagnosticExistingHandBodyBatchRisk(t *testing.T) {
	const source=`package main
func already(v int) int { return v+3 }
func retained(v int) int { return v-1 }
func first(v int) int { select { default: return already(v)+retained(v) } }
func discard(v int) {}
func second(v int) int { go discard(v); return already(v) }
func stillUsed(v int) int { return retained(v) }
func main(){ println(first(1),second(2),stillUsed(3)) }
`
	p:=diagnosticCheckedCommand(t,source)
	// Exercise the actual ordinary v1 checked declaration/manifest
	// selection. No Rust implementation or input program is executed.
	p.StockProfile=&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64"}
	root,err:=filepath.EvalSymlinks(p.Compiler.root)
	if err!=nil{t.Fatal(err)}
	m:=typedIRManualManifest{Schema:"go2rust-manual-adapters/v1",Adapters:[]typedIRManualEntry{}}
	for _,name:=range []string{"already","retained"}{
		body:=[]byte("pub(super) fn invoke(v: Arg0) -> Result0 { v.wrapping_add(3) }\n")
		if name=="retained"{body=[]byte("pub(super) fn invoke(v: Arg0) -> Result0 { v.wrapping_sub(1) }\n")}
		path:=name+".rs"
		if err=os.WriteFile(filepath.Join(root,path),body,0600);err!=nil{t.Fatal(err)}
		m.Adapters=append(m.Adapters,typedIRManualEntry{
			Package:"arbitrary/diagnostics",GoFile:"program.go",GoSHA256:typedIRManualDigest([]byte(source)),
			Function:name,RustFile:path,RustSHA256:typedIRManualDigest(body),Args:[]typedIRManualArgMode{typedIRManualValueArg},
		})
	}
	manifest:=filepath.Join(root,"manual.json")
	raw,err:=json.Marshal(m)
	if err!=nil{t.Fatal(err)}
	if err=os.WriteFile(manifest,raw,0600);err!=nil{t.Fatal(err)}
	if err=prepareTypedIRManualInput(p,manifest);err!=nil{t.Fatal(err)}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	id:=func(name string) string{return "go.func/v1:arbitrary/diagnostics#"+name}
	// Both replacements are actual current eligible original direct
	// demand owners; each independently refuses in a fresh scratch.
	candidates:=typedIRDiagnosticDirectManualCandidates(b)
	for _,name:=range []string{"first","second"}{
		origin:=diagnosticOrigin(t,p,name)
		if !candidates[origin]{t.Fatalf("missing direct original override candidate: %s",name)}
		scratch,err:=typedIRNewBodyDiagnosticScratch(p,nil)
		if err!=nil{t.Fatal(err)}
		result,err:=scratch.probe(origin)
		if err!=nil||result.stage!="lower"||result.failure==nil{
			t.Fatalf("missing independent actual body refusal: %s: %v %+v",name,err,result)
		}
	}
	owners:=typedIRDiagnosticManualReferenceOwners(b)
	wantAlready:=owners[id("already")]
	wantRetained:=owners[id("retained")]
	if len(owners)!=2||len(wantAlready)!=2||wantAlready[0]!=id("first")||wantAlready[1]!=id("second")||
		len(wantRetained)!=2||wantRetained[0]!=id("first")||wantRetained[1]!=id("stillUsed"){
		t.Fatalf("different checked current hand reference owner inventory: %+v",owners)
	}
	if got:=typedIRDiagnosticOverrideBatchRisks(owners,[]typedIRDiagnosticOverrideCandidate{{ID:id("first")}});len(got)!=0{
		t.Fatal("single replacement incorrectly covers all old hand references")
	}
	got:=typedIRDiagnosticOverrideBatchRisks(owners,[]typedIRDiagnosticOverrideCandidate{
		{ID:id("second")},{ID:id("first")},
	})
	if len(got)!=1||got[0].ExistingOverrideID!=id("already")||
		got[0].Kind!="all_observed_reference_owners_replaced"||
		len(got[0].ReplacingAllReferenceOwnerIDs)!=2||
		got[0].ReplacingAllReferenceOwnerIDs[0]!=id("first")||
		got[0].ReplacingAllReferenceOwnerIDs[1]!=id("second"){
		t.Fatalf("different potential batch ownership hazard: %+v",got)
	}
	// A missing exact checked graph cannot produce any advisory owner
	// roster. It is not a proof that hand references are absent.
	p2:=diagnosticCheckedCommand(t,source)
	if no:=typedIRDiagnosticManualReferenceOwners(&typedIRInstanceBindings{Program:p2});no!=nil{
		t.Fatal("missing checked graph produced manual reference authority")
	}
}
