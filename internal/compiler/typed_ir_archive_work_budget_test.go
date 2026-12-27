package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestTypedIRExpandedArchiveAdmissionAndWorkBudgets(t *testing.T) {
	profile:=typedIRGoEnvironment{GOVERSION:"go1.26.3",GOOS:"linux",GOARCH:"amd64",
		GOAMD64:"v1",CGO_ENABLED:"0",GOFIPS140:"off",GOPROXY:"off",GONOPROXY:"none",
		GOSUMDB:"off",GOVCS:"*:off",GOROOT:"test-nonempty",GOMODCACHE:"test-nonempty",GOCACHE:"test-nonempty"}
	if !typedIRDependencyCapsuleProfile(profile){t.Fatal("source-only valid predicate control")}
	if _,err:=typedIRArchiveModuleLimit(0).effective();err!=nil{t.Fatal(err)}
	for _,n:=range []typedIRArchiveModuleLimit{-1,1,8,23,25,31,33,512}{
		if _,err:=n.effective();err==nil{t.Fatalf("unexpected explicit archive profile %d",n)}
	}
	invalid:=profile
	invalid.GOPROXY="not-cache-only"
	if err:=typedIRArchivedSourceAdmissionLimits(invalid,432,24,24);err==nil||!strings.Contains(err.Error(),"profile accepted=false"){t.Fatal("unverified profile accepted")}
	if err:=typedIRArchivedSourceAdmissionLimits(profile,432,24,0);err==nil||err.Error()!="archived source checker requires the fixed ordinary cached Go profile"{t.Fatal("existing default cap changed")}
	if err:=typedIRArchivedSourceAdmissionLimits(profile,432,24,24);err!=nil{t.Fatal(err)}
	for _,limit:=range []typedIRArchiveModuleLimit{24,32}{
		if n,err:=limit.effective();err!=nil||n!=int(limit){t.Fatalf("exact profile %d: %d %v",limit,n,err)}
	}
	if b:=newTypedIRArchiveWorkBudget(0);b!=nil{t.Fatal("default profile gained new work accounting")}
	b:=newTypedIRArchiveWorkBudget(24)
	if b.compressed!=8*typedIRArchiveZipMax||b.compressedReads!=8*typedIRArchiveZipMax||b.uncompressed!=8*typedIRArchiveZipMax||
		b.members!=8*typedIRArchiveMemberMax||b.central!=8*typedIRArchiveDirectoryBytesMax||b.tail!=24*typedIRArchiveZIPTailMax||
		b.paths!=8*typedIRArchiveDirectoryNodesMax||b.retained!=typedIRArchiveSelectedBytesMax||
		b.extractedBytes!=8*typedIRArchiveZipMax||b.extractedPaths!=8*typedIRArchiveDirectoryNodesMax||
		b.sumBytes!=8*2*(1<<20)||b.manifestBytes!=8*typedIRArchiveGoModMax||b.parserOutput!=8*(256<<10)||b.parserRemaining!=80*time.Second{
		t.Fatal("expanded actual work quotas or explicit tail allowance differs")
	}
	for _,kind:=range []string{"compressed ZIP bytes","compressed ZIP read bytes","uncompressed ZIP bytes","ZIP members","ZIP central directory bytes","ZIP end record bytes","ZIP path work","selected retained Go bytes","extracted member bytes","extracted path work","pinned checksum input bytes","cached module manifest bytes","donor parser output bytes"}{
		if err:=b.spend(kind,1);err!=nil{t.Fatal(err)}
		if err:=b.spend(kind,-1);err==nil{t.Fatal("negative budget charge",kind)}
		if err:=b.spend(kind,1<<62);err==nil{t.Fatal("oversized budget charge",kind)}
	}
	if err:=b.spend("unknown",0);err==nil{t.Fatal("unknown budget category")}
	if other:=newTypedIRArchiveWorkBudget(32);other.tail!=32*typedIRArchiveZIPTailMax||
		other.compressedReads!=8*typedIRArchiveZipMax{t.Fatal("expanded32 tail bound or unchanged reader quota differs")}
	if b.parserTimeout()!=10*time.Second{t.Fatal("per-donor deadline changed")}
	b.parserSpend(79*time.Second)
	if b.parserTimeout()!=time.Second{t.Fatal("cumulative parser time not retained")}
	b.parserSpend(time.Second)
	if b.parserTimeout()!=0{t.Fatal("exhausted parser budget reset")}
	outputBudget:=newTypedIRArchiveWorkBudget(24)
	outputBudget.parserOutput=3
	output:=&typedIRArchiveParserOutput{work:outputBudget}
	if n,err:=output.Write([]byte("abc"));n!=3||err!=nil{t.Fatal("exact parser output budget",n,err)}
	if n,err:=output.Write([]byte("x"));n!=0||err==nil||output.body.String()!="abc"{t.Fatal("failed parser output changed retained bytes",n,err)}
	second:=&typedIRArchiveParserOutput{work:outputBudget}
	if n,err:=second.Write([]byte("y"));n!=0||err==nil||second.body.Len()!=0{t.Fatal("failed parser transaction refunded output",n,err)}
}

