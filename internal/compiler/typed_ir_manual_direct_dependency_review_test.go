package compiler

import (
    "bytes"
    "encoding/json"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "reflect"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRManualDirectDependencyReviewCLIChild(t *testing.T){
    if os.Getenv("RG_MANUAL_DIRECT_DEPENDENCY_REVIEW_CHILD")!="1"{return}
    for j,arg:=range os.Args{if arg=="--"{
        os.Args=append([]string{"go2rust"},os.Args[j+1:]...)
        if status:=Run();status!=0{os.Exit(status)}
        return
    }}
    t.Fatal("missing actual ordinary manual dependency review CLI arguments")
}

func TestTypedIRManualDirectDependencyReviewActualCLI(t *testing.T){
    root:=t.TempDir()
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary v1 manual dependency review requires pinned Go source profile")
    }
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    write:=func(rel,content string){
        path:=filepath.Join(source,filepath.FromSlash(rel))
        if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(path,[]byte(content),0600);err!=nil{t.Fatal(err)}
    }
    const module="example.test/manualdependencyreview"
    const ownerID="go.func/v1:"+module+"/ledger#Normalize"
    const localID="go.func/v1:"+module+"/ledger#local"
    const importedID="go.func/v1:"+module+"/dep#Adjust"
    const ownerBody=`package ledger
import "example.test/manualdependencyreview/dep"
func Normalize(value int64) int64 {
    worker := indirect
    return local(value) + dep.Adjust(value) + worker(value) + int64(len("x"))
}
`
    const localBody=`package ledger
func deep(value int64) int64 {return value+2}
func local(value int64) int64 {return deep(value)+1}
func indirect(value int64) int64 {return value*2}
`
    const importedBody=`package dep
func Adjust(value int64) int64 {return value+5}
func Noise(value int64) int64 {return value+50}
`
    const handBody=`pub(super) fn invoke(value: super::Arg0) -> super::Result0 {
    value.wrapping_mul(4).wrapping_add(9)
}
`
    write("go.mod","module "+module+"\n\ngo 1.23\n")
    write("cmd/demo/main.go",`package main
import (
    "example.test/manualdependencyreview/ledger"
    "example.test/manualdependencyreview/dep"
)
func main(){println(ledger.Normalize(3), dep.Adjust(2))}
`)
    write("ledger/normalize.go",ownerBody)
    write("ledger/helpers.go",localBody)
    write("dep/helpers.go",importedBody)
    write("manual/normalize.rs",handBody)
    plan:=`{"schema":"go2rust-manual-adapters/v1","adapters":[{
        "package":"`+module+`/ledger","go_file":"ledger/normalize.go","go_sha256":"`+typedIRManualDigest([]byte(ownerBody))+`",
        "function":"Normalize","rust_file":"normalize.rs","rust_sha256":"`+typedIRManualDigest([]byte(handBody))+`","args":["value"]
    }]}`
    write("manual/adapters.json",plan)
    census:=func(dir string)map[string]string{
        result:=map[string]string{}
        err:=filepath.WalkDir(dir,func(path string,entry fs.DirEntry,e error)error{
            if e!=nil{return e}
            if entry.IsDir(){return nil}
            if !entry.Type().IsRegular(){t.Fatal("nonregular source/owned output",path)}
            rel,e:=filepath.Rel(dir,path);if e!=nil{return e}
            body,e:=os.ReadFile(path);if e!=nil{return e}
            result[filepath.ToSlash(rel)]=typedIRManualDigest(body)
            return nil
        })
        if err!=nil{t.Fatal(err)}
        return result
    }
    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    call:=func(out string,extra ...string)(int,[]byte,[]byte){
        args:=[]string{"-test.run=^TestTypedIRManualDirectDependencyReviewCLIChild$","--","translate",
            "--source",source,"--package","./cmd/demo","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out}
        args=append(args,extra...)
        cmd:=exec.Command(binary,args...)
        cmd.Env=append(os.Environ(),"RG_MANUAL_DIRECT_DEPENDENCY_REVIEW_CHILD=1","GOENV=off","GOWORK=off","GOFLAGS=",
            "GOEXPERIMENT=","GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0","GOTOOLCHAIN=local",
            "GOTELEMETRY=off","GODEBUG=","GOFIPS140=off","GOCACHEPROG=","GOPROXY=off","GONOPROXY=none","GOSUMDB=off","GOVCS=*:off")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        e:=cmd.Run();status:=0
        if e!=nil{exit,ok:=e.(*exec.ExitError);if !ok{t.Fatal(e)};status=exit.ExitCode()}
        return status,stdout.Bytes(),stderr.Bytes()
    }
    baseOptions:=[]string{"--manual-adapters","manual/adapters.json","--manual-maintain"}
    run:=func(out,previous string,review bool)[]byte{
        args:=append([]string(nil),baseOptions...)
        if previous!=""{args=append(args,"--manual-previous",previous)}
        if review{args=append(args,"--manual-dependency-review")}
        code,stdout,stderr:=call(out,args...)
        if code!=0||len(stderr)!=0{t.Fatalf("actual ordinary active manual generation: %d %s %s",code,stdout,stderr)}
        return stdout
    }
    missing:=func(path string){if _,err:=os.Lstat(path);!os.IsNotExist(err){t.Fatal("unexpected output",path,err)}}
    read:=func(out string,name string)[]byte{
        body,err:=os.ReadFile(filepath.Join(out,name));if err!=nil{t.Fatal(err)}
        return body
    }
    reviewFor:=func(out string)(typedIRManualDirectDependencyReport,typedIRManualDependencyOwnerReview,*typedIRManualMaintenanceReport){
        var report typedIRManualDirectDependencyReport
        body:=read(out,typedIRManualDirectDependencyReviewPath)
        if err:=json.Unmarshal(body,&report);err!=nil||report.Schema!=typedIRManualDirectDependencyReviewSchema||
            report.EntryPackage!=module+"/cmd/demo"||report.Scope!="checked_direct_local_receiverless_functions"||
            report.TransitiveDependenciesAnalyzed||report.BehavioralQualification||report.ManualAuthorityGranted||len(report.Owners)!=1{
            t.Fatal("different actual review-only report",err)
        }
        maintenance,err:=typedIRMaintenanceDecode(read(out,typedIRManualMaintenancePath))
        if err!=nil||maintenance==nil||maintenance.Schema!="go2rust-manual-maintenance/v1"||
            maintenance.SourceSHA256!=report.SourceSHA256||maintenance.ManualManifestSHA256!=report.ManualManifestSHA256||
            maintenance.ManualBodies!=1||len(maintenance.Promoted)!=0||maintenance.CandidateID!=""{
            t.Fatal("different separate actual active v1 contract",err)
        }
        owner:=report.Owners[0]
        if owner.OwnerID!=ownerID||len(owner.Direct)!=2||owner.Direct[0].Source.ID!=importedID||owner.Direct[1].Source.ID!=localID||
            len(owner.UnknownSites)!=1||owner.UnknownSites[0].Kind!="indirect_or_unproved_call"||owner.BuiltinCalls!=1||owner.TypeConversions!=1{
            t.Fatal("different actual direct and unknown original source observations",owner)
        }
        for _,d:=range owner.Direct{
            if len(d.Sites)!=1||!typedIRManualDependencyValidSource(d.Source)||!typedIRManualDependencyValidSite(d.Sites[0]){
                t.Fatal("missing actual checked source dependency identity/span",d)
            }
        }
        // The ordinary command independently calls dep.Adjust through
        // its generated Go body; the local helper is only original
        // source behind the manually replaced owner.
        declarations:=map[string]typedIRManualMaintenanceRow{}
        for _,row:=range maintenance.Declarations{declarations[row.ID]=row}
        imported,ok:=declarations[importedID]
        source:=owner.Direct[0].Source
        if !ok||imported.Ownership!="generated"||source.Package!=imported.Package||source.Function!=imported.Function||
            source.GoFile!=imported.GoFile||source.GoSHA256!=imported.GoSHA256||source.GoFileVersion!=imported.GoFileVersion||
            source.DeclarationSHA256!=imported.DeclarationSHA256||source.BodySHA256!=imported.BodySHA256||source.GoSignature!=imported.GoSignature{
            t.Fatal("missing actual overlapping prior maintained declaration evidence")
        }
        if _,ok:=declarations[localID];ok{t.Fatal("manual-cut source helper falsely requires a generated maintenance row")}
        if _,ok:=typedIRManualDependencyReadPrevious(body,maintenance,read(out,typedIRProjectOwnershipPath));!ok{t.Fatal("actual review sidecar cannot be read as prior evidence")}
        var ownership typedIRProjectOwnership
        if err=json.Unmarshal(read(out,typedIRProjectOwnershipPath),&ownership);err!=nil{t.Fatal(err)}
        found:=false
        for _,row:=range ownership.Files{if row.Path==typedIRManualDirectDependencyReviewPath{
            if found||row.Role!="generated"||row.Owner!="compiler"||row.SHA256!=typedIRManualDigest(body){t.Fatal("different separate review sidecar ownership",row)}
            found=true
        }}
        if !found{t.Fatal("missing exact generated review ownership row")}
        return report,owner,maintenance
    }
    original:=census(source)
    legacy:=filepath.Join(root,"legacy-baseline")
    run(legacy,"",false)
    missing(filepath.Join(legacy,typedIRManualDirectDependencyReviewPath))
    legacyCensus:=census(legacy)
    baseline:=filepath.Join(root,"review-baseline")
    run(baseline,legacy,true)
    first,firstOwner,firstMaintenance:=reviewFor(baseline)
    if first.PreviousObservation!="previous_observations_missing"||firstOwner.Comparison!="previous_observations_missing"||
        len(firstOwner.Changes)!=0||!bytes.Equal(read(legacy,typedIRManualMaintenancePath),read(baseline,typedIRManualMaintenancePath)){
        t.Fatal("old missing review evidence became inferred unchanged or changed v1 report")
    }
    if !reflect.DeepEqual(census(legacy),legacyCensus)||!reflect.DeepEqual(census(source),original){t.Fatal("baseline mutated prior or authored source")}
    baselineCensus:=census(baseline)
    // The original owner body/ABI is unchanged. These changes affect
    // an unobserved transitive body and an unrelated sibling of a direct
    // function, not the observed direct declaration itself.
    write("ledger/helpers.go",strings.Replace(localBody,"return value+2","return value+4",1))
    write("dep/helpers.go",strings.Replace(importedBody,"return value+50","return value+60",1))
    revisionOne:=census(source)
    observed:=filepath.Join(root,"direct-unchanged")
    run(observed,baseline,true)
    second,secondOwner,_:=reviewFor(observed)
    if second.PreviousObservation!="verified_previous_observations"||secondOwner.Comparison!="compared_direct_observations"||
        len(secondOwner.Changes)!=0||secondOwner.OwnerBodySHA256!=firstOwner.OwnerBodySHA256{
        t.Fatal("unrelated sibling/transitive code inferred to be direct declaration change",secondOwner)
    }
    for j:=range firstOwner.Direct{
        old,now:=firstOwner.Direct[j].Source,secondOwner.Direct[j].Source
        if old.GoSHA256==now.GoSHA256||old.DeclarationSHA256!=now.DeclarationSHA256||old.BodySHA256!=now.BodySHA256{
            t.Fatal("missing measured unchanged dependency region despite changed full file")
        }
    }
    observedCensus:=census(observed)
    // A direct imported function body changes, with the original manual
    // body/ABI and hand asset left untouched. Review, never promotion.
    write("dep/helpers.go",strings.Replace(strings.Replace(importedBody,"return value+50","return value+60",1),"return value+5}","return value+7}",1))
    revisionTwo:=census(source)
    refreshed:=filepath.Join(root,"direct-changed")
    stdout:=run(refreshed,observed,true)
    third,thirdOwner,thirdMaintenance:=reviewFor(refreshed)
    if third.PreviousObservation!="verified_previous_observations"||thirdOwner.Comparison!="compared_direct_observations"||
        len(thirdOwner.Changes)!=1||thirdOwner.Changes[0].ID!=importedID||thirdOwner.Changes[0].Status!="changed_direct_declaration"||
        !slices.Equal(thirdOwner.Changes[0].ChangedFields,[]string{"declaration_sha256","body_sha256"})||
        thirdOwner.OwnerBodySHA256!=firstOwner.OwnerBodySHA256||
        !strings.Contains(string(stdout),"manual-dependency-review: 1 direct declaration changes, 1 unknown sites; verified_previous_observations; transitive dependencies not analyzed"){
        t.Fatal("actual direct dependency body change missing report-only review signal",thirdOwner,string(stdout))
    }
    oldRow,newRow:=typedIRManualMaintenanceRow{},typedIRManualMaintenanceRow{}
    for _,row:=range firstMaintenance.Declarations{if row.ID==ownerID{oldRow=row}}
    for _,row:=range thirdMaintenance.Declarations{if row.ID==ownerID{newRow=row}}
    if oldRow.Ownership!="manual"||newRow.Ownership!="manual"||
        !reflect.DeepEqual(oldRow.typedIRManualContractRow,newRow.typedIRManualContractRow)||oldRow.RustSHA256!=newRow.RustSHA256||
        !reflect.DeepEqual(census(legacy),legacyCensus)||!reflect.DeepEqual(census(baseline),baselineCensus)||
        !reflect.DeepEqual(census(observed),observedCensus)||!reflect.DeepEqual(census(source),revisionTwo)||
        revisionOne["manual/normalize.rs"]!=revisionTwo["manual/normalize.rs"]||revisionTwo["manual/normalize.rs"]!=original["manual/normalize.rs"]{
        t.Fatal("report-only dependency change mutated prior/source or changed manual authority")
    }
    // The strict prior observation decoder must not turn unbound/invalid
    // sidecar content into checked previous evidence. No physical prior
    // tree is edited or re-pinned for this test.
    thirdLedger:=read(refreshed,typedIRProjectOwnershipPath)
    var invalid typedIRManualDirectDependencyReport
    if err=json.Unmarshal(read(refreshed,typedIRManualDirectDependencyReviewPath),&invalid);err!=nil{t.Fatal(err)}
    invalid.SourceSHA256=strings.Repeat("0",64)
    bad,err:=json.Marshal(invalid);if err!=nil{t.Fatal(err)}
    if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);ok{t.Fatal("unbound previous review accepted")}
    if err=json.Unmarshal(read(refreshed,typedIRManualDirectDependencyReviewPath),&invalid);err!=nil{t.Fatal(err)}
    invalid.Owners[0].Comparison="invented_comparison"
    bad,err=json.Marshal(invalid);if err!=nil{t.Fatal(err)}
    if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);ok{t.Fatal("invalid previous comparison state accepted")}
    if err=json.Unmarshal(read(refreshed,typedIRManualDirectDependencyReviewPath),&invalid);err!=nil{t.Fatal(err)}
    invalid.Owners[0].Changes[0].Status="invented_change"
    bad,err=json.Marshal(invalid);if err!=nil{t.Fatal(err)}
    if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);ok{t.Fatal("invalid previous change shape accepted")}
    var partial map[string]json.RawMessage
    if err=json.Unmarshal(read(refreshed,typedIRManualDirectDependencyReviewPath),&partial);err!=nil{t.Fatal(err)}
    delete(partial,"transitive_dependencies_analyzed")
    bad,err=json.Marshal(partial);if err!=nil{t.Fatal(err)}
    if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);ok{t.Fatal("missing previous report scope flag accepted")}
    previousRaw:=read(refreshed,typedIRManualDirectDependencyReviewPath)
    decodePhysical:=func()map[string]any{
        var actual map[string]any
        if err:=json.Unmarshal(previousRaw,&actual);err!=nil{t.Fatal(err)}
        return actual
    }
    physicalOwner:=func(doc map[string]any)map[string]any{return doc["owners"].([]any)[0].(map[string]any)}
    physicalSite:=func(doc map[string]any,kind string)map[string]any{
        owner:=physicalOwner(doc)
        if kind=="direct"{return owner["direct"].([]any)[0].(map[string]any)["sites"].([]any)[0].(map[string]any)}
        return owner["unknown_sites"].([]any)[0].(map[string]any)["site"].(map[string]any)
    }
    // Explicit zero is valid; missing/null must never masquerade as it.
    for _,kind:=range []string{"owner","direct","unknown"}{
        keys:=[]string{"start","end","line","column"}
        if kind=="owner"{keys=[]string{"builtin_calls","type_conversions"}}
        for _,key:=range keys{
            for _,omit:=range []bool{true,false}{
                doc:=decodePhysical()
                target:=physicalOwner(doc)
                if kind!="owner"{target=physicalSite(doc,kind)}
                if omit{delete(target,key)}else{target[key]=nil}
                changed,err:=json.Marshal(doc);if err!=nil{t.Fatal(err)}
                if _,ok:=typedIRManualDependencyReadPrevious(changed,thirdMaintenance,thirdLedger);ok{
                    t.Fatal("missing/null required previous numeric observation accepted",kind,key,omit)
                }
            }
        }
    }
    zero:=decodePhysical()
    physicalOwner(zero)["builtin_calls"]=0
    physicalOwner(zero)["type_conversions"]=0
    physicalSite(zero,"direct")["start"]=0
    physicalSite(zero,"unknown")["start"]=0
    bad,err=json.Marshal(zero);if err!=nil{t.Fatal(err)}
    if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);!ok{t.Fatal("explicit structurally valid zero was mistaken for omitted/null")}
    // Contradictory but well-shaped source fields cannot be authenticated
    // by the independently verified prior ownership bytes. Bind them to
    // the actual overlapping generated Adjust maintenance row, without
    // requiring a maintenance row for the actual manual-cut helper.
    for _,field:=range []string{"go_file","go_sha256","go_file_version","declaration_sha256","body_sha256","go_signature"}{
        var contradiction typedIRManualDirectDependencyReport
        if err=json.Unmarshal(previousRaw,&contradiction);err!=nil{t.Fatal(err)}
        target:=&contradiction.Owners[0].Direct[0].Source
        if target.ID!=importedID{t.Fatal("wrong actual overlapping dependency target")}
        switch field{
        case "go_file":target.GoFile="dep/different.go"
        case "go_sha256":target.GoSHA256=strings.Repeat("0",64)
        case "go_file_version":target.GoFileVersion="go1.24"
        case "declaration_sha256":target.DeclarationSHA256=strings.Repeat("0",64)
        case "body_sha256":target.BodySHA256=strings.Repeat("0",64)
        case "go_signature":target.GoSignature="func(value int64) int"
        }
        if !typedIRManualDependencyValidSource(*target){t.Fatal("adverse source row should be otherwise well-shaped",field)}
        bad,err=json.Marshal(contradiction);if err!=nil{t.Fatal(err)}
        if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);ok{t.Fatal("contradictory overlapping prior source evidence accepted",field)}
    }
    // The source-only local helper's file has no maintenance
    // declaration row, but its verified Go counterpart independently
    // records the actual source file identity.
    ownership,err:=typedIRProjectDecodeOwnership(thirdLedger)
    if err!=nil{t.Fatal(err)}
    const helperFile="ledger/helpers.go"
    counterpartFound:=false
    for _,row:=range ownership.Files{
        if row.Role==typedIRProjectCounterpartRole&&row.Input==helperFile{
            counterpartFound=true
            if row.Owner!=module+"/ledger"||row.InputSHA256!=thirdOwner.Direct[1].Source.GoSHA256{
                t.Fatal("different actual source-only helper counterpart evidence")
            }
        }
    }
    for _,row:=range thirdMaintenance.Declarations{if row.GoFile==helperFile{t.Fatal("source-only helper file unexpectedly maintained")}}
    if !counterpartFound||thirdOwner.Direct[1].Source.ID!=localID{t.Fatal("missing actual source-only helper counterpart control")}
    if !typedIRManualDependencyMatchesCounterpart(nil,helperFile,module+"/ledger",thirdOwner.Direct[1].Source.GoSHA256){
        t.Fatal("source-only helper incorrectly requires a counterpart")
    }
    for _,alter:=range []func(*typedIRManualDependencySource){
        func(s *typedIRManualDependencySource){s.GoSHA256=strings.Repeat("c",64)},
        func(s *typedIRManualDependencySource){s.Package+="/different";s.ID="go.func/v1:"+s.Package+"#"+s.Function},
    }{
        var adverse typedIRManualDirectDependencyReport
        if err=json.Unmarshal(previousRaw,&adverse);err!=nil{t.Fatal(err)}
        target:=&adverse.Owners[0].Direct[1].Source
        alter(target)
        if *target==thirdOwner.Direct[1].Source||!typedIRManualDependencyValidSource(*target){t.Fatal("invalid source-only counterpart contradiction")}
        bad,e:=json.Marshal(adverse);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(bad,thirdMaintenance,thirdLedger);ok{t.Fatal("contradictory verified source-only counterpart accepted")}
    }
    for j,options:=range [][]string{
        {"--manual-dependency-review"},
        append(append([]string{},baseOptions...),"--manual-dependency-review","--manual-previous",refreshed,"--manual-candidate",ownerID),
        append(append([]string{},baseOptions...),"--manual-dependency-review","--rust-source-map"),
    }{
        out:=filepath.Join(root,[]string{"missing-maintenance","candidate-mixed","source-map-mixed"}[j])
        code,_,stderr:=call(out,options...)
        if code!=2||!strings.Contains(string(stderr),"direct dependency review requires explicit ordinary active v1 manual maintenance"){
            t.Fatal("different adjacent scope refusal",code,string(stderr))
        }
        missing(out)
    }
}

