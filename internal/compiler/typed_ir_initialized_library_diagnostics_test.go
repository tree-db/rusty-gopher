package compiler

import (
    "bytes"
    "encoding/json"
    "errors"
    "os"
    "os/exec"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

// Probe the real filesystem used by the ordinary report tests. An
// explicitly recognized unavailable facility exercises the original
// refusal/no-publication contract; unexpected errors are never skipped.
func typedIRInitializedLibraryDiagnosticTestCapability(t *testing.T,work string)bool{
    t.Helper()
    physical,err:=filepath.EvalSymlinks(work)
    if err!=nil||!filepath.IsAbs(physical){t.Fatal("could not establish physical private capability probe",err)}
    dir,err:=os.MkdirTemp(physical,"report-capability-")
    if err!=nil{t.Fatal(err)}
    const name="probe.json"
    const content="ordinary report capability\n"
    err=typedIRInitializedLibraryDiagnosticWriteReport(dir,name,[]byte(content))
    if errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){
        rows,e:=os.ReadDir(dir)
        if e!=nil||len(rows)!=0{t.Fatal("unavailable report publication created an entry",e)}
        return false
    }
    if err!=nil{t.Fatal("unexpected actual report publication failure",err)}
    raw,e:=os.ReadFile(filepath.Join(dir,name))
    rows,readErr:=os.ReadDir(dir)
    if e!=nil||readErr!=nil||string(raw)!=content||len(rows)!=1||rows[0].Name()!=name{
        t.Fatal("different actual report capability observation",e,readErr)
    }
    return true
}

