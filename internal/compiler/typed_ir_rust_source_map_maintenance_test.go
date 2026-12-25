package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// These tests execute the real checked source/IR emitter and actual
// maintenance regeneration transaction, not a hand-constructed ownership
// manifest. They do not execute the source program or Cargo; separate
// diagnostic parser controls below use authored Cargo protocol events.
func typedIRMaintenanceMapProgram(t *testing.T,root string)*IRProgram{
	t.Helper()
	fs:=token.NewFileSet()
	files:=[]*ast.File{}
	captured:=map[*ast.File][]byte{}
	for _,name:=range []string{"main.go","score.go"}{
		path:=filepath.Join(root,name)
		raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
		file,err:=parser.ParseFile(fs,path,raw,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
		files=append(files,file);captured[file]=raw
	}
	info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
		Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
		Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
		Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
	sizes:=types.SizesFor("gc","amd64")
	pkg,err:=(&types.Config{GoVersion:"go1.26",Sizes:sizes}).Check("arbitrary/maintenance-map",fs,files,info)
	if err!=nil{t.Fatal(err)}
	owner:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:root},
		Type:pkg,Info:info,Files:files,State:2}
	c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{pkg.Path():owner}}
	p,err:=newTypedIRProgram(c,captured);if err!=nil{t.Fatal(err)}
	p.GoSizes=sizes;p.StockPaths=map[string]bool{}
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64"}
	return p
}

type typedIRMaintenanceMapTestOutput struct {
	files map[string][]byte
	sourceMap *typedIRRustSourceMap
	report *typedIRManualMaintenanceReport
	changes []typedIRProjectChange
}

func typedIRMaintenanceMapTestGenerate(t *testing.T,root,out,previous,manual,candidate string,wantMap bool)typedIRMaintenanceMapTestOutput{
	t.Helper()
	p:=typedIRMaintenanceMapProgram(t,root)
	modules,err:=typedIRCaptureMaintenanceModules(root);if err!=nil{t.Fatal(err)}
	tx,err:=prepareTypedIRManualMaintenance(p,typedIRMaintenanceOptions{Enabled:true,Previous:previous,Candidate:candidate},out,&modules)
	if err!=nil{t.Fatal(err)}
	if manual!=""{if err=prepareTypedIRManualInput(p,manual);err!=nil{t.Fatal(err)}}
	if err=tx.attach();err!=nil{t.Fatal(err)}
	b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different test local roots: %v",err)}
	q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different test dynamic roots: %v",err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	var capture *typedIRRustSourceMapCapture
	if wantMap{
		capture,err=newTypedIRRustSourceMapCapture(p,b);if err!=nil{t.Fatal(err)}
		if err=tx.attachRustSourceMap(capture);err!=nil{t.Fatal(err)}
	}
	if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal(err)}
	if _,exists:=p.Compiler.files[typedIRRustSourceMapPath];exists{t.Fatal("maintenance map finalized before report")}
	report,changes,err:=tx.finish(b,capture);if err!=nil{t.Fatal(err)}
	files:=p.Compiler.files
	if err=os.Mkdir(out,0700);err!=nil{t.Fatal(err)}
	for path,raw:=range files{
		name:=filepath.Join(out,filepath.FromSlash(path))
		if err=os.MkdirAll(filepath.Dir(name),0700);err!=nil{t.Fatal(err)}
		if err=os.WriteFile(name,raw,0600);err!=nil{t.Fatal(err)}
	}
	exact,err:=typedIRProjectReadPrevious(out);if err!=nil{t.Fatal(err)}
	if !typedIRRustCheckSame(exact,files){t.Fatal("different physically emitted maintenance ledger")}
	var m *typedIRRustSourceMap
	if wantMap{
		var mapped map[string][]byte
		m,mapped,err=typedIRReadRustSourceMap(out)
		if err!=nil||!typedIRRustCheckSame(mapped,files)||m.Scope!="emitted"||m.Schema!=typedIRRustSourceMapMaintenanceSchema{t.Fatalf("different actual emitted maintenance map: %v",err)}
		outer,err:=typedIRRustSourceMapMaintenanceOwnership(*m,files[typedIRRustSourceMapPath])
		if err!=nil||!bytes.Equal(outer,files[typedIRProjectOwnershipPath]){t.Fatalf("different checked outer map envelope: %v",err)}
	}else if _,exists:=files[typedIRRustSourceMapPath];exists{t.Fatal("ordinary no-map maintenance output changed")}
	return typedIRMaintenanceMapTestOutput{files:files,sourceMap:m,report:report,changes:changes}
}