type expandedArchiveCountingReader struct{ *bytes.Reader; reads int; requested int64 }
func(r *expandedArchiveCountingReader) ReadAt(dst []byte,off int64)(int,error){
	r.reads++
	r.requested+=int64(len(dst))
	return r.Reader.ReadAt(dst,off)
}

func TestTypedIRExpandedArchiveStreamChargesBeforeWork(t *testing.T) {
	const prefix="example.test/expanded@v1.0.0/"
	const source="package expanded\nfunc Value() int { return 3 }\n"
	const manifest="module example.test/expanded\n"
	raw:=archiveStreamTestZIP(t,[]archiveStreamTestEntry{{prefix+"go.mod",manifest,0},{prefix+"value.go",source,0}})
	dirs:=map[string]bool{"":true}
	low:=newTypedIRArchiveWorkBudget(24)
	low.compressed=int64(len(raw))-1
	reader:=&expandedArchiveCountingReader{Reader:bytes.NewReader(raw)}
	if _,_,err:=typedIRArchiveStreamModuleWithBudget(reader,int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,low);err==nil||!strings.Contains(err.Error(),"compressed ZIP bytes")||reader.reads!=0{
		t.Fatalf("compressed budget did not refuse before first read: %v (%d reads)",err,reader.reads)
	}
	// A legitimate ZIP's preflight and archive reader make multiple
	// requests. Charge the cumulative requested bytes, not file extent.
	low=newTypedIRArchiveWorkBudget(24)
	low.compressedReads=int64(len(raw))
	reader=&expandedArchiveCountingReader{Reader:bytes.NewReader(raw)}
	if _,_,err:=typedIRArchiveStreamModuleWithBudget(reader,int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,low);err==nil||!strings.Contains(err.Error(),"compressed ZIP read bytes")||reader.requested!=int64(len(raw))||low.compressedReads!=0{
		t.Fatalf("actual cumulative ZIP reads escaped or refunded the budget: %v (%d requested)",err,reader.requested)
	}
	measured:=newTypedIRArchiveWorkBudget(24)
	reader=&expandedArchiveCountingReader{Reader:bytes.NewReader(raw)}
	if _,_,err:=typedIRArchiveStreamModuleWithBudget(reader,int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,measured);err!=nil||reader.requested<=int64(len(raw))||measured.compressedReads!=8*typedIRArchiveZipMax-reader.requested{
		t.Fatalf("valid ZIP cumulative meter disagrees with actual ReaderAt: %v (%d requested)",err,reader.requested)
	}
	low=newTypedIRArchiveWorkBudget(24)
	low.members=1
	if _,_,err:=typedIRArchiveStreamModuleWithBudget(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,low);err==nil||!strings.Contains(err.Error(),"ZIP members"){t.Fatalf("central member count escaped budget: %v",err)}
	if low.compressed!=8*typedIRArchiveZipMax-int64(len(raw)){t.Fatal("failed directory attempt refunded compressed work")}
	low=newTypedIRArchiveWorkBudget(24)
	low.retained=int64(len(manifest)+len(source))+1
	if _,_,err:=typedIRArchiveStreamModuleWithBudget(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,low);err==nil||!strings.Contains(err.Error(),"selected retained Go bytes"){t.Fatalf("retained source escaped budget: %v",err)}
	if low.retained!=int64(len(source)){t.Fatal("failed selected capture refunded previous allocation")}
	// Exact two selected members are still authenticated by unchanged H1
	// and source bytes; the shared transaction cannot reuse its spent budget.
	b:=newTypedIRArchiveWorkBudget(32)
	b.compressed=int64(len(raw));b.members=2;b.retained=int64(len(manifest)+len(source))+2
	snapshot,h1,err:=typedIRArchiveStreamModuleWithBudget(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,b)
	old,oldH1,oldErr:=typedIRArchiveStreamModule(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax)
	if err!=nil||oldErr!=nil||h1!=oldH1||snapshot==nil||old==nil||!bytes.Equal(snapshot.members["value.go"].source,old.members["value.go"].source)||b.compressed!=0||b.members!=0||b.retained!=0{t.Fatalf("exact bounded source changed: %v %v",err,oldErr)}
	if _,_,err=typedIRArchiveStreamModuleWithBudget(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax,b);err==nil||!strings.Contains(err.Error(),"compressed ZIP bytes"){t.Fatal("shared exhausted budget was reset")}
}

