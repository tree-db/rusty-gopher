package compiler

import (
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedIRManualMaintenanceCandidateDenseRetainedIDs(t *testing.T) {
	const path="example.invalid/maintenance/mixed"
	p,first:=typedIRMaintenanceTestProgram(t,path,"both.go",
		"package main\nfunc Fold(v uint32) uint32 { return v+1 }\nfunc Other(v uint32) uint32 { return v*2 }\n","")
	pkg:=p.SourcePackage(1)
	second,ok:=pkg.Type.Scope().Lookup("Other").(*types.Func)
	if !ok{t.Fatal("missing actual second checked ordinary function")}
	originRows:=[]*types.Func{first,second}
	original:=&typedIRManualPlan{program:p,manifest:[]byte("original-plan"),byOrigin:map[*types.Func]*typedIRManualDecl{},
		byInitializer:map[*types.Initializer]*typedIRManualInitializerDecl{}}
	for j,o:=range originRows{
		owner,file,decl,err:=typedIRManualMaintenanceSource(p,o)
		if err!=nil{t.Fatal(err)}
		d:=&typedIRManualDecl{program:p,id:j+1,pkg:owner,file:file,decl:decl,origin:o,
			signature:o.Type().(*types.Signature),spec:typedIRManualEntry{Package:path,Function:o.Name(),
				GoFile:"both.go",GoSHA256:typedIRManualDigest(p.Files[file].Source),Args:[]typedIRManualArgMode{typedIRManualValueArg}},
			rust:[]byte{byte(j+1)}}
		original.decls=append(original.decls,d);original.byOrigin[o]=d
	}
	for _,removed:=range original.decls{
		next,err:=typedIRMaintenanceWithoutCandidate(original,removed)
		if err!=nil{t.Fatal(err)}
		if len(next.decls)!=1||len(next.byOrigin)!=1||next.byOrigin[removed.origin]!=nil{
			t.Fatal("candidate did not leave exactly one checked retained declaration")
		}
		d:=next.decls[0];before:=original.byOrigin[d.origin]
		if d==before||d.id!=1||next.byOrigin[d.origin]!=d||d.decl!=before.decl||d.signature!=before.signature{
			t.Fatal("retained candidate plan is not a dense, independently owned declaration")
		}
		d.spec.Args[0]=typedIRManualVisibleBytesArg
		d.rust[0]=9
		next.manifest[0]='X'
		if original.decls[0].id!=1||original.decls[1].id!=2||before.spec.Args[0]!=typedIRManualValueArg||
			before.rust[0]!=byte(before.id)||string(original.manifest)!="original-plan"||
			original.byOrigin[before.origin]!=before||original.byOrigin[removed.origin]!=removed{
			t.Fatal("candidate altered original manifest, declaration or source")
		}
	}
}

func TestTypedIRManualMaintenanceModuleSnapshot(t *testing.T) {
	root:=t.TempDir()
	root,err:=filepath.EvalSymlinks(root)
	if err!=nil{t.Fatal(err)}
	mod:=filepath.Join(root,"go.mod")
	sum:=filepath.Join(root,"go.sum")
	original:=[]byte("module example.invalid/maintained\n\ngo 1.26.3\n")
	if err=os.WriteFile(mod,original,0600);err!=nil{t.Fatal(err)}
	before,err:=typedIRCaptureMaintenanceModules(root)
	if err!=nil||len(before.files)!=2||before.files[0].absent||!before.files[1].absent{
		t.Fatalf("different ordinary module snapshot: %+v %v",before,err)
	}
	if err=typedIRRecheckMaintenanceModules(root,&before);err!=nil{t.Fatal(err)}
	// An explicit later module-file edit is not part of the captured
	// source selection, including a newly present empty sum file.
	if err=os.WriteFile(sum,[]byte{},0600);err!=nil{t.Fatal(err)}
	if err=typedIRRecheckMaintenanceModules(root,&before);err==nil{
		t.Fatal("new go.sum did not mark previous module input stale")
	}
	after,err:=typedIRCaptureMaintenanceModules(root)
	if err!=nil||after.files[1].absent{t.Fatalf("different present go.sum state: %+v %v",after,err)}
	if err=os.WriteFile(mod,[]byte("module example.invalid/maintained\n\ngo 1.26\n"),0600);err!=nil{t.Fatal(err)}
	if err=typedIRRecheckMaintenanceModules(root,&after);err==nil{t.Fatal("changed module source accepted as old selection")}
}