func TestTypedIRMaintenanceEmittedRustMapLifecycle(t *testing.T){
	root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
	outputs,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
	const score="package main\nfunc score(v int) int { return v+2 }\n"
	const hand="pub(super) fn invoke(v: Arg0) -> Result0 { v.wrapping_add(2) }\n"
	const id="go.func/v1:arbitrary/maintenance-map#score"
	write:=func(rel,body string){
		t.Helper()
		path:=filepath.Join(root,rel)
		if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
		if err:=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
	}
	write("go.mod","module arbitrary/maintenance-map\n\ngo 1.26.0\n")
	write("score.go",score)
	write("main.go","package main\nfunc main(){ println(score(4)) }\n")
	write("owned/bridge.rs","use super::{Arg0, Result0};\n"+hand)
	m:=typedIRManualManifest{Schema:"go2rust-manual-adapters/v1",Adapters:[]typedIRManualEntry{{
		Package:"arbitrary/maintenance-map",GoFile:"score.go",GoSHA256:typedIRManualDigest([]byte(score)),
		Function:"score",RustFile:"bridge.rs",RustSHA256:typedIRManualDigest([]byte("use super::{Arg0, Result0};\n"+hand)),Args:[]typedIRManualArgMode{typedIRManualValueArg},
	}}}
	manifest,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
	write("owned/manual.json",string(manifest))
	manual:=filepath.Join(root,"owned","manual.json")
	baseDir:=filepath.Join(outputs,"base")
	plainDir:=filepath.Join(outputs,"plain")
	regeneratedDir:=filepath.Join(outputs,"regenerated")
	candidateDir:=filepath.Join(outputs,"candidate")
	promotedDir:=filepath.Join(outputs,"promoted")
	plain:=typedIRMaintenanceMapTestGenerate(t,root,plainDir,"",manual,"",false)
	base:=typedIRMaintenanceMapTestGenerate(t,root,baseDir,"",manual,"",true)
	// Adding the emitted map changes only the generated ownership
	// envelope and adds the map, not any actual Rust or report bytes.
	if len(base.files)!=len(plain.files)+1{t.Fatal("different optional maintenance map output roster")}
	for path,raw:=range plain.files{
		if path==typedIRProjectOwnershipPath{continue}
		if !bytes.Equal(raw,base.files[path]){t.Fatalf("source-map option changed prior generated bytes %s",path)}
	}
	legacy,_,err:=typedIRRustCheckSnapshot(plainDir)
	if err!=nil||legacy.Scope!="legacy_manual_only"||legacy.Schema!=typedIRRustSourceMapSchema{t.Fatalf("legacy maintenance map compatibility: %v",err)}

	// The on-disk writer/reader agreement is explicit. A v1 emitted tag
	// cannot masquerade as the v2 outer-ledger envelope; a v2 tag cannot
	// omit the inner maintenance receipt. The legacy derived v1 map above
	// remains readable with hand-only scope.
	downgraded:=*base.sourceMap
	downgraded.Schema=typedIRRustSourceMapSchema
	if raw,err:=typedIRRustSourceMapEncode(downgraded);err!=nil{t.Fatal(err)}else if _,err=typedIRRustSourceMapDecode(raw);err==nil{
		t.Fatal("accepted v1 emitted tag on a maintenance envelope")
	}
	missingReceipt:=*base.sourceMap
	missingReceipt.Ownership.Files=nil
	for _,row:=range base.sourceMap.Ownership.Files{
		if row.Path!=typedIRManualMaintenancePath{missingReceipt.Ownership.Files=append(missingReceipt.Ownership.Files,row)}
	}
	if raw,err:=typedIRRustSourceMapEncode(missingReceipt);err!=nil{t.Fatal(err)}else if _,err=typedIRRustSourceMapDecode(raw);err==nil{
		t.Fatal("accepted v2 emitted tag without maintenance receipt")
	}

	checkRoles:=func(out typedIRMaintenanceMapTestOutput,manualSelected bool){
		t.Helper()
		roles:=map[string]int{}
		for _,file:=range out.sourceMap.Files{
			for _,row:=range file.Ranges{if row.DeclarationID==id{
				if row.GoFile!="score.go"||row.GoSHA256!=typedIRManualDigest([]byte(score)){
					t.Fatal("different stable original manual declaration source identity")
				}
				roles[row.Ownership]++
			}}
		}
		if manualSelected{
			if roles[typedIRRustDiagnosticHandwrittenAdapter]!=1||roles[typedIRRustDiagnosticGeneratedABIBridge]!=2||roles[typedIRRustDiagnosticGeneratedBody]!=0{
				t.Fatalf("different actual mixed map ownership: %+v",roles)
			}
		}else if roles[typedIRRustDiagnosticGeneratedBody]!=1||roles[typedIRRustDiagnosticHandwrittenAdapter]!=0||roles[typedIRRustDiagnosticGeneratedABIBridge]!=0{
			t.Fatalf("different generated candidate/promotion ownership: %+v",roles)
		}
	}
	checkRoles(base,true)
	write("main.go","package main\nfunc main(){ println(score(7)) }\n")
	regenerated:=typedIRMaintenanceMapTestGenerate(t,root,regeneratedDir,baseDir,manual,"",true)
	checkRoles(regenerated,true)
	if bytes.Equal(base.files["src/go/main.rs"],regenerated.files["src/go/main.rs"]){t.Fatal("generated caller edit missing")}
	for _,row:=range regenerated.report.Declarations{
		if row.ID==id{
			if row.Ownership!="manual"||!bytes.Equal(base.files[row.SnapshotPath],regenerated.files[row.SnapshotPath])||
				!bytes.Equal(base.files[row.WrapperPath],regenerated.files[row.WrapperPath]){
				t.Fatal("regeneration replaced or changed hand assets")
			}
		}
	}
	old,err:=typedIRProjectReadPrevious(baseDir)
	if err!=nil||!typedIRRustCheckSame(old,base.files){t.Fatal("prior generation changed")}
	candidate:=typedIRMaintenanceMapTestGenerate(t,root,candidateDir,regeneratedDir,manual,id,true)
	checkRoles(candidate,false)
	if candidate.report.CandidateStatus!="compiler_generated_candidate_not_promoted"||candidate.report.CandidateID!=id{
		t.Fatal("mapped candidate silently promoted")
	}
	promoted:=typedIRMaintenanceMapTestGenerate(t,root,promotedDir,regeneratedDir,"","",true)
	checkRoles(promoted,false)
	if len(promoted.report.Promoted)!=1||promoted.report.Promoted[0]!=id{
		t.Fatal("missing deliberate maintenance promotion")
	}
	live,err:=os.ReadFile(filepath.Join(root,"owned","bridge.rs"))
	if err!=nil||string(live)!="use super::{Arg0, Result0};\n"+hand{t.Fatal("hand source changed during regeneration or promotion")}

	// Authored protocol control against the actual emitted mixed map,
	// not a claim about a real failing compiler process. Distinguish
	// handwritten and generated owners even in maintenance output.
	input:=typedIRRustDiagnosticInputs{Root:regeneratedDir,PackageID:"maintenance-map-protocol-control",Files:regenerated.sourceMap.Files}
	events:=[]any{}
	wantOwners:=[]typedIRCargoDiagnosticOwner{}
	for _,file:=range input.Files{
		for _,row:=range file.Ranges{
			if row.Ownership==typedIRRustDiagnosticHandwrittenAdapter||row.Ownership==typedIRRustDiagnosticGeneratedBody{
				span:=typedIRDiagnosticTestSpan(file.Path,file.Bytes,row.Start,row.Start+1,true)
				events=append(events,typedIRDiagnosticTestEvent(input.PackageID,input.Root,typedIRDiagnosticTestMessage("error","authored diagnostic mapping control",[]any{span},nil)))
				wantOwners=append(wantOwners,typedIRCargoDiagnosticOwner{DeclarationID:row.DeclarationID,Ownership:row.Ownership})
			}
		}
	}
	events=append(events,map[string]any{"reason":"build-finished","success":false})
	raw:=typedIRDiagnosticTestJSON(t,events...)
	r:=typedIRCargoDiagnosticReport(raw,nil,typedIRCargoDiagnosticStatus{Exited:true,Code:101},input)
	if len(wantOwners)<2||len(r.Diagnostics)!=len(wantOwners){t.Fatalf("missing mixed maintenance source ownership controls: %+v",r)}
	for i,d:=range r.Diagnostics{
		if len(d.PrimaryOwners)!=1||d.PrimaryOwners[0]!=wantOwners[i]{
			t.Fatalf("different exact physical maintenance diagnostic owner: %+v",d)
		}
	}

	// A missing or coherently changed outer marker cannot be accepted
	// as a map-only crate. Restore these test-owned files after checks.
	marker:=filepath.Join(candidateDir,typedIRProjectOwnershipPath)
	if err=os.Remove(marker);err!=nil{t.Fatal(err)}
	if _,_,err=typedIRReadRustSourceMap(candidateDir);err==nil{t.Fatal("accepted missing maintenance ledger")}
	if err=os.WriteFile(marker,candidate.files[typedIRProjectOwnershipPath],0600);err!=nil{t.Fatal(err)}
	outer,err:=typedIRProjectDecodeOwnership(candidate.files[typedIRProjectOwnershipPath]);if err!=nil{t.Fatal(err)}
	for i:=range outer.Files{if outer.Files[i].Path==typedIRRustSourceMapPath{
		outer.Files[i].SHA256=typedIRManualDigest([]byte("different source map"))
	}}
	stale,err:=typedIRProjectEncodeOwnership(outer);if err!=nil{t.Fatal(err)}
	if err=os.WriteFile(marker,stale,0600);err!=nil{t.Fatal(err)}
	if _,_,err=typedIRReadRustSourceMap(candidateDir);err==nil{t.Fatal("accepted wrong maintenance source-map ledger")}
	if err=os.WriteFile(marker,candidate.files[typedIRProjectOwnershipPath],0600);err!=nil{t.Fatal(err)}
	if _,_,err=typedIRReadRustSourceMap(candidateDir);err!=nil{t.Fatal(err)}
}