func TestTypedIRExpandedOrdinaryArchiveSelectedSource(t *testing.T) {
	if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){t.Skip("ordinary archive source uses pinned local Go1.26.3 Unix SDK")}
	archiveTestProfile(t)
	v:=archiveTestVariation{
		base:"package base\nfunc Value()int{return 3}\n",
		middle:"package middle\nimport \"example.test/base\"\nfunc Value()int{return base.Value()+1}\n",
	}
	var imports,values,requirements []string
	imports=append(imports,"\"example.test/middle\"")
	values=append(values,"middle.Value()")
	for i:=0;i<22;i++{
		name:=fmt.Sprintf("donor%02d",i)
		path:="example.test/"+name
		imports=append(imports,fmt.Sprintf("%s %q",name,path))
		values=append(values,name+".Value()")
		requirements=append(requirements,path+" v1.0.0")
		v.extraModules=append(v.extraModules,archiveTestModule{path:path,language:"1.26.3",members:[]archiveTestMember{{"value.go",fmt.Sprintf("package %s\nfunc Value()int{return %d}\n",name,i)}}})
	}
	v.main="package main\nimport (\n"+strings.Join(imports,"\n")+"\n)\nfunc main(){_="+strings.Join(values,"+")+"}\n"
	v.mainManifestExtra="\nrequire (\n"+strings.Join(requirements,"\n")+"\n)\n"
	app:=archiveTestMakeFixture(t,v)
	profile:=archiveTestDonorParserProfile(t,app)
	for _,tc:=range []struct{limit typedIRArchiveModuleLimit; rows,pins int; allowed bool}{
		{0,432,8,true},{0,432,24,false},{24,432,24,true},{24,432,25,false},{32,512,32,true},{32,513,32,false},{32,512,33,false},{24,0,1,false},{24,1,0,false},
	}{
		err:=typedIRArchivedSourceAdmissionLimits(profile,tc.rows,tc.pins,tc.limit)
		if (err==nil)!=tc.allowed{t.Fatalf("actual fixed profile count bounds %+v: %v",tc,err)}
	}
	// Same real selected source, no flag: retain the original default cap.
	if p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true);p!=nil||err==nil||err.Error()!="archived source checker requires the fixed ordinary cached Go profile"{t.Fatalf("default archive cap changed: %v",err)}
	dir:=t.TempDir()
	out,report:=filepath.Join(dir,"out"),filepath.Join(dir,"source.json")
	diagnostic,err:=prepareTypedIRDiagnostics(app,out,typedIRDiagnosticOptions{Path:report,Scope:"selected",ArchiveModuleLimit:24})
	if err!=nil{t.Fatal(err)}
	p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true,diagnostic)
	if err!=nil{t.Fatal(err)}
	if p.archiveSource==nil||p.archiveSource.moduleLimit!=24||p.archiveSource.graph.moduleLimit!=24||
		len(p.archiveSource.pin.Modules)!=24||len(p.archiveSource.graph.capturedModules)!=24||
		diagnostic.archiveAdmission==nil||diagnostic.archiveAdmission.ArchiveModuleLimit!=24||
		diagnostic.archiveAdmission.ExternalModulePins!=24||diagnostic.archiveAdmission.ExternalPackageRows!=24{
		t.Fatal("actual expanded selected source graph or receipt missing")
	}
	for _,module:=range p.archiveSource.pin.Modules{
		s:=p.archiveSource.graph.capturedModules[module.Path]
		if s==nil||s.archiveH1!=module.Sum||s.manifest==nil||s.manifest.Language!=module.Language||len(module.Packages)!=1{t.Fatalf("different exact pinned source owner %s",module.Path)}
	}
	if err=p.checkSourceSnapshot();err!=nil{t.Fatalf("fresh independent expanded recertification: %v",err)}
	receipt,err:=p.archiveSource.sourceReceipt(p)
	var row struct{ ArchiveSourceModuleLimit int; Modules []typedIRArchivedModulePin }
	if err!=nil||json.Unmarshal(receipt,&row)!=nil||row.ArchiveSourceModuleLimit!=24||len(row.Modules)!=24{t.Fatalf("expanded source receipt missing exact profile: %v",err)}
	// A changed private transaction policy cannot be accepted by final
	// custody. Restore it and verify the exact original graph remains valid.
	p.archiveSource.moduleLimit=32
	if err=p.checkSourceSnapshot();err==nil{t.Fatal("changed transaction profile accepted")}
	p.archiveSource.moduleLimit=24
	if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
	if len(p.Compiler.files)!=0{t.Fatal("source-only test wrote generated files")}
	for _,name:=range []string{out,report}{if _,err=os.Lstat(name);!os.IsNotExist(err){t.Fatalf("source-only test published %s",name)}}
	// Exercise a real downstream compiler refusal on a fresh authored
	// local body in the same exact 24-owner fixture. No Go/Rust application
	// is run; only the compiler and its ordinary selected diagnostic path.
	if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{return}
	freshMain:=strings.Replace(v.main,"func main(){_=","func main(){lateArchiveRefusal(7);_=",1)
	if freshMain==v.main{t.Fatal("missing distinct authored downstream source")}
	freshMain+="\nfunc lateArchiveRefusal(n int) int { go println(n); return n }\n"
	name:=filepath.Join(app,v.mainName())
	if err=os.WriteFile(name,[]byte(freshMain),0600);err!=nil{t.Fatal(err)}
	defer func(){if err:=os.WriteFile(name,[]byte(v.main),0600);err!=nil{t.Error(err)}}()
	lateOut,lateReport:=filepath.Join(dir,"late-out"),filepath.Join(dir,"late-report.json")
	oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
	os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none",
		"--diagnostics",lateReport,"--diagnostic-scope","selected","--archive-source-module-limit","24","--out",lateOut}
	if code:=Run();code!=2{t.Fatalf("different actual downstream expanded source refusal: %d",code)}
	raw,err:=os.ReadFile(lateReport);if err!=nil{t.Fatal(err)}
	var batch typedIRDiagnosticReport
	if err=json.Unmarshal(raw,&batch);err!=nil{t.Fatal(err)}
	if batch.Status!="failed"||batch.Scope!="selected"||batch.Stage!="lower"||batch.ArchiveAdmission!=nil||
		batch.ArchivedSourceInput==nil||len(batch.ArchivedSourceInput.Modules)!=24||batch.ArchiveSourceModuleLimit!=24||
		batch.GlobalFailure!=nil{t.Fatalf("different revalidated downstream archive profile receipt: %+v",batch)}
	found:=false
	for _,row:=range batch.Functions{
		if row.ID=="go.func/v1:example.test/command#lateArchiveRefusal"&&row.Status=="direct_failure"&&row.GoFile==v.mainName()&&
			row.Failure!=nil&&row.Failure.Path==v.mainName()&&row.Failure.Reject==batch.NormalFailure{found=true}
	}
	if !found{t.Fatal("missing actual located downstream source failure")}
	if _,err=os.Lstat(lateOut);!os.IsNotExist(err){t.Fatal("downstream source failure published a crate")}
	defaultReceipt,err:=json.Marshal(typedIRDiagnosticReport{ArchivedSourceInput:batch.ArchivedSourceInput})
	if err!=nil||bytes.Contains(defaultReceipt,[]byte("\"archive_source_module_limit\"")){t.Fatal("default diagnostic receipt gained explicit profile field")}
}

