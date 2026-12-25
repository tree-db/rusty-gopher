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

// Actual archive source custody, local hand inputs and maintenance/report
// contracts are shared with fresh ordinary mapping, not reimplemented.
type archiveMaintenanceMapPhase struct {
    label,dir string
    sourceMap *typedIRRustSourceMap
    files map[string][]byte
    report typedIRManualMaintenanceReport
}
const archiveMaintenanceBadHand="use super::{Arg0, Result0};\npub(super) fn invoke(_v: Arg0) -> Result0 { \"not an integer\" }\n"

func archiveTestMaintenanceMappedPhase(t *testing.T,label,dir string,v archiveTestVariation,hand string)archiveMaintenanceMapPhase{
    t.Helper()
    m,files,err:=typedIRReadRustSourceMap(dir)
    if err!=nil||m.Schema!=typedIRRustSourceMapMaintenanceSchema||m.Scope!="emitted"{t.Fatalf("different actual archived maintenance map: %v",err)}
    actual,err:=typedIRProjectReadPrevious(dir)
    if err!=nil||!typedIRRustCheckSame(actual,files){t.Fatalf("different complete archived mapped maintenance inventory: %v",err)}
    raw:=files[typedIRRustSourceMapPath]
    outer,err:=typedIRRustSourceMapMaintenanceOwnership(*m,raw)
    if err!=nil||!bytes.Equal(outer,files[typedIRProjectOwnershipPath]){t.Fatalf("different actual acyclic archived maintenance map envelope: %v",err)}
    var r typedIRManualMaintenanceReport
    if err=json.Unmarshal(files[typedIRManualMaintenancePath],&r);err!=nil||r.Schema!=typedIRArchivedMaintenanceSchema||r.EntryPackage!="example.test/command"{t.Fatalf("different actual archived maintenance report: %v",err)}
    roles:=map[string]int{}
    for _,f:=range m.Files{for _,row:=range f.Ranges{
        if row.DeclarationID!=archiveMaintenanceIdentity{continue}
        if row.GoFile!=archiveTestManualGoFile||row.GoSHA256!=typedIRManualDigest([]byte(v.base))||
            row.GoStart<0||row.GoEnd>len(v.base)||row.GoStart>=row.GoEnd||
            !strings.Contains(v.base[row.GoStart:row.GoEnd],"func Scale("){t.Fatal("different exact archived mapped original declaration")}
        roles[row.Ownership]++
        if row.Ownership==typedIRRustDiagnosticHandwrittenAdapter&&!bytes.Equal(files[f.Path],[]byte(hand)){t.Fatal("different hand snapshot bytes")}
    }}
    found:=false
    for _,d:=range r.Declarations{if d.ID==archiveMaintenanceIdentity{
        if found||d.GoFile!=archiveTestManualGoFile||d.GoSHA256!=typedIRManualDigest([]byte(v.base)){t.Fatal("different maintained original declaration")}
        found=true
        if hand!=""{
            if d.Ownership!="manual"||d.RustSHA256!=typedIRManualDigest([]byte(hand))||!bytes.Equal(files[d.SnapshotPath],[]byte(hand)){t.Fatal("different actual manual maintenance hand receipt")}
        }else if d.Ownership!="generated"{t.Fatal("candidate or promoted body retained manual ownership")}
    }}
    if !found{t.Fatal("missing actual maintained mapped archive declaration")}
    if hand!=""{
        if r.ManualBodies!=1||roles[typedIRRustDiagnosticHandwrittenAdapter]!=1||roles[typedIRRustDiagnosticGeneratedABIBridge]!=2||roles[typedIRRustDiagnosticGeneratedBody]!=0{t.Fatalf("different active map ownership: %v",roles)}
    }else if r.ManualBodies!=0||roles[typedIRRustDiagnosticGeneratedBody]!=1||len(roles)!=1{t.Fatalf("different generated map ownership: %v",roles)}
    return archiveMaintenanceMapPhase{label,dir,m,files,r}
}