func TestTypedIRInitializedLibraryBatchDiagnosticsCLIChild(t *testing.T){
    if os.Getenv("RG_INITIALIZED_LIBRARY_BATCH_DIAGNOSTIC_CHILD")!="1"{return}
    for j,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[j+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}

func TestTypedIRInitializedLibraryBatchDiagnosticsActualCLI(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library batch diagnostics require pinned source profile")
    }
    reportAvailable:=typedIRInitializedLibraryDiagnosticTestCapability(t,root)
    source:=filepath.Join(root,"source")
    if e=os.Mkdir(source,0700);e!=nil{t.Fatal(e)}
    const mod="module example.test/librarybatchdiagnostic\n\ngo 1.23\n"
    const body=`package lib

var epoch=7
func init(){epoch+=2}

func Scale(value int)int{return epoch+value}
func Double(value int)int{return value*2}
func BadSignature(value float64)int{return int(value)}
func cleanup(){}
func Deferred(value int)int{defer cleanup();return value+1}
func Via(value int)int{return Deferred(value)+2}
`
    if e=os.WriteFile(filepath.Join(source,"go.mod"),[]byte(mod),0600);e!=nil{t.Fatal(e)}
    if e=os.WriteFile(filepath.Join(source,"lib.go"),[]byte(body),0600);e!=nil{t.Fatal(e)}
    binary,e:=os.Executable();if e!=nil{t.Fatal(e)}
    call:=func(src,out string,names []string,extra ...string)(int,[]byte,[]byte){
        args:=[]string{"-test.run=^TestTypedIRInitializedLibraryBatchDiagnosticsCLIChild$","--","translate",
            "--source",src,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out}
        for _,name:=range names{args=append(args,"--initialized-library-export",name)}
        args=append(args,extra...)
        cmd:=exec.Command(binary,args...)
        cmd.Env=append(os.Environ(),"RG_INITIALIZED_LIBRARY_BATCH_DIAGNOSTIC_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err:=cmd.Run();code:=0
        if err!=nil{
            status,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)}
            code=status.ExitCode()
        }
        return code,stdout.Bytes(),stderr.Bytes()
    }
    missing:=func(path string){if _,err:=os.Lstat(path);!os.IsNotExist(err){t.Fatal("unexpected output",path,err)}}
    readReport:=func(path string)typedIRInitializedLibraryFailureReport{
        raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
        var r typedIRInitializedLibraryFailureReport
        if err=json.Unmarshal(raw,&r);err!=nil||r.Schema!="go2rust-initialized-library-diagnostics/v1"||
            r.Scope!="selected_receiverless_scalar_exports"||r.OutputPublished||r.RuntimeExecuted||r.ManualOverrideAuthority{
            t.Fatal("different actual selected library failure report",err,string(raw))
        }
        return r
    }
    names:=[]string{"Scale","BadSignature","Deferred","Via","Absent","Double"}
    normal:=filepath.Join(root,"normal-refused")
    code,stdout,stderr:=call(source,normal,names)
    if code!=2||len(stdout)!=0{t.Fatalf("actual original combined scope refusal: %d %s %s",code,stdout,stderr)}
    missing(normal)
    var original Reject
    if e=json.Unmarshal(stderr,&original);e!=nil||original.Code!="typed-ir-unsupported"||
        !strings.Contains(original.Detail,"unsupported public non-scalar parameter BadSignature"){
        t.Fatal("actual combined source refusal",e,string(stderr))
    }
    out,report:=filepath.Join(root,"batch-refused"),filepath.Join(root,"batch.json")
    code,stdout,diagnosticErr:=call(source,out,names,"--diagnostics",report,"--diagnostic-scope","selected")
    if code!=2||!bytes.Equal(diagnosticErr,stderr){
        t.Fatalf("diagnostics changed actual original refusal: %d %s %s",code,stdout,diagnosticErr)
    }
    missing(out)
    if reportAvailable{
        if !strings.Contains(string(stdout),"6 requested exports; original combined prepare refusal"){t.Fatal("missing actual report publication marker")}
        r:=readReport(report)
    if r.Package!="example.test/librarybatchdiagnostic"||!typedIRManualCanonicalDigest(r.SourceSHA256)||
        !typedIRManualCanonicalDigest(r.EffectiveGoProfileSHA256)||!typedIRManualCanonicalDigest(r.GoExecutableSHA256)||!typedIRManualCanonicalDigest(r.GoSelectionSHA256)||
        r.CombinedStage!="prepare"||r.OriginalFailure!=original||!slices.Equal(r.RequestedExports,names)||len(r.Exports)!=len(names){
        t.Fatal("different actual independent and combined report",r)
    }
    want:=[]string{"selected_emission_checked","selection_refused","selected_graph_refused","selected_graph_refused","selection_refused","selected_emission_checked"}
    for j,row:=range r.Exports{
        if row.Name!=names[j]||row.Status!=want[j]{t.Fatalf("different exact root %s: %+v",names[j],row)}
        if row.Name=="Absent"{
            if row.Source!=nil||row.Failure==nil{t.Fatal("invented missing source identity",row)}
            continue
        }
        if row.Source==nil||row.Source.ID!="go.func/v1:example.test/librarybatchdiagnostic#"+row.Name||
            row.Source.GoFile!="lib.go"||row.Source.GoSHA256!=typedIRManualDigest([]byte(body))||
            !typedIRManualCanonicalDigest(row.Source.DeclarationSHA256)||!typedIRManualCanonicalDigest(row.Source.BodySHA256)||
            row.Source.GoSignature==""||row.Source.Line<=0||row.Source.Column<=0||row.Source.SourceEnd<=row.Source.SourceStart{
            t.Fatal("different actual checked selected source identity",row)
        }
        if (row.Status=="selected_emission_checked")!=(row.Failure==nil){t.Fatal("different actual independent root refusal",row)}
        if row.Name=="Via"&&!slices.Equal(row.DirectSourceCalls,[]string{"go.func/v1:example.test/librarybatchdiagnostic#Deferred"}){
            t.Fatal("missing exact checked direct source relation",row)
        }
    }
    raw,e=os.ReadFile(report);if e!=nil||strings.Contains(string(raw),"manual_contract")||strings.Contains(string(raw),"override_candidates"){
        t.Fatal("diagnostic source identity must not grant a manual override",e)
    }
    }else{
        missing(report)
        if !strings.Contains(string(stdout),errTypedIRInitializedLibraryDiagnosticReportCapability.Error()){
            t.Fatal("unavailable report did not preserve explicit diagnostic refusal",string(stdout))
        }
    }
    // Independently approved roots can still form a refused actual
    // combined selection; do not claim their independent checks combine.
    out,report=filepath.Join(root,"duplicate-refused"),filepath.Join(root,"duplicate.json")
    code,_,diagnosticErr=call(source,out,[]string{"Scale","Scale"},"--diagnostics",report)
    if code!=2||!strings.Contains(string(diagnosticErr),"distinct exact export names"){t.Fatal("missing real combined duplicate refusal",code,string(diagnosticErr))}
    missing(out)
    if reportAvailable{
        duplicate:=readReport(report)
        if len(duplicate.Exports)!=2||duplicate.Exports[0].Status!="selected_emission_checked"||
            duplicate.Exports[1].Status!="selected_emission_checked"||duplicate.CombinedStage!="prepare"{
            t.Fatal("independent selected roots do not establish combined support",duplicate)
        }
    }else{missing(report)}
    // A successful ordinary combined translation must publish the full
    // fresh library and must not leave a failure report.
    out,report=filepath.Join(root,"regenerated"),filepath.Join(root,"not-created.json")
    code,stdout,stderr=call(source,out,[]string{"Scale","Double"},"--diagnostics",report)
    if code!=0||len(stderr)!=0{t.Fatalf("actual fresh combined initialized library generation: %d %s %s",code,stdout,stderr)}
    missing(report)
    proof,e:=os.ReadFile(filepath.Join(out,"go2rust-initialized-library.json"))
    var receipt struct{Exports []struct{Name string}}
    if e!=nil||json.Unmarshal(proof,&receipt)!=nil||len(receipt.Exports)!=2||
        receipt.Exports[0].Name!="Scale"||receipt.Exports[1].Name!="Double"{t.Fatal("missing actual successful combined receipt",e)}
    rust,e:=os.ReadFile(filepath.Join(out,"src/lib.rs"))
    if e!=nil||!bytes.Contains(rust,[]byte("pub fn call_Scale("))||!bytes.Contains(rust,[]byte("pub fn call_Double(")){
        t.Fatal("missing actual regenerated public Rust functions",e)
    }
    // Library diagnostics do not open a manual maintenance route.
    out,report=filepath.Join(root,"incompatible"),filepath.Join(root,"incompatible.json")
    code,_,stderr=call(source,out,[]string{"Scale"},"--diagnostics",report,"--manual-maintain")
    if code!=2||!strings.Contains(string(stderr),"incompatible explicit option --manual-maintain"){t.Fatal("unexpected manual authority",code,string(stderr))}
    missing(out);missing(report)
    // Non-scalar modes and ordinary reachable-diagnostics spelling do
    // not silently opt in to this selected scalar report.
    for j,flags:=range [][]string{{"--initialized-library-byte-snapshot-export","Double"},{"--diagnostic-scope","reachable"}}{
        tag:=[]string{"byte-mode","reachable-scope"}[j]
        out,report=filepath.Join(root,tag+"-refused"),filepath.Join(root,tag+".json")
        code,_,stderr=call(source,out,[]string{"Scale"},append([]string{"--diagnostics",report},flags...)...)
        if code!=2||!strings.Contains(string(stderr),"diagnostics require explicit receiverless scalar initialized-library exports"){
            t.Fatal("unexpected diagnostic option scope",tag,code,string(stderr))
        }
        missing(out);missing(report)
    }
    // Failure reports cannot overwrite an existing file.
    out,report=filepath.Join(root,"existing-refused"),filepath.Join(root,"existing.json")
    if e=os.WriteFile(report,[]byte("sentinel"),0600);e!=nil{t.Fatal(e)}
    code,_,stderr=call(source,out,[]string{"Scale"},"--diagnostics",report)
    if code!=2||!strings.Contains(string(stderr),"diagnostic report must be a fresh file"){t.Fatal("unexpected existing report handling",code,string(stderr))}
    missing(out)
    if raw,e=os.ReadFile(report);e!=nil||string(raw)!="sentinel"{t.Fatal("existing report changed",e)}
    // A source/type-check failure must not invent checked declarations.
    bad:=filepath.Join(root,"bad-source");if e=os.Mkdir(bad,0700);e!=nil{t.Fatal(e)}
    if e=os.WriteFile(filepath.Join(bad,"go.mod"),[]byte(mod),0600);e!=nil{t.Fatal(e)}
    if e=os.WriteFile(filepath.Join(bad,"lib.go"),[]byte("package lib\nfunc Broken( {\n"),0600);e!=nil{t.Fatal(e)}
    out,report=filepath.Join(root,"bad-output"),filepath.Join(root,"bad.json")
    code,_,stderr=call(bad,out,[]string{"Broken"},"--diagnostics",report)
    if code!=2{t.Fatal("actual invalid source was not refused",code,string(stderr))}
    missing(out)
    if reportAvailable{
        global:=readReport(report)
        if global.CombinedStage!="source"||len(global.Exports)!=0||global.SourceSHA256!=""||
            !slices.Equal(global.RequestedExports,[]string{"Broken"}){
            t.Fatal("invented checked declarations after actual source failure",global)
        }
    }else{missing(report)}
    if raw,e=os.ReadFile(filepath.Join(source,"lib.go"));e!=nil||string(raw)!=body{t.Fatal("source changed by batch diagnostics",e)}
}