func TestTypedIRExpandedArchiveRejectsProfileBeforeGoList(t *testing.T) {
	if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){t.Skip("ordinary archive source uses pinned local Go1.26.3 Unix SDK")}
	archiveTestProfile(t)
	realGo,err:=exec.LookPath("go");if err!=nil{t.Fatal(err)}
	realGo,err=filepath.Abs(realGo);if err!=nil{t.Fatal(err)}
	dir,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
	app,shim:=filepath.Join(dir,"app"),filepath.Join(dir,"shim")
	for _,path:=range []string{app,shim}{if err=os.Mkdir(path,0700);err!=nil{t.Fatal(err)}}
	write:=func(path,body string,mode os.FileMode){t.Helper();if err=os.WriteFile(path,[]byte(body),mode);err!=nil{t.Fatal(err)}}
	write(filepath.Join(app,"go.mod"),"module example.test/early-refusal\n\ngo 1.26.3\n",0600)
	write(filepath.Join(app,"main.go"),"package main\nfunc main(){}\n",0600)
	config,trace:=filepath.Join(dir,"goenv"),filepath.Join(dir,"trace")
	write(config,"",0600)
	write(filepath.Join(shim,"go"),`#!/bin/sh
printf '%s\n' "$1" >> "$RG_ARCHIVE_TRACE"
case "$1" in
env) exec "$RG_ARCHIVE_REAL_GO" "$@" ;;
list) printf '%s\n' 'test launcher refuses package discovery' >&2; exit 87 ;;
*) exit 88 ;;
esac
`,0700)
	t.Setenv("GOENV",config)
	t.Setenv("RG_ARCHIVE_TRACE",trace)
	t.Setenv("RG_ARCHIVE_REAL_GO",realGo)
	t.Setenv("PATH",shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _,limit:=range []typedIRArchiveModuleLimit{24,32}{
		write(trace,"",0600)
		out,report:=filepath.Join(dir,fmt.Sprintf("out%d",limit)),filepath.Join(dir,fmt.Sprintf("report%d.json",limit))
		diagnostic,err:=prepareTypedIRDiagnostics(app,out,typedIRDiagnosticOptions{Path:report,Scope:"selected",ArchiveModuleLimit:limit})
		if err!=nil{t.Fatal(err)}
		p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true,diagnostic)
		if p!=nil||err==nil||err.Error()!="expanded archive source requires actual fixed GOENV=off cache-only selection"{t.Fatalf("different early explicit profile refusal %d: %v",limit,err)}
		raw,err:=os.ReadFile(trace)
		if err!=nil||string(raw)!="env\n"{t.Fatalf("expanded profile invoked something other than the actual Go env probe: %v %q",err,raw)}
		for _,path:=range []string{out,report}{if _,err=os.Lstat(path);!os.IsNotExist(err){t.Fatalf("early profile refusal published %s",path)}}
	}
	// The same ordinary default route is untouched. The fixture launcher
	// refuses its list invocation before performing any package discovery.
	write(trace,"",0600)
	p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
	if p!=nil||err==nil||!strings.Contains(err.Error(),"test launcher refuses package discovery"){t.Fatalf("default ordinary route changed: %v",err)}
	raw,err:=os.ReadFile(trace)
	if err!=nil||string(raw)!="env\nlist\n"{t.Fatalf("different default launcher trace: %v %q",err,raw)}
}

