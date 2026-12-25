package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const archiveMaintenanceIdentity="go.func/v1:example.test/base#Scale"

func archiveTestMaintenanceVariation()archiveTestVariation{
    v:=archiveTestManualVariation()
    // Candidate promotion needs an original body the compiler can now
    // generate. The independent #949 select-body refusal remains the
    // intentionally unsupported hand-bound donor witness.
    v.base=strings.Replace(v.base,"func Scale(v int) int { select { default: return v*2 } }",
        "func Scale(v int) int { return v*2 }",1)
    return v
}

type archiveMaintenancePhase struct{
    name,path string
    output string
    files map[string][]byte
    report typedIRManualMaintenanceReport
}
func archiveTestMaintenancePhase(t *testing.T,name,dir,output string,v archiveTestVariation,want string)archiveMaintenancePhase{
    t.Helper()
    files,err:=typedIRProjectReadPrevious(dir)
    if err!=nil{t.Fatalf("different exact archived maintenance physical inventory %s: %v",name,err)}
    var r typedIRManualMaintenanceReport
    if err=json.Unmarshal(files[typedIRManualMaintenancePath],&r);err!=nil||r.Schema!=typedIRArchivedMaintenanceSchema||
        r.EntryPackage!="example.test/command"||!typedIRManualCanonicalDigest(r.SourceSHA256)||
        !typedIRManualCanonicalDigest(r.CompilerSHA256)||files[typedIRRustSourceMapPath]!=nil{
        t.Fatalf("different actual archived v1 maintenance report %s: %v",name,err)
    }
    var receipt struct{Schema,GoModSHA,GoSumSHA string;Modules []typedIRArchivedModulePin;Sources []struct{Go,Package,SHA256 string}}
    raw:=files["go2rust-ordinary-archive-source.json"]
    if err=json.Unmarshal(raw,&receipt);err!=nil||receipt.Schema!="go2rust-ordinary-archive-source/v1"||
        len(receipt.Modules)!=2||len(receipt.Sources)!=2{t.Fatalf("different actual archived source receipt %s: %v",name,err)}
    found:=false
    for _,src:=range receipt.Sources{
        if src.Go==archiveTestManualGoFile&&src.Package=="example.test/base"&&src.SHA256==typedIRManualDigest([]byte(v.base)){found=true}
    }
    if !found{t.Fatal("archived original maintenance donor not bound")}
    ownership,err:=typedIRProjectDecodeOwnership(files[typedIRProjectOwnershipPath]);if err!=nil{t.Fatal(err)}
    owned:=false
    for _,row:=range ownership.Files{
        if row.Path=="go2rust-ordinary-archive-source.json"&&row.Role==typedIRProjectGeneratedRole&&
            row.SHA256==typedIRManualDigest(raw)&&row.Bytes==int64(len(raw)){owned=true}
    }
    if !owned{t.Fatal("actual archive provenance was not sealed into maintenance ownership")}
    var body *typedIRManualMaintenanceRow
    for j:=range r.Declarations{if r.Declarations[j].ID==archiveMaintenanceIdentity{if body!=nil{t.Fatal("duplicate maintained owner")};body=&r.Declarations[j]}}
    if body==nil||body.GoFile!=archiveTestManualGoFile||body.GoSHA256!=typedIRManualDigest([]byte(v.base)){
        t.Fatalf("different exact archived maintenance original declaration %s",name)
    }
    switch want{
    case "manual":
        if r.ManualBodies!=1||r.CandidateID!=""||len(r.Promoted)!=0||body.Ownership!="manual"||
            body.RustInput!="owned/bridge.rs"||body.RustSHA256!=typedIRManualDigest([]byte(archiveTestManualHand))||
            !bytes.Equal(files[body.SnapshotPath],[]byte(archiveTestManualHand)){
            t.Fatalf("different active archived hand ownership %s",name)
        }
    case "candidate":
        if r.ManualBodies!=0||r.CandidateID!=archiveMaintenanceIdentity||r.CandidateStatus!="compiler_generated_candidate_not_promoted"||
            r.CandidateOriginalRust!="owned/bridge.rs"||r.CandidateOriginalRustSHA256!=typedIRManualDigest([]byte(archiveTestManualHand))||
            body.Ownership!="generated"||len(r.Promoted)!=0||files["go2rust-manual-adapters.json"]!=nil{
            t.Fatal("archived candidate was not separately generated or silently promoted")
        }
    case "promoted":
        if r.ManualBodies!=0||r.CandidateID!=""||len(r.Promoted)!=1||r.Promoted[0]!=archiveMaintenanceIdentity||
            body.Ownership!="generated"||files["go2rust-manual-adapters.json"]!=nil{
            t.Fatal("different explicit archived candidate promotion")
        }
    default:t.Fatal("different archive maintenance test phase")
    }
    return archiveMaintenancePhase{name:name,path:dir,output:output,files:files,report:r}
}