func TestTypedIRInitializedLibraryDiagnosticPreservesOriginalPanic(t *testing.T){
    original:=Reject{Code:"typed-ir-unsupported",Path:"local.go",Line:7,Column:8,Detail:"original refusal"}
    var recovered any
    invoked:=false
    func(){
        defer func(){recovered=recover()}()
        typedIRInitializedLibraryDiagnosticRepanic(original,func(got Reject)error{
            invoked=true
            if got!=original{t.Fatal("different original diagnostic input")}
            panic(Reject{Code:"different-probe-refusal",Detail:"unexpected secondary panic"})
        })
    }()
    if !invoked||recovered!=original{t.Fatalf("independent probe panic changed original refusal: %#v",recovered)}
    notice:=typedIRInitializedLibraryDiagnosticFailureNotice(errTypedIRInitializedLibraryDiagnosticReportCommittedUnverified)
    if !strings.Contains(notice,"report link succeeded; requested pathname could not be verified")||strings.Contains(notice,"diagnostics unavailable"){
        t.Fatal("committed unverified report was mislabeled prepublication unavailable")
    }
    recovered=nil
    func(){
        defer func(){recovered=recover()}()
        typedIRInitializedLibraryDiagnosticRepanic(original,func(Reject)error{return errTypedIRInitializedLibraryDiagnosticReportCommittedUnverified})
    }()
    if recovered!=original{t.Fatal("committed-but-unverified status changed original refusal")}
    invoked=false
    recovered=nil
    func(){
        defer func(){recovered=recover()}()
        typedIRInitializedLibraryDiagnosticRepanic("unexpected-normal-panic",func(Reject)error{
            invoked=true
            return nil
        })
    }()
    if invoked||recovered!="unexpected-normal-panic"{t.Fatalf("diagnostics hid a non-Reject panic: %#v",recovered)}
}

