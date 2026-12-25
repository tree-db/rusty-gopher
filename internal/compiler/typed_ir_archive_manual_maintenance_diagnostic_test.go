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

// The already authenticated archive-v1 lifecycle, its function-level
// hand selection, and optional emitted map remain independent from the
// failure-only pre-emit report. Actual source-valid failing bodies
// exercise the ordinary compiler; no original app or Rust is executed.
func TestTypedIRArchivedMaintenancePreemitDiagnostics(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires exact ordinary archived maintenance compiler")}
    archiveTestProfile(t)
    v:=archiveTestMaintenanceVariation()
    app:=archiveTestMakeFixture(t,v);work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    spec:=archiveTestManualSpec(v)
    manual:=archiveTestManualWrite(t,app,spec)
    hand:=filepath.Join(app,"owned","bridge.rs")
    cache:=os.Getenv("GOMODCACHE")
    donor:=filepath.Join(cache,"example.test/base@v1.0.0","same.go")
    read:=func(path string)[]byte{t.Helper();raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return raw}
    sourceOriginal,handOriginal,manifestOriginal,mod,sum:=read(donor),read(hand),read(manual),read(filepath.Join(app,"go.mod")),read(filepath.Join(app,"go.sum"))
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(label,previous,report,candidate string,want int)(string,Reject,[]byte){
        t.Helper();out:=filepath.Join(work,label)
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none",
            "--manual-maintain","--rust-source-map","--manual-adapters",manual,"--out",out}
        if previous!=""{args=append(args,"--manual-previous",previous)}
        if report!=""{args=append(args,"--diagnostics",report,"--diagnostic-scope","selected")}
        if candidate!=""{args=append(args,"--manual-candidate",candidate)}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,label+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr
        got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw:=read(filepath.Join(work,label+".stderr"))
        if got!=want{t.Fatalf("%s actual result %d expected %d: %s",label,got,want,raw)}
        var rejection Reject
        if want!=0{
            if json.Unmarshal(raw,&rejection)!=nil{t.Fatalf("different normal original failure: %s",raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("pre-emit failure produced partial archive maintenance output")}
        }
        return out,rejection,raw
    }
    successReport:=filepath.Join(work,"success.json")
    prior,_,_:=run("active","",successReport,"",0)
    if _,err=os.Lstat(successReport);!os.IsNotExist(err){t.Fatal("successful archive maintenance produced a failure report")}
    m,priorFiles,err:=typedIRReadRustSourceMap(prior)
    if err!=nil||m.Schema!=typedIRRustSourceMapMaintenanceSchema{t.Fatalf("different prior mapped archive ownership: %v",err)}
    priorReport:=priorFiles[typedIRManualMaintenancePath]
    var active typedIRManualMaintenanceReport
    if err=json.Unmarshal(priorReport,&active);err!=nil||active.Schema!=typedIRArchivedMaintenanceSchema||active.ManualBodies!=1{
        t.Fatal("missing actual active prior hand body")
    }
    // Same original archive donor and hand manifest; only the local
    // caller source is changed. Two separate actual unsupported builtin
    // goroutine invocation bodies have ordinary checked declarations.
    caller:=strings.Replace(v.main,"middle.Run(middle.Scale(n))","middle.Run(middle.Scale(firstBad(n))); secondBad(2)",1)
    if caller==v.main{t.Fatal("missing exact caller revision")}
    caller+="\nfunc firstBad(v int) int { go println(v); return v }\nfunc secondBad(v int) int { go println(); return v+1 }\n"
    if err=os.WriteFile(filepath.Join(app,v.mainName()),[]byte(caller),0600);err!=nil{t.Fatal(err)}
    _,normal,normalRaw:=run("ordinary-failure",prior,"","",2)
    report:=filepath.Join(work,"batch.json")
    _,failure,raw:=run("batched-failure",prior,report,"",2)
    if failure!=normal||!bytes.Equal(raw,normalRaw)||normal.Code!="typed-ir-unsupported"{t.Fatal("diagnostic changed the actual ordinary archive maintenance refusal")}
    var batch typedIRDiagnosticReport
    if err=json.Unmarshal(read(report),&batch);err!=nil||batch.NormalFailure!=normal||batch.GlobalFailure!=nil||
        batch.Stage!="lower"||batch.GraphState!="known_graph"||batch.ArchivedSourceInput==nil||
        batch.Summary["direct_failure"]!=2||batch.Summary["manual_selected"]!=1||len(batch.OverrideCandidates)!=0{
        t.Fatalf("different actual archive maintenance batch: %v %+v",err,batch)
    }
    expected:=map[string]string{"firstBad":"go println(v)","secondBad":"go println()"}
    found:=map[string]bool{};manualOwner:=false
    for _,row:=range batch.Functions{
        if row.ManualContract!=nil{t.Fatal("archive maintenance diagnostics advertised a new manual ABI")}
        if row.ID==archiveMaintenanceIdentity{
            if row.Status!="manual_selected"||row.Failure!=nil{t.Fatal("active archived hand body probed as generated")}
            manualOwner=true
        }
        if row.Status!="direct_failure"{continue}
        text,ok:=expected[row.Function];f:=row.Failure
        if !ok||found[row.Function]||f==nil||f.Stage!="lower"||f.Reject.Detail!=normal.Detail||row.GoFile!=v.mainName()||
            f.Span.Start<0||f.Span.End<=f.Span.Start||f.Span.End>len(caller)||caller[f.Span.Start:f.Span.End]!=text{
            t.Fatalf("different exact independent failed local caller body: %+v",row)
        }
        found[row.Function]=true
    }
    if !manualOwner||len(found)!=len(expected){t.Fatal("incomplete actual archive-maintenance independent failures")}
    // An unsafe report is refused before any file is written. A safe
    // report of actual missing prior setup is global, not invented rows.
    forbiddenPrior:=filepath.Join(prior,"forbidden.json")
    _,r,_:=run("unsafe-prior",prior,forbiddenPrior,"",2)
    if r.Code!="typed-ir-diagnostics"||!strings.Contains(r.Detail,"outside previous managed generation"){t.Fatalf("different previous report custody refusal: %+v",r)}
    if _,err=os.Lstat(forbiddenPrior);!os.IsNotExist(err){t.Fatal("report written into prior generation")}
    forbiddenCache:=filepath.Join(cache,"forbidden-diagnostic.json")
    _,r,_=run("unsafe-cache",prior,forbiddenCache,"",2)
    if !strings.Contains(r.Detail,"outside the actual module cache"){t.Fatalf("different actual cache report custody refusal: %+v",r)}
    if _,err=os.Lstat(forbiddenCache);!os.IsNotExist(err){t.Fatal("report written into actual archive cache")}
    candidateReport:=filepath.Join(work,"candidate-refusal.json")
    _,r,_=run("unsafe-candidate",prior,candidateReport,archiveMaintenanceIdentity,2)
    if r.Code!="typed-ir-diagnostics"{t.Fatalf("different candidate diagnostic scope refusal: %+v",r)}
    if _,err=os.Lstat(candidateReport);!os.IsNotExist(err){t.Fatal("candidate diagnostic scope unexpectedly wrote report")}
    missingReport:=filepath.Join(work,"missing-prior.json")
    _,r,_=run("missing-prior",filepath.Join(work,"missing"),missingReport,"",2)
    var missing typedIRDiagnosticReport
    if err=json.Unmarshal(read(missingReport),&missing);err!=nil||r.Code!="typed-ir-manual-maintenance"||missing.NormalFailure!=r||
        missing.GlobalFailure==nil||*missing.GlobalFailure!=r||len(missing.Functions)!=0||len(missing.OverrideCandidates)!=0{
        t.Fatalf("missing prior fabricated checked archive maintenance body rows: %v %+v",err,missing)
    }
    _,current,err:=typedIRReadRustSourceMap(prior)
    if err!=nil||!typedIRRustCheckSame(current,priorFiles)||!bytes.Equal(sourceOriginal,read(donor))||
        !bytes.Equal(handOriginal,read(hand))||!bytes.Equal(manifestOriginal,read(manual))||
        !bytes.Equal(mod,read(filepath.Join(app,"go.mod")))||!bytes.Equal(sum,read(filepath.Join(app,"go.sum")))||
        !bytes.Equal([]byte(caller),read(filepath.Join(app,v.mainName()))){
        t.Fatal("archive maintenance diagnostics changed prior, source, cache, or user hand ownership")
    }
}