// One actual selected archive command lifecycle. Reuse for normal
// first-party ownership controls and the separately qualified native
// versus Go-free Rust executions. Runtime observer may retain the
// revised native stream rather than rebuilding it for candidate/promotion.
func archiveTestMaintenanceLifecycle(t *testing.T,app,work string,v archiveTestVariation,
    invoke func(label string,want int,args ...string)Reject,observe func(archiveMaintenancePhase),controls bool)[]archiveMaintenancePhase{
    t.Helper()
    manual:=archiveTestManualWrite(t,app,archiveTestManualSpec(v))
    handPath:=filepath.Join(app,"owned","bridge.rs")
    originalHand,err:=os.ReadFile(handPath);if err!=nil{t.Fatal(err)}
    cache:=os.Getenv("GOMODCACHE")
    archiveSourcePath:=filepath.Join(cache,"example.test/base@v1.0.0","same.go")
    archiveBytes,err:=os.ReadFile(archiveSourcePath);if err!=nil{t.Fatal(err)}
    originalMod,err:=os.ReadFile(filepath.Join(app,"go.mod"));if err!=nil{t.Fatal(err)}
    originalSum,err:=os.ReadFile(filepath.Join(app,"go.sum"));if err!=nil{t.Fatal(err)}
    phase:=func(label,previous,manifest,candidate string,want int,extra ...string)string{
        t.Helper();out:=filepath.Join(work,label)
        args:=[]string{"translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--manual-maintain","--out",out}
        if previous!=""{args=append(args,"--manual-previous",previous)}
        if manifest!=""{args=append(args,"--manual-adapters",manifest)}
        if candidate!=""{args=append(args,"--manual-candidate",candidate)}
        args=append(args,extra...)
        rejection:=invoke(label,want,args...)
        if want!=0{
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("archived maintenance refusal published partial output")}
            expected:=map[string]string{
                "candidate-is-not-prior":"previous output is not an active original maintenance generation",
                "cache-as-prior":"archived maintenance previous generation must be canonical and outside the original module cache",
                "maintenance-map":"archived v1 maintenance does not yet combine",
                "maintenance-diagnostics":"archived v1 maintenance does not yet combine",
                "prior-no-archive":"archived v1 maintenance requires the same actual archive source receipt",
                "prior-retagged":"archived v1 maintenance requires the same actual archive source receipt",
                "changed-archive-input":"archived v1 maintenance requires the same actual archive source receipt",
            }[label]
            if expected==""||!strings.Contains(rejection.Detail,expected){t.Fatalf("different actual archived maintenance guard %s: %+v",label,rejection)}
        }
        return out
    }
    phases:=[]archiveMaintenancePhase{}
    add:=func(label,dir,expected,want string){
        t.Helper();p:=archiveTestMaintenancePhase(t,label,dir,expected,v,want)
        phases=append(phases,p)
        if observe!=nil{observe(p)}
    }
    active:=phase("active","",manual,"",0)
    add("active",active,v.expectedStdout(),"manual")
    revised:=strings.Replace(v.main,"n+=2","n+=3",1)
    if revised==v.main{t.Fatal("different local caller-only maintenance change")}
    if err=os.WriteFile(filepath.Join(app,v.mainName()),[]byte(revised),0600);err!=nil{t.Fatal(err)}
    revisedOutput:=strings.Replace(strings.Replace(v.expectedStdout(),"command init 17","command init 18",1),"entry 476","entry 504",1)
    regen:=phase("regenerated",active,manual,"",0)
    add("regenerated",regen,revisedOutput,"manual")
    candidate:=phase("candidate",regen,manual,archiveMaintenanceIdentity,0)
    add("candidate",candidate,revisedOutput,"candidate")
    promoted:=phase("promoted",regen,"","",0)
    add("promoted",promoted,revisedOutput,"promoted")
    if phases[0].report.SourceSHA256==phases[1].report.SourceSHA256||
        phases[1].report.SourceSHA256!=phases[2].report.SourceSHA256||
        phases[1].report.SourceSHA256!=phases[3].report.SourceSHA256{
        t.Fatal("different local caller revision/unchanged candidate source identities")
    }
    for _,p:=range phases{
        actual,err:=typedIRProjectReadPrevious(p.path)
        if err!=nil||!typedIRRustCheckSame(p.files,actual)||
            !bytes.Equal(p.files["go2rust-ordinary-archive-source.json"],phases[0].files["go2rust-ordinary-archive-source.json"]){
            t.Fatalf("prior archived generation changed or archive closure drifted: %s: %v",p.name,err)
        }
    }
    if controls{
        phase("candidate-is-not-prior",candidate,manual,"",2)
        phase("cache-as-prior",cache,manual,"",2)
        phase("maintenance-map","",manual,"",2,"--rust-source-map")
        phase("maintenance-diagnostics","",manual,"",2,"--diagnostics",filepath.Join(work,"unqualified-batch.json"))
        // A prior independently verified physical inventory without
        // actual archive origin is not implicitly migrated to it, even
        // when its other files and report remain internally coherent.
        local:=filepath.Join(work,"coherent-no-archive")
        if err=os.Mkdir(local,0700);err!=nil{t.Fatal(err)}
        ledger,err:=typedIRProjectDecodeOwnership(phases[1].files[typedIRProjectOwnershipPath]);if err!=nil{t.Fatal(err)}
        filtered:=[]typedIRProjectOwnedFile{}
        for _,row:=range ledger.Files{if row.Path!="go2rust-ordinary-archive-source.json"{filtered=append(filtered,row)}}
        ledger.Files=filtered
        ledgerRaw,err:=typedIRProjectEncodeOwnership(ledger);if err!=nil{t.Fatal(err)}
        for path,body:=range phases[1].files{
            if path=="go2rust-ordinary-archive-source.json"{continue}
            if path==typedIRProjectOwnershipPath{body=ledgerRaw}
            leaf:=filepath.Join(local,filepath.FromSlash(path))
            if err=os.MkdirAll(filepath.Dir(leaf),0700);err!=nil{t.Fatal(err)}
            if err=os.WriteFile(leaf,body,0600);err!=nil{t.Fatal(err)}
        }
        if _,err=typedIRProjectReadPrevious(local);err!=nil{t.Fatalf("counterfeit prior no longer independently physically valid: %v",err)}
        phase("prior-no-archive",local,manual,"",2)
        // A coherent ordinary-v1 retag with the genuine archive
        // receipt still present is not the explicit archived schema.
        // Older ordinary readers reject the real archive-v1 tag.
        retagged:=filepath.Join(work,"coherent-ordinary-retag")
        if err=os.Mkdir(retagged,0700);err!=nil{t.Fatal(err)}
        sourceReport:=phases[1].files[typedIRManualMaintenancePath]
        oldTag,newTag:=[]byte(typedIRArchivedMaintenanceSchema),[]byte("go2rust-manual-maintenance/v1")
        if bytes.Count(sourceReport,oldTag)!=1{t.Fatal("different exact archived report schema token")}
        changedReport:=bytes.Replace(sourceReport,oldTag,newTag,1)
        ledger,err=typedIRProjectDecodeOwnership(phases[1].files[typedIRProjectOwnershipPath]);if err!=nil{t.Fatal(err)}
        for j,row:=range ledger.Files{if row.Path==typedIRManualMaintenancePath{ledger.Files[j].Bytes=int64(len(changedReport));ledger.Files[j].SHA256=typedIRManualDigest(changedReport)}}
        ledgerRaw,err=typedIRProjectEncodeOwnership(ledger);if err!=nil{t.Fatal(err)}
        for path,body:=range phases[1].files{
            if path==typedIRProjectOwnershipPath{body=ledgerRaw}
            if path==typedIRManualMaintenancePath{body=changedReport}
            leaf:=filepath.Join(retagged,filepath.FromSlash(path))
            if err=os.MkdirAll(filepath.Dir(leaf),0700);err!=nil{t.Fatal(err)}
            if err=os.WriteFile(leaf,body,0600);err!=nil{t.Fatal(err)}
        }
        if _,err=typedIRProjectReadPrevious(retagged);err!=nil{t.Fatalf("retagged prior no longer physically coherent: %v",err)}
        if r,err:=typedIRMaintenanceDecode(changedReport);err!=nil||r.Schema!="go2rust-manual-maintenance/v1"{t.Fatalf("retagged report did not reach actual prior schema guard: %v",err)}
        phase("prior-retagged",retagged,manual,"",2)
        // A new ordinary-local command with the same entry package
        // cannot adopt a promoted archive generation that has zero
        // remaining manual bodies. The schema itself remains distinct.
        localRoot:=filepath.Join(work,"ordinary-local-source")
        if err=os.Mkdir(localRoot,0700);err!=nil{t.Fatal(err)}
        if err=os.WriteFile(filepath.Join(localRoot,"go.mod"),[]byte("module example.test/command\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
        if err=os.WriteFile(filepath.Join(localRoot,"main.go"),[]byte("package main\nfunc main(){ println(1) }\n"),0600);err!=nil{t.Fatal(err)}
        localOut:=filepath.Join(work,"ordinary-local-output")
        rejection:=invoke("ordinary-downgrade",2,"translate","--backend","typed-ir","--source",localRoot,"--package",".",
            "--tests","omit","--postprocess","none","--manual-maintain","--manual-previous",promoted,"--out",localOut)
        if !strings.Contains(rejection.Detail,"previous archived maintenance requires the actual same archive command profile"){
            t.Fatalf("different actual archive to ordinary prior refusal: %+v",rejection)
        }
        if _,err=os.Lstat(localOut);!os.IsNotExist(err){t.Fatal("archive downgrade emitted local output")}
        // A module-input edit changes the exact source receipt even
        // when the same package graph happens to remain selected.
        if err=os.WriteFile(filepath.Join(app,"go.mod"),append(bytes.Clone(originalMod),'\n'),0600);err!=nil{t.Fatal(err)}
        phase("changed-archive-input",regen,manual,"",2)
        if err=os.WriteFile(filepath.Join(app,"go.mod"),originalMod,0600);err!=nil{t.Fatal(err)}
    }
    if actual,err:=os.ReadFile(handPath);err!=nil||!bytes.Equal(actual,originalHand){t.Fatal("user-owned archived adapter source changed")}
    for path,expected:=range map[string][]byte{archiveSourcePath:archiveBytes,filepath.Join(app,"go.mod"):originalMod,filepath.Join(app,"go.sum"):originalSum}{
        if actual,err:=os.ReadFile(path);err!=nil||!bytes.Equal(actual,expected){t.Fatalf("original archive/module bytes changed %s",path)}
    }
    return phases
}

func TestTypedIRArchivedManualMaintenanceV1(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires exact ordinary archived maintenance compiler")
    }
    archiveTestProfile(t)
    v:=archiveTestMaintenanceVariation()
    app:=archiveTestMakeFixture(t,v);work:=t.TempDir()
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    invoke:=func(label string,want int,args ...string)Reject{
        t.Helper();os.Args=append([]string{"go2rust"},args...)
        if want==0{
            if got:=Run();got!=want{t.Fatalf("%s actual result %d expected %d",label,got,want)}
            return Reject{}
        }
        log,err:=os.Create(filepath.Join(work,label+".stderr"));if err!=nil{t.Fatal(err)}
        oldStderr:=os.Stderr
        got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if err=log.Close();err!=nil{t.Fatal(err)}
        raw,err:=os.ReadFile(filepath.Join(work,label+".stderr"));if err!=nil{t.Fatal(err)}
        var rejection Reject
        if got!=want||json.Unmarshal(raw,&rejection)!=nil{t.Fatalf("%s actual result %d expected %d: %s",label,got,want,raw)}
        return rejection
    }
    archiveTestMaintenanceLifecycle(t,app,work,v,invoke,nil,true)
}