func TestTypedIRExpandedArchiveZIPTailQuota(t *testing.T) {
	// Use ordinary valid authored ZIPs with an inert stored sidecar large
	// enough to require the entire fixed EOCD search extent. No malformed
	// archive or application is executed. The same explicit transaction
	// charges one tail reservation for each successful archive preflight.
	work:=newTypedIRArchiveWorkBudget(24)
	var requested int64
	makeArchive:=func(i int)([]byte,string){
		owner:=fmt.Sprintf("example.test/tail%02d",i)
		prefix:=owner+"@v1.0.0/"
		raw:=archiveStreamTestZIP(t,[]archiveStreamTestEntry{
			{prefix+"go.mod","module "+owner+"\n",0},
			{prefix+"value.go","package tail\nfunc Value()int{return 1}\n",0},
			{prefix+"asset.txt",strings.Repeat("x",70<<10),0},
		})
		if int64(len(raw))<=typedIRArchiveZIPTailMax{t.Fatal("valid archive did not fill fixed EOCD search tail")}
		return raw,prefix
	}
	for i:=0;i<24;i++{
		raw,prefix:=makeArchive(i)
		reader:=&expandedArchiveCountingReader{Reader:bytes.NewReader(raw)}
		if _,_,err:=typedIRArchiveStreamModuleWithBudget(reader,int64(len(raw)),prefix,map[string]bool{"":true},typedIRArchiveSelectedBytesMax,work);err!=nil{
			t.Fatalf("explicit module tail %d unexpectedly refused: %v",i,err)
		}
		requested+=reader.requested
		if work.tail!=int64(23-i)*typedIRArchiveZIPTailMax{t.Fatal("different exact serial tail debit")}
	}
	if work.tail!=0||work.compressedReads!=8*typedIRArchiveZipMax-requested{t.Fatal("tail quota altered actual cumulative reader budget")}
	raw,prefix:=makeArchive(24)
	reader:=&expandedArchiveCountingReader{Reader:bytes.NewReader(raw)}
	physicalBefore,readBefore:=work.compressed,work.compressedReads
	if _,_,err:=typedIRArchiveStreamModuleWithBudget(reader,int64(len(raw)),prefix,map[string]bool{"":true},typedIRArchiveSelectedBytesMax,work);
		err==nil||!strings.Contains(err.Error(),"ZIP end record bytes budget exceeded (requested=65557; remaining=0)")||
		reader.reads!=0||work.tail!=0||work.compressed!=physicalBefore-int64(len(raw))||work.compressedReads!=readBefore{
		t.Fatalf("exhausted tail quota did not refuse before underlying read: %v",err)
	}
}