func TestTypedIRManualDirectDependencySharedTargetAndBulkInventory(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("could not establish private physical source root",err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||
        env.GOFLAGS!=""||env.GOEXPERIMENT!=""{t.Skip("ordinary manual direct dependency inventory requires pinned source profile")}
    source:=filepath.Join(root,"source")
    const module="example.test/manualsharedsource"
    const prefix="go.func/v1:"+module+"/library#"
    const goBody=`package library
func shared(value int64)int64{return value+1}
func First(value int64)int64{return shared(value)+2}
func Second(value int64)int64{return shared(value)+3}
`
    const handFirst=`pub(super) fn invoke(value: super::Arg0) -> super::Result0 { value.wrapping_add(3) }
`
    const handSecond=`pub(super) fn invoke(value: super::Arg0) -> super::Result0 { value.wrapping_add(4) }
`
    files:=map[string]string{
        "go.mod":"module "+module+"\n\ngo 1.23\n",
        "cmd/demo/main.go":"package main\nimport \""+module+"/library\"\nfunc main(){println(library.First(2),library.Second(3))}\n",
        "library/values.go":goBody,
        "manual/first.rs":handFirst,
        "manual/second.rs":handSecond,
        "manual/adapters.json":`{"schema":"go2rust-manual-adapters/v1","adapters":[
          {"package":"`+module+`/library","go_file":"library/values.go","go_sha256":"`+typedIRManualDigest([]byte(goBody))+`",
           "function":"First","rust_file":"first.rs","rust_sha256":"`+typedIRManualDigest([]byte(handFirst))+`","args":["value"]},
          {"package":"`+module+`/library","go_file":"library/values.go","go_sha256":"`+typedIRManualDigest([]byte(goBody))+`",
           "function":"Second","rust_file":"second.rs","rust_sha256":"`+typedIRManualDigest([]byte(handSecond))+`","args":["value"]}]}`,
    }
    for rel,body:=range files{
        path:=filepath.Join(source,filepath.FromSlash(rel))
        if err=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
        if err=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    for key,value:=range map[string]string{"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off","GODEBUG":"","GOFIPS140":"off",
        "GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off"}{t.Setenv(key,value)}
    p,err:=loadTypedIR(source,"./cmd/demo","omit")
    if err!=nil{t.Fatal("actual checked source inventory",err)}
    standard,err:=typedIRDiagnosticDeclarations(p)
    if err!=nil{t.Fatal(err)}
    bulk,err:=typedIRManualDependencyDiagnosticDeclarations(p)
    if err!=nil||len(bulk)!=len(standard){t.Fatal("different bulk checked inventory",err)}
    contracts:=0
    for j,row:=range standard{
        if row.ManualContract!=nil{contracts++}
        row.ManualContract=nil
        if bulk[j]!=row{t.Fatal("bulk row changed checked source evidence",row.ID)}
    }
    if contracts==0{t.Fatal("control did not exercise ordinary optional contract encoding")}
    // Duplicate actual package membership or declaration membership must
    // still fail closed in the bulk path, not be hidden by its index.
    found:=false
    for _,file:=range p.Files[1:]{
        if file.Path!="library/values.go"{continue}
        found=true
        pkg:=p.SourcePackage(file.Package)
        saved:=pkg.Files
        pkg.Files=append(pkg.Files,file.AST)
        _,bulkErr:=typedIRManualDependencyDiagnosticDeclarations(p)
        pkg.Files=saved
        if bulkErr==nil{t.Fatal("bulk accepted duplicate package file membership")}
        savedDecls:=file.AST.Decls
        file.AST.Decls=append(file.AST.Decls,file.AST.Decls[0])
        _,bulkErr=typedIRManualDependencyDiagnosticDeclarations(p)
        file.AST.Decls=savedDecls
        if bulkErr==nil{t.Fatal("bulk accepted duplicate declaration membership")}
    }
    if !found{t.Fatal("missing actual checked shared source file")}

    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    out:=filepath.Join(root,"review")
    cmd:=exec.Command(binary,"-test.run=^TestTypedIRManualDirectDependencyReviewCLIChild$","--","translate",
        "--source",source,"--package","./cmd/demo","--backend","typed-ir","--tests","omit","--postprocess","none",
        "--out",out,"--manual-adapters","manual/adapters.json","--manual-maintain","--manual-dependency-review")
    cmd.Env=append(os.Environ(),"RG_MANUAL_DIRECT_DEPENDENCY_REVIEW_CHILD=1")
    var stderr bytes.Buffer
    cmd.Stderr=&stderr
    if err=cmd.Run();err!=nil{t.Fatal("actual two-owner ordinary source-only generation",err,stderr.String())}
    read:=func(name string)[]byte{raw,e:=os.ReadFile(filepath.Join(out,name));if e!=nil{t.Fatal(e)};return raw}
    sidecar:=read(typedIRManualDirectDependencyReviewPath)
    ledgerRaw:=read(typedIRProjectOwnershipPath)
    prior,err:=typedIRMaintenanceDecode(read(typedIRManualMaintenancePath))
    if err!=nil{t.Fatal(err)}
    var report typedIRManualDirectDependencyReport
    if err=json.Unmarshal(sidecar,&report);err!=nil||len(report.Owners)!=2{t.Fatal("missing actual two-owner observation",err)}
    left,right:=report.Owners[0],report.Owners[1]
    if left.OwnerID!=prefix+"First"||right.OwnerID!=prefix+"Second"||len(left.Direct)!=1||len(right.Direct)!=1||
        left.Direct[0].Source.ID!=prefix+"shared"||left.Direct[0].Source!=right.Direct[0].Source||
        len(left.Direct[0].Sites)!=1||len(right.Direct[0].Sites)!=1||left.Direct[0].Sites[0]==right.Direct[0].Sites[0]{
        t.Fatal("actual independent owners did not observe one shared source with distinct sites")
    }
    for _,row:=range prior.Declarations{if row.ID==prefix+"shared"{t.Fatal("source-only shared target unexpectedly acquired maintenance row")}}
    if _,ok:=typedIRManualDependencyReadPrevious(sidecar,prior,ledgerRaw);!ok{t.Fatal("consistent shared prior source refused")}
    // Alter one owner's evidence only in memory: each record individually
    // remains well-shaped but the repeated source ID cannot disagree.
    for _,alter:=range []func(*typedIRManualDependencySource){
        func(s *typedIRManualDependencySource){s.BodySHA256=strings.Repeat("a",64)},
        func(s *typedIRManualDependencySource){s.GoSignature="func(value int64) bool"},
    }{
        var adverse typedIRManualDirectDependencyReport
        if err=json.Unmarshal(sidecar,&adverse);err!=nil{t.Fatal(err)}
        target:=&adverse.Owners[1].Direct[0].Source
        alter(target)
        if *target==left.Direct[0].Source||!typedIRManualDependencyValidSource(*target){t.Fatal("invalid contradictory-source fixture")}
        bad,e:=json.Marshal(adverse);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(bad,prior,ledgerRaw);ok{t.Fatal("conflicting repeated source-only dependency accepted")}
    }
    // Repeated direct source records can agree by declaration ID but
    // still contradict the same physical file's maintained owner rows.
    // Change both observations together; each remains well-shaped and
    // their owner-specific call sites remain intact.
    for _,alter:=range []func(*typedIRManualDependencySource){
        func(s *typedIRManualDependencySource){s.GoSHA256=strings.Repeat("b",64)},
        func(s *typedIRManualDependencySource){s.GoFileVersion="go1.22"},
        func(s *typedIRManualDependencySource){s.Package+="/different";s.ID="go.func/v1:"+s.Package+"#"+s.Function},
    }{
        var adverse typedIRManualDirectDependencyReport
        if err=json.Unmarshal(sidecar,&adverse);err!=nil{t.Fatal(err)}
        for i:=range adverse.Owners{alter(&adverse.Owners[i].Direct[0].Source)}
        a,b:=adverse.Owners[0].Direct[0].Source,adverse.Owners[1].Direct[0].Source
        if a!=b||a==left.Direct[0].Source||!typedIRManualDependencyValidSource(a){
            t.Fatal("invalid agreeing contradictory-file fixture")
        }
        bad,e:=json.Marshal(adverse);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(bad,prior,ledgerRaw);ok{t.Fatal("conflicting same-file evidence accepted")}
    }
    if !bytes.Equal(sidecar,read(typedIRManualDirectDependencyReviewPath)){t.Fatal("in-memory control changed physical sidecar")}
    for rel,body:=range files{
        actual,e:=os.ReadFile(filepath.Join(source,filepath.FromSlash(rel)))
        if e!=nil||string(actual)!=body{t.Fatal("source or hand asset modified",rel,e)}
    }
}