func TestTypedIRInitializedLibraryDiagnosticEffectiveProfileAndExplicitGenericCalls(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("could not establish canonical private source test root",err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"{
        t.Skip("ordinary initialized-library diagnostic profile requires pinned Go source target")
    }
    source:=filepath.Join(root,"source")
    if err=os.MkdirAll(filepath.Join(source,"dep"),0700);err!=nil{t.Fatal(err)}
    write:=func(path,content string){
        if err:=os.WriteFile(path,[]byte(content),0600);err!=nil{t.Fatal(err)}
    }
    const pkg="example.test/libraryprofile"
    write(filepath.Join(source,"go.mod"),"module "+pkg+"\n\ngo 1.23\n")
    write(filepath.Join(source,"dep","dep.go"),`package dep
func Helper[T ~int,U ~string](value T, tag U) T { return value }
`)
    write(filepath.Join(source,"lib.go"),`package lib
import "example.test/libraryprofile/dep"
func helper[T ~int](value T) T { return value }
func Direct(value int) int { return helper[int](value)+dep.Helper[int,string](value,"tag") }
func Indexed(callers []func(int)int,value int)int {return callers[0](value)}
type marker struct{}
func(marker) Helper(value int)int{return value}
func Method(value int)int{return (marker{}).Helper(value)}
func Scale(value int)int{return value+1}
func Bad(value float64)int{return int(value)}
`)
    // A real persisted configuration is not an artificial explicit fixed
    // provider profile. The ordinary diagnostic launcher must freeze it
    // exactly, including empty process values that fall back to GOENV.
    configuration:=filepath.Join(root,"goenv")
    write(configuration,"GOAMD64=v1\n")
    t.Setenv("GOENV",configuration)
    t.Setenv("GOAMD64","")
    t.Setenv("GOFLAGS","")
    t.Setenv("GOEXPERIMENT","")
    // Actual independent full go env commands prove the measured
    // derived flags difference is only the known generated suffix.
    launcher:=typedIRGoCommand(source,"env","-json")
    one,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(launcher,launcher.Env,"env","-json"))
    if e!=nil{t.Fatal("could not measure first actual effective Go environment")}
    two,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(launcher,launcher.Env,"env","-json"))
    if e!=nil{t.Fatal("could not measure second actual effective Go environment")}
    if len(one)!=len(two){t.Fatal("different actual complete effective environment key census")}
    for key,value:=range one{
        other,ok:=two[key]
        if !ok||key!="GOGCCFLAGS"&&other!=value{t.Fatal("actual full environment differs outside generated Go flags")}
    }
    // Some pure-Go environments have no C prefix-map support. Equal raw
    // flags need no normalization; distinct flags must prove the exact
    // generated suffix. The deterministic normalizer controls cover both.
    if one["GOGCCFLAGS"]!=two["GOGCCFLAGS"]{
        firstFlags,firstOK:=typedIRInitializedLibraryDiagnosticGo1263Workdir(one["GOGCCFLAGS"])
        secondFlags,secondOK:=typedIRInitializedLibraryDiagnosticGo1263Workdir(two["GOGCCFLAGS"])
        if !firstOK||!secondOK||firstFlags!=secondFlags{
            t.Fatal("actual generated Go flags differ outside the authenticated decimal suffix")
        }
    }
    firstCanonical,e:=typedIRInitializedLibraryDiagnosticCanonicalEnvironment(one)
    if e!=nil{t.Fatal("could not compare first actual effective profile")}
    secondCanonical,e:=typedIRInitializedLibraryDiagnosticCanonicalEnvironment(two)
    if e!=nil||!bytes.Equal(firstCanonical,secondCanonical){
        t.Fatal("actual same independently generated effective profile differs")
    }
    var first typedIRInitializedLibraryDiagnosticProfile
    p,err:=loadTypedIRForLibraryDiagnostic(source,".",&first)
    if err!=nil||p==nil||!first.valid(){t.Fatal("actual persisted ordinary selected source profile",err,first)}
    if p.StockProfile==nil||p.StockProfile.GoAMD64!="v1"{t.Fatal("actual first persisted effective target")}
    declarations,err:=typedIRDiagnosticDeclarations(p);if err!=nil{t.Fatal(err)}
    owner:=typedIRInitializedLibraryDiagnosticSelectedOwner(p);if owner==nil{t.Fatal("missing actual selected source owner")}
    got:=map[string][]string{}
    for _,row:=range declarations{
        if row.Package==pkg&&row.ReceiverType==""{
            got[row.Function]=typedIRInitializedLibraryDiagnosticCalls(owner,&row,declarations)
        }
    }
    if !slices.Equal(got["Direct"],[]string{"go.func/v1:"+pkg+"#helper","go.func/v1:"+pkg+"/dep#Helper"})||
        len(got["Indexed"])!=0||len(got["Method"])!=0{
        t.Fatal("different checked explicit generic source relation or invented indexed/method relation",got)
    }
    out,report:=filepath.Join(root,"nonpublished"),filepath.Join(root,"failure.json")
    paths,err:=prepareTypedIRDiagnostics(source,out,typedIRDiagnosticOptions{Path:report,Scope:"selected"})
    if err!=nil{t.Fatal(err)}
    tx:=&typedIRInitializedLibraryDiagnosticTxn{paths:paths,src:source,selector:".",profile:first,program:p}
    digest,err:=tx.sourceDigest(p);if err!=nil{t.Fatal(err)}
    row,err:=tx.probe("Scale",digest,pkg)
    if err!=nil||row.Status!="selected_emission_checked"{t.Fatal("same persisted profile actual independent source check",err,row)}
    // Source bytes remain unchanged, but the real effective persisted CPU
    // profile changes. The old source digest alone cannot authorize a row.
    write(configuration,"GOAMD64=v2\n")
    var second typedIRInitializedLibraryDiagnosticProfile
    q,err:=loadTypedIRForLibraryDiagnostic(source,".",&second)
    if err!=nil||q==nil||!second.valid()||q.StockProfile==nil||q.StockProfile.GoAMD64!="v2"||second==first{
        t.Fatal("actual distinct persisted source profile",err,second)
    }
    now,err:=tx.sourceDigest(q)
    if err!=nil||now!=digest{t.Fatal("profile-only change unexpectedly changed ordinary source digest",err)}
    if _,err=tx.probe("Scale",digest,pkg);err==nil||!strings.Contains(err.Error(),"changed independent selected library effective Go profile or source selection"){
        t.Fatal("independent probe accepted different effective persisted profile",err)
    }
    // Ordinary diagnostics can now prove a final symlink to the actual
    // regular persisted file. External/manual strict policy is separate.
    alias:=filepath.Join(root,"goenv-link")
    if err=os.Symlink(configuration,alias);err!=nil{t.Fatal(err)}
    t.Setenv("GOENV",alias)
    // The shared strict external/manual path still refuses a symlink.
    probe:=typedIRGoCommand(source,"env","-json")
    config:=typedIRGoEnvironment{GOENV:alias}
    if _,release,e:=typedIRFreezeGoEnvironmentFile(probe,config);e==nil{
        _=release()
        t.Fatal("ordinary diagnostic support relaxed the strict external/manual freezer")
    }
    // An actual replacement link, even to the same regular target,
    // must invalidate the private ordinary diagnostic snapshot.
    private,release,e:=typedIRInitializedLibraryDiagnosticFreezeGOENV(probe,config)
    if e!=nil||private==""||private=="off"||release==nil{t.Fatal("missing actual diagnostic symlink snapshot")}
    retired:=filepath.Join(root,"retired-goenv-link")
    if e=os.Rename(alias,retired);e!=nil{_ = release();t.Fatal(e)}
    if e=os.Symlink(configuration,alias);e!=nil{_ = release();t.Fatal(e)}
    if e=release();e==nil{t.Fatal("diagnostic snapshot accepted replaced GOENV symlink identity")}
    if e=os.Remove(alias);e!=nil{t.Fatal(e)}
    if e=os.Rename(retired,alias);e!=nil{t.Fatal(e)}
    var linked typedIRInitializedLibraryDiagnosticProfile
    q,err=loadTypedIRForLibraryDiagnostic(source,".",&linked)
    if err!=nil||q==nil||!linked.valid()||q.StockProfile==nil||q.StockProfile.GoAMD64!="v2"||linked==second{
        t.Fatal("actual persisted symlinked profile not independently certified",err)
    }
    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    call:=func(output string,extra ...string)(int,[]byte,[]byte){
        args:=[]string{"-test.run=^TestTypedIRInitializedLibraryBatchDiagnosticsCLIChild$","--","translate","--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",output,"--initialized-library-export","Bad"}
        args=append(args,extra...)
        cmd:=exec.Command(binary,args...);cmd.Env=append(os.Environ(),"RG_INITIALIZED_LIBRARY_BATCH_DIAGNOSTIC_CHILD=1")
        var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err:=cmd.Run();code:=0
        if err!=nil{status,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)};code=status.ExitCode()}
        return code,stdout.Bytes(),stderr.Bytes()
    }
    normalAlias:=filepath.Join(root,"normal-alias-refused")
    linkedOut,linkedReport:=filepath.Join(root,"alias-refused"),filepath.Join(root,"alias-report.json")
    code,_,aliasOriginal:=call(normalAlias)
    if code!=2||!strings.Contains(string(aliasOriginal),"unsupported public non-scalar parameter Bad"){t.Fatal("actual ordinary symlink profile refusal",code,string(aliasOriginal))}
    reportAvailable:=typedIRInitializedLibraryDiagnosticTestCapability(t,root)
    code,stdout,aliasDiagnostic:=call(linkedOut,"--diagnostics",linkedReport)
    if code!=2||!bytes.Equal(aliasOriginal,aliasDiagnostic){
        t.Fatal("actual symlink profile failed to preserve normal refusal",code,string(stdout),string(aliasDiagnostic))
    }
    if reportAvailable{
        if !strings.Contains(string(stdout),"1 requested exports; original combined prepare refusal"){t.Fatal("missing actual symlink report publication marker")}
        raw,err=os.ReadFile(linkedReport);if err!=nil{t.Fatal("missing actual symlink profile report",err)}
    var aliasReport typedIRInitializedLibraryFailureReport
    var aliasFailure Reject
    if err=json.Unmarshal(aliasOriginal,&aliasFailure);err!=nil{t.Fatal("different actual symlink original structured refusal")}
    if err=json.Unmarshal(raw,&aliasReport);err!=nil||aliasReport.OriginalFailure!=aliasFailure||aliasReport.Package!=pkg||len(aliasReport.Exports)!=1||
        aliasReport.Exports[0].Name!="Bad"||aliasReport.Exports[0].Status!="selection_refused"||
        !typedIRManualCanonicalDigest(aliasReport.EffectiveGoProfileSHA256)||!typedIRManualCanonicalDigest(aliasReport.GoExecutableSHA256)||
        !typedIRManualCanonicalDigest(aliasReport.GoSelectionSHA256){
        t.Fatal("different actual symlink profile diagnostic evidence",err)
    }
    }else{
        if _,err=os.Lstat(linkedReport);!os.IsNotExist(err){t.Fatal("unavailable report unexpectedly published",err)}
        if !strings.Contains(string(stdout),errTypedIRInitializedLibraryDiagnosticReportCapability.Error()){
            t.Fatal("unavailable symlink report did not retain explicit capability refusal")
        }
    }
    // A dangling final symlink has no regular source target to freeze.
    // Go's ordinary loader may still use defaults; the optional report
    // must fail closed without changing the original refusal.
    dangling:=filepath.Join(root,"dangling-goenv")
    if err=os.Symlink(filepath.Join(root,"absent-goenv"),dangling);err!=nil{t.Fatal(err)}
    t.Setenv("GOENV",dangling)
    var unproved typedIRInitializedLibraryDiagnosticProfile
    q,err=loadTypedIRForLibraryDiagnostic(source,".",&unproved)
    if err!=nil||q==nil||unproved.valid(){t.Fatal("uncertified configuration changed normal loading or invented a receipt",err)}
    normal:=filepath.Join(root,"normal-profile-refused")
    code,_,original:=call(normal)
    if code!=2||!strings.Contains(string(original),"unsupported public non-scalar parameter Bad"){t.Fatal("actual ordinary refusal",code,string(original))}
    code,stdout,diagnostic:=call(out,"--diagnostics",report)
    if code!=2||!bytes.Equal(original,diagnostic)||!strings.Contains(string(stdout),"could not certify original selected library effective Go profile"){
        t.Fatal("uncertified profile replaced actual original refusal",code,string(stdout),string(diagnostic))
    }
    for _,path:=range []string{normalAlias,linkedOut,normal,out,report}{
        if _,err:=os.Lstat(path);!os.IsNotExist(err){t.Fatal("unexpected diagnostic crate/report",path,err)}
    }
}

