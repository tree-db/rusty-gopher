package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveAdmissionCensusOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseMembers:[]archiveTestMember{
        {"census_extra.go","package base\nimport \"unsafe\"\nfunc CensusObserve(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }\n"},
    }})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(name string,expanded,compact bool)(Reject,typedIRDiagnosticReport,[]byte){
        t.Helper()
        out,report:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,"--diagnostics",report,"--diagnostic-scope","selected"}
        if expanded{args=append(args,"--archive-source-module-limit","24")}
        if compact{args=append(args,"--archive-admission-census-only")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("source-only diagnostic emitted a project")}
        if compact&&!expanded{
            if !strings.Contains(reject.Detail,"requires explicit archive-source-module-limit"){t.Fatalf("compact default was not refused: %+v",reject)}
            if _,e=os.Lstat(report);!os.IsNotExist(e){t.Fatal("invalid compact profile created a report")}
            return reject,typedIRDiagnosticReport{},nil
        }
        reportRaw,e:=os.ReadFile(report);if e!=nil{t.Fatal(e)}
        var parsed typedIRDiagnosticReport
        if e=json.Unmarshal(reportRaw,&parsed);e!=nil{t.Fatal(e)}
        if parsed.NormalFailure!=reject||parsed.Stage!="source"||parsed.GraphState!="not_built"||
            len(parsed.Functions)!=0||len(parsed.OverrideCandidates)!=0||parsed.ArchiveAdmission==nil||
            !parsed.ArchiveAdmission.Complete||parsed.ArchiveAdmission.TypecheckStarted||
            parsed.ArchiveAdmission.DiagnosticCheckedSource==nil{
            t.Fatalf("different actual source-only receipt: %+v",parsed)
        }
        return reject,parsed,reportRaw
    }
    run("invalid-default",false,true)
    ordinary,defaultReport,defaultRaw:=run("default",false,false)
    full,fullReport,fullRaw:=run("full",true,false)
    compact,compactReport,compactRaw:=run("compact",true,true)
    a,b,c:=defaultReport.ArchiveAdmission,fullReport.ArchiveAdmission,compactReport.ArchiveAdmission
    if ordinary!=full||full!=compact||!strings.Contains(compact.Detail,"census_extra.go"){
        t.Fatalf("compact reporting changed actual normal refusal: %+v %+v %+v",ordinary,full,compact)
    }
    for _,r:=range []*typedIRArchiveAdmissionReport{a,b}{
        checked:=r.DiagnosticCheckedSource
        if r.DiagnosticCensusOnly||checked.CensusOnly||!checked.Complete||checked.TypecheckedPackages!=3||
            checked.CheckedDeclarations==0||checked.SourceCalls==nil||checked.SourceReferences==nil||checked.StartupRoots==nil{
            t.Fatal("full/default checked-source census or graphs missing")
        }
    }
    if !c.DiagnosticCensusOnly||!c.DiagnosticCheckedSource.CensusOnly||!c.DiagnosticCheckedSource.Complete||
        c.DiagnosticCheckedSource.SourceCalls!=nil||c.DiagnosticCheckedSource.SourceReferences!=nil||c.DiagnosticCheckedSource.StartupRoots!=nil||
        c.ArchiveModuleLimit!=24||b.ArchiveModuleLimit!=24||a.ArchiveModuleLimit!=0{
        t.Fatal("compact receipt failed exact opt-in or omitted-graph contract")
    }
    if bytes.Contains(defaultRaw,[]byte("\"census_only\""))||bytes.Contains(defaultRaw,[]byte("\"diagnostic_census_only\""))||
        !bytes.Contains(compactRaw,[]byte("\"diagnostic_census_only\": true"))||len(compactRaw)>=len(fullRaw){
        t.Fatal("default receipt bytes or compact report distinction changed")
    }
    // The entire actual selected admission and checked declaration roster
    // must be identical to the full expanded receipt after removing exactly
    // the optional presentation graphs and the explicit compact marker.
    fullChecked:=*b.DiagnosticCheckedSource
    fullChecked.CensusOnly=true
    fullChecked.SourceCalls=nil;fullChecked.SourceReferences=nil;fullChecked.StartupRoots=nil
    fullAdmission:=*b
    fullAdmission.DiagnosticCensusOnly=true
    fullAdmission.DiagnosticCheckedSource=&fullChecked
    if !reflect.DeepEqual(fullAdmission,*c){t.Fatal("compact receipt changed selected pins, status or checked declaration census")}
    if !strings.Contains(strings.Join(compactReport.Limits,"\n"),"omits optional independent checked-source calls, references and startup roots"){
        t.Fatal("compact receipt did not disclose omitted graph limits")
    }
    found:=false
    for _,owner:=range c.DiagnosticCheckedSource.Packages{
        for _,d:=range owner.Declarations{
            if d.ID=="go.func/v1:example.test/base#CensusObserve"{
                if found||owner.Status!="source_typechecked"||d.Status!="source_checked_unprobed"||d.DeclarationSHA256==""{t.Fatal("different exact original checked declaration")}
                found=true
            }
        }
    }
    if !found{t.Fatal("compact receipt lost actual independently checked original declaration")}
}