func TestTypedIRExpandedArchiveInventoryWorkPrecharge(t *testing.T){
	work:=newTypedIRArchiveWorkBudget(24)
	work.extractedPaths=2
	archive:=&typedIRArchivedModuleSnapshot{work:work,members:map[string]typedIRArchivedMember{
		"chosen.go":{captured:true,source:[]byte("package chosen\n")},
		"inert.txt":{},
	}}
	row:=typedIRSelectedListPackage{GoPackage:GoPackage{ImportPath:"example.test/chosen",GoFiles:[]string{"chosen.go"}},CompiledGoFiles:[]string{"/sealed/chosen.go"}}
	got,err:=typedIRArchiveSelectedGoInventory("/sealed",row,archive,"")
	if err!=nil||len(got)!=1||work.extractedPaths!=0{t.Fatalf("different actual inventory scan debit: %v",err)}
	// A second legitimate preflight in the same diagnostic transaction
	// must refuse before repeating the authenticated member-map traversal.
	got,err=typedIRArchiveSelectedGoInventory("/sealed",row,archive,"")
	if got!=nil||err==nil||!strings.Contains(err.Error(),"extracted path work budget exceeded (requested=2; remaining=0)")||work.extractedPaths!=0{
		t.Fatalf("exhausted inventory work was reused: %v",err)
	}
	defaultArchive:=&typedIRArchivedModuleSnapshot{members:archive.members}
	if got,err=typedIRArchiveSelectedGoInventory("/sealed",row,defaultArchive,"");err!=nil||len(got)!=1{t.Fatalf("default inventory changed: %v",err)}
}