func TestTypedIRInitializedLibraryDiagnosticExecutableIdentity(t *testing.T){
    // Independent receipt control: same pathname and equal size are
    // not sufficient across captures if the actual opened bytes differ.
    path:=filepath.Join(t.TempDir(),"ordinary-go-command-identity")
    if err:=os.WriteFile(path,[]byte("first"),0700);err!=nil{t.Fatal(err)}
    info,err:=os.Stat(path);if err!=nil{t.Fatal(err)}
    first,err:=typedIRInitializedLibraryDiagnosticExecutableSHA(path,info)
    if err!=nil||!typedIRManualCanonicalDigest(first){t.Fatal(err,first)}
    if err=os.WriteFile(path,[]byte("other"),0700);err!=nil{t.Fatal(err)}
    info,err=os.Stat(path);if err!=nil{t.Fatal(err)}
    second,err:=typedIRInitializedLibraryDiagnosticExecutableSHA(path,info)
    if err!=nil||!typedIRManualCanonicalDigest(second)||second==first{t.Fatal("same path/size admitted different opened bytes",err,first,second)}
    a:=typedIRInitializedLibraryDiagnosticProfile{goExecutable:path,executableSHA256:first,environmentSHA256:first,selectionSHA256:first}
    b:=typedIRInitializedLibraryDiagnosticProfile{goExecutable:path,executableSHA256:second,environmentSHA256:first,selectionSHA256:first}
    if !a.valid()||!b.valid()||a==b{t.Fatal("executable identity absent from the cross-probe receipt")}
}

