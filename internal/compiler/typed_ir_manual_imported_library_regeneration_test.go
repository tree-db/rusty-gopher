package compiler

import (
    "bytes"
    "encoding/json"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

func TestTypedIRManualImportedLibraryRegenerationCLIChild(t *testing.T){
    if os.Getenv("RG_MANUAL_IMPORTED_LIBRARY_REGEN_CHILD")!="1"{return}
    for j,arg:=range os.Args{if arg=="--"{
        os.Args=append([]string{"go2rust"},os.Args[j+1:]...)
        if status:=Run();status!=0{os.Exit(status)}
        return
    }}
    t.Fatal("missing exact isolated production CLI arguments")
}

func TestTypedIRManualImportedLibraryRegenerationSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary local manual library regeneration requires pinned Go source profile")
    }
    source:=filepath.Join(root,"source")
    if e=os.Mkdir(source,0700);e!=nil{t.Fatal(e)}
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_manual_imported_library_regeneration")
    inputs:=map[string][]byte{}
    write:=func(rel string,raw []byte){
        path:=filepath.Join(source,filepath.FromSlash(rel))
        if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}
    }
    for _,pin:=range []struct{path,sha string;size int}{
        {"go.mod.txt","f779f03b5da3766c2be12e0ad312bcbad95dea6a2360f1f406d4793aada211d9",48},
        {"cmd/demo/main.go.txt","cca336701ad5d0b65633a3d38f18f590c8a36d37d0b5da052f44a6a6bcbe02d5",149},
        {"ledger/normalize.go.txt","e0d70f3eba83d41993046f158bdc2cf2b2d70953922d55dbf7b61d29a4fc1277",446},
        {"ledger/score.go.txt","a254d45f27b6f0f9998480b322e8cfdb7c0fd2347d556cb3ba1a17b19913bdc6",82},
        {"manual/normalize.rs","f6453ab7e22b779462c9500e799c6f702ea3c3346bb51a18316bbc570be6ef71",167},
        {"manual/adapters.json","dc75dd6da68dcad63a12ce3f757f5f8148af649e502f8d2deccaeb198224de23",459},
        {"variants/score-next.go.txt","5e54b83c1f0d0232f4458540a3b60e41edd0f14f222b94ba5c5f7534818471fb",82},
        {"variants/normalize-stale.go.txt","6073113f098af30264f60393099ced0f168370ee50a6ccac6cce43a1b8eb8b05",450},
        {"variants/adapters-stale.json","39d90f95b29fd1d60f4e4384aaeed95de83aeaa8b6389d3227f79e52377648b7",459},
    }{
        raw,err:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(pin.path)))
        if err!=nil||len(raw)!=pin.size||typedIRManualDigest(raw)!=pin.sha{t.Fatal("different fresh manual imported library source",pin.path,err)}
        inputs[pin.path]=raw
        if strings.HasPrefix(pin.path,"variants/"){continue}
        write(strings.TrimSuffix(pin.path,".txt"),raw)
    }
    snapshot:=func(dir string)map[string]string{
        out:=map[string]string{}
        err:=filepath.WalkDir(dir,func(path string,entry fs.DirEntry,err error)error{
            if err!=nil{return err}
            if entry.IsDir(){return nil}
            if !entry.Type().IsRegular(){t.Fatalf("nonregular fixture/output %s",path)}
            rel,e:=filepath.Rel(dir,path);if e!=nil{return e}
            raw,e:=os.ReadFile(path);if e!=nil{return e}
            out[filepath.ToSlash(rel)]=typedIRManualDigest(raw);return nil
        })
        if err!=nil{t.Fatal(err)}
        return out
    }
    binary,e:=os.Executable();if e!=nil{t.Fatal(e)}
    call:=func(out string,extra ...string)(int,[]byte,[]byte){
        args:=[]string{"-test.run=^TestTypedIRManualImportedLibraryRegenerationCLIChild$","--","translate",
            "--source",source,"--package","./cmd/demo","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out}
        args=append(args,extra...)
        cmd:=exec.Command(binary,args...)
        cmd.Env=append(os.Environ(),"RG_MANUAL_IMPORTED_LIBRARY_REGEN_CHILD=1","GOENV=off","GOWORK=off","GOFLAGS=",
            "GOEXPERIMENT=","GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0","GOTOOLCHAIN=local",
            "GOTELEMETRY=off","GODEBUG=","GOFIPS140=off","GOCACHEPROG=","GOPROXY=off","GONOPROXY=none","GOSUMDB=off","GOVCS=*:off")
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
    beforeSource:=snapshot(source)
    rejected,diagnostics:=filepath.Join(root,"normal-refused"),filepath.Join(root,"failures.json")
    code,stdout,stderr:=call(rejected,"--diagnostics",diagnostics,"--diagnostic-scope","selected")
    if code!=2{t.Fatalf("expected actual unsupported original local library body: %d %s %s",code,stdout,stderr)}
    missing(rejected)
    var original Reject
    if e=json.Unmarshal(stderr,&original);e!=nil||original.Code!="typed-ir-unsupported"||
        (original.Detail!="go indirect invocation requires an immutable checked function parameter"&&
            original.Detail!="go invocation requires a direct checked generated function"){
        t.Fatal("different actual ordinary local library original refusal",e,string(stderr))
    }
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var diag typedIRDiagnosticReport
    if e=json.Unmarshal(raw,&diag);e!=nil||diag.Schema!="go2rust-typed-ir-diagnostics/v1"||diag.NormalFailure!=original{
        t.Fatal("different actual original batch diagnostic report",e)
    }
    const id="go.func/v1:example.test/manualregeneration/ledger#Normalize"
    const scoreID="go.func/v1:example.test/manualregeneration/ledger#Score"
    var failed,blocked bool
    for _,row:=range diag.Functions{
        if row.ID==id&&row.Status=="direct_failure"&&row.GoSHA256==typedIRManualDigest(inputs["ledger/normalize.go.txt"]){failed=true}
        if row.ID==scoreID&&row.Status=="dependency_blocked"{
            for _,path:=range row.BlockedPaths{if path.FailedDeclarationID==id{blocked=true}}
        }
    }
    var candidate *typedIRDiagnosticOverrideCandidate
    for j:=range diag.OverrideCandidates{if diag.OverrideCandidates[j].ID==id{candidate=&diag.OverrideCandidates[j]}}
    if !failed||!blocked||candidate==nil||candidate.GoFile!="ledger/normalize.go"||
        candidate.GoSHA256!=typedIRManualDigest(inputs["ledger/normalize.go.txt"])||
        !typedIRManualCanonicalDigest(candidate.SignatureSHA256)||!typedIRManualCanonicalDigest(candidate.BodySHA256){
        t.Fatal("missing actual direct local manual candidate and generated caller dependency evidence")
    }
    if !reflect.DeepEqual(snapshot(source),beforeSource){t.Fatal("source changed during diagnostics")}
    const hand="manual/normalize.rs"
    handSHA:=typedIRManualDigest(inputs[hand])
    readRows:=func(out string)(typedIRManualMaintenanceReport,typedIRManualMaintenanceRow,typedIRManualMaintenanceRow){
        raw,err:=os.ReadFile(filepath.Join(out,"go2rust-manual-maintenance.json"));if err!=nil{t.Fatal(err)}
        report,err:=typedIRMaintenanceDecode(raw)
        if err!=nil||report==nil||report.Schema!="go2rust-manual-maintenance/v1"||
            report.EntryPackage!="example.test/manualregeneration/cmd/demo"||report.ManualBodies!=1||report.GeneratedBodies==0{
            t.Fatal("different actual ordinary imported library maintenance receipt",err)
        }
        var own,generated typedIRManualMaintenanceRow
        for _,row:=range report.Declarations{if row.ID==id{own=row};if row.ID==scoreID{generated=row}}
        if own.Ownership!="manual"||own.GoFile!="ledger/normalize.go"||own.GoSHA256!=candidate.GoSHA256||
            own.SignatureSHA256!=candidate.SignatureSHA256||own.BodySHA256!=candidate.BodySHA256||own.RustInput!=hand||own.RustSHA256!=handSHA||
            !typedIRProjectRelative(own.SnapshotPath)||!typedIRProjectRelative(own.WrapperPath)||!typedIRProjectRelative(own.Counterpart)||
            generated.Ownership!="generated"||!typedIRProjectRelative(generated.Counterpart){
            t.Fatal("different actual stable checked hand or generated row")
        }
        actual,err:=os.ReadFile(filepath.Join(out,filepath.FromSlash(own.SnapshotPath)))
        if err!=nil||!bytes.Equal(actual,inputs[hand]){t.Fatal("different actual separate hand snapshot",err)}
        raw,err=os.ReadFile(filepath.Join(out,"go2rust-generated-ownership.json"));if err!=nil{t.Fatal(err)}
        var ownership typedIRProjectOwnership
        if err=json.Unmarshal(raw,&ownership);err!=nil||ownership.Schema!="go2rust-generated-ownership/v1"{t.Fatal(err)}
        roles:=map[string]string{own.SnapshotPath:"manual_snapshot",own.WrapperPath:"manual_wrapper"}
        for _,file:=range ownership.Files{
            if role:=roles[file.Path];role!=""{
                if file.Role!=role||file.Owner!=id||file.Input!=hand||file.InputSHA256!=handSHA{
                    t.Fatal("different exact generated hand asset/wrapper ownership",file)
                }
                delete(roles,file.Path)
            }
        }
        if len(roles)!=0{t.Fatal("missing separate hand artifact ownership rows",roles)}
        return *report,own,generated
    }
    initial:=filepath.Join(root,"baseline")
    opts:=[]string{"--manual-adapters","manual/adapters.json","--manual-maintain"}
    code,stdout,stderr=call(initial,opts...)
    if code!=0||len(stderr)!=0{t.Fatalf("actual explicit manual library baseline: %d %s %s",code,stdout,stderr)}
    first,oldHand,oldScore:=readRows(initial)
    initialCensus:=snapshot(initial)
    if !reflect.DeepEqual(snapshot(source),beforeSource){t.Fatal("baseline changed original source")}
    write("ledger/score.go",inputs["variants/score-next.go.txt"])
    nextSource:=snapshot(source)
    refreshed:=filepath.Join(root,"refreshed")
    code,stdout,stderr=call(refreshed,append(append([]string(nil),opts...),"--manual-previous",initial)...)
    if code!=0||len(stderr)!=0{t.Fatalf("actual fresh regeneration: %d %s %s",code,stdout,stderr)}
    next,newHand,newScore:=readRows(refreshed)
    changedLine:="  changed "+newScore.Counterpart
    matches:=0
    for _,line:=range strings.Split(string(stdout),"\n"){if line==changedLine{matches++}}
    if matches!=1{t.Fatal("missing exact successful regeneration changed Score counterpart",changedLine,string(stdout))}
    refreshedCensus:=snapshot(refreshed)
    if first.SourceSHA256==next.SourceSHA256||!reflect.DeepEqual(oldHand.typedIRManualContractRow,newHand.typedIRManualContractRow)||
        oldHand.RustSHA256!=newHand.RustSHA256||oldScore.BodySHA256==newScore.BodySHA256||
        initialCensus[oldScore.Counterpart]==refreshedCensus[newScore.Counterpart]||
        !reflect.DeepEqual(snapshot(initial),initialCensus)||!reflect.DeepEqual(snapshot(source),nextSource){
        t.Fatal("regeneration did not preserve exact hand identity and changed generated counterpart")
    }
    // The unchanged unsupported original body is not silently promoted.
    trial:=filepath.Join(root,"candidate-refused")
    code,stdout,stderr=call(trial,append(append([]string(nil),opts...),"--manual-previous",refreshed,"--manual-candidate",id)...)
    var trialReject Reject
    if code!=2||json.Unmarshal(stderr,&trialReject)!=nil||trialReject!=original{
        t.Fatalf("actual unsupported candidate must preserve the original refusal: %d %s %s",code,stdout,stderr)
    }
    missing(trial)
    if !reflect.DeepEqual(snapshot(refreshed),refreshedCensus)||!reflect.DeepEqual(snapshot(source),nextSource){
        t.Fatal("candidate refusal changed current source or prior generated output")
    }
    // Deliberately re-pin the changed helper in an authored variant;
    // an existing active v1 contract still must refuse the changed body.
    write("ledger/normalize.go",inputs["variants/normalize-stale.go.txt"])
    write("manual/adapters.json",inputs["variants/adapters-stale.json"])
    staleSource:=snapshot(source)
    stale:=filepath.Join(root,"stale-refused")
    code,stdout,stderr=call(stale,append(append([]string(nil),opts...),"--manual-previous",refreshed)...)
    if code!=2||!strings.Contains(string(stderr),"stale manual contract "+id)||!strings.Contains(string(stderr),"declaration/body changed"){
        t.Fatalf("repinned changed helper body must refuse: %d %s %s",code,stdout,stderr)
    }
    missing(stale)
    if !reflect.DeepEqual(snapshot(initial),initialCensus)||!reflect.DeepEqual(snapshot(refreshed),refreshedCensus)||
        !reflect.DeepEqual(snapshot(source),staleSource)||staleSource[hand]!=handSHA{
        t.Fatal("stale refusal changed prior output or authored Rust")
    }
}