func archiveTestMaintenanceMappedLifecycle(t *testing.T,app,work string,v archiveTestVariation,
    invoke func(label string,args ...string),observe func(archiveMaintenanceMapPhase),controls bool){
    t.Helper()
    spec:=archiveTestManualSpec(v)
    manual:=archiveTestManualWrite(t,app,spec)
    handPath:=filepath.Join(app,"owned","bridge.rs")
    cache:=os.Getenv("GOMODCACHE")
    donor:=filepath.Join(cache,"example.test/base@v1.0.0","same.go")
    read:=func(path string)[]byte{t.Helper();raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)};return raw}
    origin,mod,sum:=read(donor),read(filepath.Join(app,"go.mod")),read(filepath.Join(app,"go.sum"))
    if !bytes.Equal(origin,[]byte(v.base)){t.Fatal("different exact original archive bytes")}
    phase:=func(label,previous,manifest,candidate,hand string)archiveMaintenanceMapPhase{
        t.Helper();out:=filepath.Join(work,label)
        args:=[]string{"translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--manual-maintain","--rust-source-map","--out",out}
        if previous!=""{args=append(args,"--manual-previous",previous)}
        if manifest!=""{args=append(args,"--manual-adapters",manifest)}
        if candidate!=""{args=append(args,"--manual-candidate",candidate)}
        invoke(label,args...)
        p:=archiveTestMaintenanceMappedPhase(t,label,out,v,hand)
        if observe!=nil{observe(p)}
        return p
    }
    good:=phase("active","",manual,"",archiveTestManualHand)
    revised:=strings.Replace(v.main,"n+=2","n+=3",1)
    if revised==v.main{t.Fatal("missing original local caller revision")}
    if err:=os.WriteFile(filepath.Join(app,v.mainName()),[]byte(revised),0600);err!=nil{t.Fatal(err)}
    spec.Adapters[0].RustSHA256=typedIRManualDigest([]byte(archiveMaintenanceBadHand))
    manual=archiveTestManualWrite(t,app,spec)
    if err:=os.WriteFile(handPath,[]byte(archiveMaintenanceBadHand),0600);err!=nil{t.Fatal(err)}
    bad:=phase("regenerated",good.dir,manual,"",archiveMaintenanceBadHand)
    candidate:=phase("candidate",bad.dir,manual,archiveMaintenanceIdentity,"")
    promoted:=phase("promoted",bad.dir,"","","")
    if good.report.SourceSHA256==bad.report.SourceSHA256||bad.report.SourceSHA256!=candidate.report.SourceSHA256||bad.report.SourceSHA256!=promoted.report.SourceSHA256||
        candidate.report.CandidateID!=archiveMaintenanceIdentity||candidate.report.CandidateStatus!="compiler_generated_candidate_not_promoted"||
        candidate.report.CandidateOriginalRustSHA256!=typedIRManualDigest([]byte(archiveMaintenanceBadHand))||len(candidate.report.Promoted)!=0||
        promoted.report.CandidateID!=""||len(promoted.report.Promoted)!=1||promoted.report.Promoted[0]!=archiveMaintenanceIdentity{
        t.Fatal("different actual manual regeneration/candidate/explicit promotion transaction")
    }
    for _,p:=range []archiveMaintenanceMapPhase{good,bad,candidate,promoted}{
        _,files,err:=typedIRReadRustSourceMap(p.dir)
        if err!=nil||!typedIRRustCheckSame(files,p.files)||!bytes.Equal(p.files["go2rust-ordinary-archive-source.json"],good.files["go2rust-ordinary-archive-source.json"]){
            t.Fatalf("different prior mapped maintenance generation or archived source receipt: %s",p.label)
        }
    }
    if !bytes.Equal(read(handPath),[]byte(archiveMaintenanceBadHand))||!bytes.Equal(read(donor),origin)||
        !bytes.Equal(read(filepath.Join(app,"go.mod")),mod)||!bytes.Equal(read(filepath.Join(app,"go.sum")),sum){
        t.Fatal("archived maintenance map changed original user hand or archived source")
    }
    if controls{
        // Retag the maintained archive report while updating every inner
        // and outer physical digest, not just corrupting a checksum.
        counterfeit:=func(label,rel string,body []byte,want string){
            t.Helper()
            dir:=filepath.Join(work,label);if err:=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}
            m,err:=typedIRRustSourceMapDecode(promoted.files[typedIRRustSourceMapPath]);if err!=nil{t.Fatal(err)}
            changed:=false
            for j:=range m.Ownership.Files{row:=&m.Ownership.Files[j];if row.Path==rel{
                row.SHA256=typedIRManualDigest(body);row.Bytes=int64(len(body));changed=true
            }}
            if !changed{t.Fatal("missing counterfeit exact owned row")}
            mapRaw,err:=typedIRRustSourceMapEncode(m);if err!=nil{t.Fatal(err)}
            outer,err:=typedIRRustSourceMapMaintenanceOwnership(m,mapRaw);if err!=nil{t.Fatal(err)}
            for path,raw:=range promoted.files{
                switch path{case rel:raw=body;case typedIRRustSourceMapPath:raw=mapRaw;case typedIRProjectOwnershipPath:raw=outer}
                dst:=filepath.Join(dir,filepath.FromSlash(path));if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
                if err=os.WriteFile(dst,raw,0600);err!=nil{t.Fatal(err)}
            }
            if _,err:=typedIRProjectReadPrevious(dir);err!=nil{t.Fatalf("counterfeit not independently coherent: %v",err)}
            if _,_,err:=typedIRReadRustSourceMap(dir);err==nil||!strings.Contains(err.Error(),want){t.Fatalf("different coherent counterfeit archive maintenance map result: %s: %v",label,err)}
        }
        raw:=promoted.files[typedIRManualMaintenancePath]
        counterfeit("retagged-map",typedIRManualMaintenancePath,bytes.Replace(raw,[]byte(typedIRArchivedMaintenanceSchema),[]byte("go2rust-manual-maintenance/v1"),1),"different actual archived v1 maintenance source-map receipt profile")
        originRaw:=promoted.files["go2rust-ordinary-archive-source.json"]
        counterfeit("stale-origin-map","go2rust-ordinary-archive-source.json",bytes.Replace(originRaw,[]byte(typedIRManualDigest(origin)),[]byte(strings.Repeat("0",64)),1),"different archived maintenance source-map original counterpart")
        counterfeit("wrong-package-map","go2rust-ordinary-archive-source.json",bytes.Replace(originRaw,[]byte(`"Package": "example.test/base"`),[]byte(`"Package": "example.test/middle"`),1),"different archived maintenance source-map original counterpart")
        field:=[]byte(`"Schema": "go2rust-ordinary-archive-source/v1",`)
        duplicated:=append(append(append([]byte{},field...),'\n',' ',' '),field...)
        counterfeit("duplicate-key-map","go2rust-ordinary-archive-source.json",bytes.Replace(originRaw,field,duplicated,1),"different canonical archived maintenance source-map receipt")
    }
}

func TestTypedIRArchivedMaintenanceEmittedMap(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires exact ordinary archived maintenance compiler")}
    archiveTestProfile(t)
    v:=archiveTestMaintenanceVariation()
    app:=archiveTestMakeFixture(t,v);work:=t.TempDir()
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    invoke:=func(label string,args ...string){
        t.Helper();os.Args=append([]string{"go2rust"},args...)
        if got:=Run();got!=0{t.Fatalf("%s actual mapped archived maintenance result %d",label,got)}
    }
    archiveTestMaintenanceMappedLifecycle(t,app,work,v,invoke,nil,true)
}