func TestTypedIRExpandedArchiveConfinedAncestorWork(t *testing.T){
	if runtime.GOOS!="linux"&&runtime.GOOS!="darwin"{t.Skip("confined archive source uses Unix file handles")}
	if cost,err:=typedIRArchiveConfinedOpenCost("a/b/c");err!=nil||cost!=13{t.Fatalf("relative ancestor cost: %d %v",cost,err)}
	const module="example.test/deep@v1.0.0"
	const nested="a/b/c/d/e/f/g/h"
	sub:=module+"/"+nested
	cache,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
	directory:=filepath.Join(cache,filepath.FromSlash(sub))
	if err=os.MkdirAll(directory,0700);err!=nil{t.Fatal(err)}
	const source="package deep\nfunc Value()int{return 1}\n"
	if err=os.WriteFile(filepath.Join(directory,"value.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
	raw:=archiveStreamTestZIP(t,[]archiveStreamTestEntry{
		{module+"/go.mod","module example.test/deep\n",0},
		{module+"/"+nested+"/value.go",source,0},
	})
	fresh:=func()(*typedIRArchivedModuleSnapshot,*typedIRArchiveWorkBudget){
		t.Helper()
		work:=newTypedIRArchiveWorkBudget(24)
		snapshot,_,err:=typedIRArchiveStreamModuleWithBudget(bytes.NewReader(raw),int64(len(raw)),module+"/",map[string]bool{nested:true},typedIRArchiveSelectedBytesMax,work)
		if err!=nil{t.Fatal(err)}
		return snapshot,work
	}
	dirCost,err:=typedIRArchiveConfinedOpenCost(sub);if err!=nil{t.Fatal(err)}
	fileCost,err:=typedIRArchiveConfinedOpenCost(sub+"/value.go");if err!=nil{t.Fatal(err)}
	// The old linear tree inventory and two directory row reads total
	// eight units, insufficient for even the first actual confined open.
	snapshot,work:=fresh()
	work.extractedPaths=8
	want:=fmt.Sprintf("extracted path work budget exceeded (requested=%d; remaining=2)",dirCost)
	if err=snapshot.verifySubtree(cache,sub,nested+"/");err==nil||!strings.Contains(err.Error(),want)||
		work.extractedPaths!=2||len(snapshot.verifiedRoots)!=0{t.Fatalf("confined lookup was not refused before work: %v",err)}
	// A fresh independent valid transaction can verify the exact same
	// ordinary physical subtree when every ancestor traversal is charged.
	snapshot,work=fresh()
	work.extractedPaths=8+2*dirCost+fileCost
	if err=snapshot.verifySubtree(cache,sub,nested+"/");err!=nil||work.extractedPaths!=0||len(snapshot.verifiedRoots)!=1{
		t.Fatalf("different exact confined deep subtree work: %v (remaining %d)",err,work.extractedPaths)
	}
}