func TestTypedIRInitializedLibraryDiagnosticGeneratedWorkdirSuffix(t *testing.T){
    const first="-fPIC -ffile-prefix-map=/tmp/a/go-build123=/tmp/go-build -g"
    const second="-fPIC -ffile-prefix-map=/tmp/a/go-build4294967295=/tmp/go-build -g"
    const expected="-fPIC -ffile-prefix-map=/tmp/a/go-build<generated-decimal-workdir>=/tmp/go-build -g"
    for _,raw:=range []string{first,second}{
        if got,ok:=typedIRInitializedLibraryDiagnosticGo1263Workdir(raw);!ok||got!=expected{
            t.Fatal("generated decimal suffix was not uniquely normalized")
        }
    }
    quoted:="'-fdebug-prefix-map=/tmp/with space/go-build1=/tmp/go-build'  -O2"
    quotedExpected:="'-fdebug-prefix-map=/tmp/with space/go-build<generated-decimal-workdir>=/tmp/go-build'  -O2"
    if got,ok:=typedIRInitializedLibraryDiagnosticGo1263Workdir(quoted);!ok||got!=quotedExpected{
        t.Fatal("Go quoted word/spacing or flag family changed")
    }
    for _,raw:=range []string{
        "-ffile-prefix-map=/tmp/a/go-buildabc=/tmp/go-build",
        "-ffile-prefix-map=/tmp/a/go-build012=/tmp/go-build",
        "-ffile-prefix-map=/tmp/a/go-build4294967296=/tmp/go-build",
        "-ffile-prefix-map=tmp/a/go-build1=/tmp/go-build",
        "-ffile-prefix-map=/tmp/a/../go-build1=/tmp/go-build",
        "-ffile-prefix-map=/tmp/a/go-build1=/tmp/something-else",
        "-ffile-prefix-map=/tmp/a/go-build1=/tmp/go-build -fdebug-prefix-map=/tmp/a/go-build2=/tmp/go-build",
        "'-ffile-prefix-map=/tmp/a/go-build1=/tmp/go-build",
        "'-ffile-prefix-map=/tmp/a/go-build1=/tmp/go-build'-g",
    }{
        if got,ok:=typedIRInitializedLibraryDiagnosticGo1263Workdir(raw);ok||got!=raw{
            t.Fatal("unproved generated mapping shape normalized")
        }
    }
    left:=map[string]string{"GOVERSION":"go1.26.3","GOENV":"off-original","GOAMD64":"v1","GOGCCFLAGS":first}
    right:=map[string]string{"GOVERSION":"go1.26.3","GOENV":"","GOAMD64":"v1","GOGCCFLAGS":second}
    if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(left,right,"off");difference!=""{
        t.Fatal("same pinned generated decimal suffix profile differs",difference)
    }
    // Preserve every other token, configured setting, family and parent.
    for _,flags:=range []string{
        strings.Replace(second,"/tmp/a/","/tmp/b/",1),
        strings.Replace(second,"-ffile-prefix-map=","-fdebug-prefix-map=",1),
        second+" -O3",
        strings.Replace(second," -g","  -g",1),
        strings.Replace(second,"4294967295","notdecimal",1),
    }{
        right["GOGCCFLAGS"]=flags
        if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(left,right,"off");difference!="different_only_GOGCCFLAGS"{
            t.Fatal("different actual generated/configurable flag accepted",difference)
        }
    }
    right["GOGCCFLAGS"]=second
    right["GOAMD64"]="v2"
    if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(left,right,"off");difference!="different_effective_value"{
        t.Fatal("different configurable effective target accepted",difference)
    }
    right["GOAMD64"]="v1"
    left["GOVERSION"]="go1.26.4";right["GOVERSION"]="go1.26.4"
    if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(left,right,"off");difference!="different_only_GOGCCFLAGS"{
        t.Fatal("unproved Go version generated suffix normalized",difference)
    }
    // Canonical receipt must not mutate or drop any raw effective key.
    left["GOVERSION"]="go1.26.3";right["GOVERSION"]="go1.26.3";right["GOENV"]=left["GOENV"]
    a,err:=typedIRInitializedLibraryDiagnosticCanonicalEnvironment(left)
    if err!=nil{t.Fatal(err)}
    b,err:=typedIRInitializedLibraryDiagnosticCanonicalEnvironment(right)
    if err!=nil||!bytes.Equal(a,b)||left["GOGCCFLAGS"]!=first||right["GOGCCFLAGS"]!=second{
        t.Fatal("canonical generated suffix receipt changed actual raw effective values")
    }
    right["GOAMD64"]="v2"
    b,err=typedIRInitializedLibraryDiagnosticCanonicalEnvironment(right)
    if err!=nil||bytes.Equal(a,b){t.Fatal("canonical receipt omitted changed configurable target")}
}
