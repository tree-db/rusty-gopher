package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

func TestTypedIRMaintenancePreemitBatchDiagnostics(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    outputs,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    const pkg="arbitrary/maintenance-map"
    const score="package main\nfunc score(v int) int { return v+2 }\n"
    const hand="use super::{Arg0, Result0};\npub(super) fn invoke(v: Arg0) -> Result0 { v.wrapping_add(2) }\n"
    write:=func(rel,body string){
        t.Helper()
        path:=filepath.Join(root,rel)
        if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    write("go.mod","module "+pkg+"\n\ngo 1.26.0\n")
    write("score.go",score)
    const initialMain="package main\nfunc main(){ println(score(4)) }\n"
    write("main.go",initialMain)
    write("owned/bridge.rs",hand)
    m:=typedIRManualManifest{Schema:"go2rust-manual-adapters/v1",Adapters:[]typedIRManualEntry{{
        Package:pkg,GoFile:"score.go",GoSHA256:typedIRManualDigest([]byte(score)),Function:"score",
        RustFile:"bridge.rs",RustSHA256:typedIRManualDigest([]byte(hand)),Args:[]typedIRManualArgMode{typedIRManualValueArg},
    }}}
    manifest,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
    write("owned/manual.json",string(manifest))
    manual:=filepath.Join(root,"owned","manual.json")
    prior:=filepath.Join(outputs,"prior")
    original:=typedIRMaintenanceMapTestGenerate(t,root,prior,"",manual,"",true)
    out:=filepath.Join(outputs,"next")
    reportPath:=filepath.Join(outputs,"diagnostics.json")
    opts:=typedIRMaintenanceOptions{Enabled:true,Previous:prior}
    // Refuse a report path in prior before any failure defer or write.
    unsafeReport:=filepath.Join(prior,"must-not-exist.json")
    unsafe,err:=prepareTypedIRDiagnostics(root,out,typedIRDiagnosticOptions{Path:unsafeReport,Scope:"selected"})
    if err!=nil{t.Fatal(err)}
    if err=unsafe.prepareMaintenance(opts,out);err==nil{t.Fatal("diagnostics accepted report inside prior managed generation")}
    if _,err=os.Lstat(unsafeReport);!os.IsNotExist(err){t.Fatal("unsafe report path changed")}
    // Real source changes introduce two independent unsupported bodies;
    // the preserved manual function remains in its separate source file.
    const revisedMain=`package main
func discard(v int) {}
func first(v int) int { go discard(v); return v }
func second(v int) int { select { default: return v+1 } }
func main(){ println(first(score(4))+second(5)) }
`
    write("main.go",revisedMain)
    diag,err:=prepareTypedIRDiagnostics(root,out,typedIRDiagnosticOptions{Path:reportPath,Scope:"selected"})
    if err!=nil{t.Fatal(err)}
    if err=diag.prepareMaintenance(opts,out);err!=nil{t.Fatal(err)}
    p:=typedIRMaintenanceMapProgram(t,root)
    diag.program=p;diag.stage="manual"
    modules,err:=typedIRCaptureMaintenanceModules(root);if err!=nil{t.Fatal(err)}
    tx,err:=prepareTypedIRManualMaintenance(p,opts,diag.out,&modules);if err!=nil{t.Fatal(err)}
    if err=prepareTypedIRManualInput(p,manual);err!=nil{t.Fatal(err)}
    if err=tx.attach();err!=nil{t.Fatal(err)}
    // A stale or expanded current manifest cannot acquire diagnostic v1
    // authority even with the same previous active v1 report.
    noProgram:=*diag;noProgram.program=nil
    noTxProgram:=*tx;noTxProgram.p=nil
    if err=noProgram.bindMaintenance(&noTxProgram);err==nil{t.Fatal("accepted missing checked maintenance program")}
    altered:=*tx
    altered.manualSHA=typedIRManualDigest([]byte("different current manual input"))
    if err=diag.bindMaintenance(&altered);err==nil{t.Fatal("accepted mismatched current original manifest")}
    badProgram:=*p
    badPlan:=*tx.original
    badProgram.manualPlan=&badPlan
    badPlan.program=&badProgram
    other:=m;other.Schema="go2rust-manual-adapters/v2"
    badPlan.manifest,err=json.Marshal(other);if err!=nil{t.Fatal(err)}
    altered=*tx;altered.p=&badProgram;altered.original=&badPlan;altered.manualSHA=typedIRManualDigest(badPlan.manifest)
    badDiagnostic:=*diag;badDiagnostic.program=&badProgram
    if err=badDiagnostic.bindMaintenance(&altered);err==nil{t.Fatal("accepted later maintenance manifest as v1")}
    if err=diag.bindMaintenance(tx);err!=nil{t.Fatal(err)}
    diag.manualReady=true
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    diag.graphReady(b);diag.stage="lower"
    // Same actual lowerer and failure defer used by the translate path.
    var originalFailure Reject
    func(){
        defer func(){
            x:=recover();var ok bool
            originalFailure,ok=x.(Reject);if !ok{t.Fatalf("ordinary failure changed to %T: %v",x,x)}
        }()
        defer diag.finishFailure()
        if err:=lowerTypedIRInstances(p,b);err!=nil{typedIRReport(p,err)}
        t.Fatal("unexpected success")
    }()
    raw,err:=os.ReadFile(reportPath);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&report);err!=nil{t.Fatal(err)}
    if report.NormalFailure!=originalFailure||report.Summary["direct_failure"]!=2||
        report.Summary["manual_selected"]!=1||report.GlobalFailure!=nil{
        t.Fatalf("different original failure or incomplete batch: %+v",report)
    }
    failed:=map[string]bool{}
    for _,row:=range report.Functions{
        if row.Status=="direct_failure"{failed[row.Function]=true}
        if row.Function=="score"&&row.Status!="manual_selected"{t.Fatal("handwritten owner was probed as a generated body")}
    }
    if !failed["first"]||!failed["second"]{t.Fatal("missing independent failed functions")}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("failed translation created output")}

    // Exercise the real public CLI failure path on the supported pinned
    // Go runtime, not merely the report transaction in isolation. The
    // exact same source and hand files are never executed.
    if runtime.Version()=="go1.26.3"&&runtime.GOOS=="linux"&&runtime.GOARCH=="amd64"{
        for k,v:=range map[string]string{
            "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOOS":"linux","GOARCH":"amd64",
            "GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GODEBUG":"",
            "GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off",
            "GOVCS":"*:off","GOTELEMETRY":"off",
        }{t.Setenv(k,v)}
        t.Setenv("PATH",filepath.Join(runtime.GOROOT(),"bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
        cliReport:=filepath.Join(outputs,"cli-diagnostics.json")
        cliOut:=filepath.Join(outputs,"cli-next")
        oldArgs:=os.Args
        defer func(){os.Args=oldArgs}()
        // Construct the CLI prior through the actual source loader, not
        // the source-only helper above. Its effective Go file language
        // version must come from the same real driver as regeneration.
        cliPrior:=filepath.Join(outputs,"cli-prior")
        successReport:=filepath.Join(outputs,"must-not-exist-success.json")
        write("main.go",initialMain)
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",root,"--package",".",
            "--tests","omit","--postprocess","none","--manual-maintain","--manual-adapters",manual,
            "--diagnostics",successReport,"--diagnostic-scope","selected","--out",cliPrior}
        if code:=Run();code!=0{t.Fatalf("could not create actual CLI prior: %d",code)}
        if _,err=os.Lstat(successReport);!os.IsNotExist(err){t.Fatal("successful CLI emitted a failure report")}
        actualPrior,err:=typedIRProjectReadPrevious(cliPrior);if err!=nil{t.Fatal(err)}
        write("main.go",revisedMain)
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",root,"--package",".",
            "--tests","omit","--postprocess","none","--manual-maintain","--manual-previous",cliPrior,
            "--manual-adapters",manual,"--diagnostics",cliReport,"--diagnostic-scope","selected","--out",cliOut}
        if code:=Run();code!=2{t.Fatalf("different real CLI refusal status %d",code)}
        cliRaw,err:=os.ReadFile(cliReport);if err!=nil{t.Fatal(err)}
        var cli typedIRDiagnosticReport
        if err=json.Unmarshal(cliRaw,&cli);err!=nil{t.Fatal(err)}
        if cli.Summary["direct_failure"]!=2||cli.Summary["manual_selected"]!=1||
            cli.NormalFailure!=originalFailure||cli.GlobalFailure!=nil{
            t.Fatalf("CLI lost independent maintenance failure inventory: %+v",cli)
        }
        if _,err=os.Lstat(cliOut);!os.IsNotExist(err){t.Fatal("CLI created partial output")}
        keptPrior,err:=typedIRProjectReadPrevious(cliPrior);if err!=nil||!typedIRRustCheckSame(keptPrior,actualPrior){t.Fatal("real CLI prior changed")}
        missing:=filepath.Join(outputs,"missing-prior")
        missingReport:=filepath.Join(outputs,"missing-diagnostics.json")
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",root,"--package",".",
            "--tests","omit","--postprocess","none","--manual-maintain","--manual-previous",missing,
            "--manual-adapters",manual,"--diagnostics",missingReport,"--diagnostic-scope","selected","--out",cliOut}
        if code:=Run();code!=2{t.Fatalf("different missing prior maintenance refusal %d",code)}
        missingRaw,err:=os.ReadFile(missingReport);if err!=nil{t.Fatal(err)}
        var missingBatch typedIRDiagnosticReport
        if err=json.Unmarshal(missingRaw,&missingBatch);err!=nil{t.Fatal(err)}
        if missingBatch.NormalFailure.Code!="typed-ir-manual-maintenance"||missingBatch.GlobalFailure==nil||
            len(missingBatch.Functions)!=0||len(missingBatch.OverrideCandidates)!=0{
            t.Fatalf("maintenance setup refusal invented checked bodies: %+v",missingBatch)
        }
    }
    exact,err:=typedIRProjectReadPrevious(prior);if err!=nil||!typedIRRustCheckSame(exact,original.files){t.Fatal("previous output changed")}
    got,err:=os.ReadFile(filepath.Join(root,"owned","bridge.rs"));if err!=nil||!bytes.Equal(got,[]byte(hand)){t.Fatal("user-owned Rust changed")}
    // Editing a previously owned file makes checked claims unavailable;
    // neither diagnostics nor maintenance may silently fix or replace it.
    marker:=filepath.Join(prior,typedIRProjectOwnershipPath)
    if err=os.WriteFile(marker,[]byte("edited"),0600);err!=nil{t.Fatal(err)}
    if err=diag.snapshot();err==nil{t.Fatal("accepted stale previous maintenance inventory")}
    if err=os.WriteFile(marker,original.files[typedIRProjectOwnershipPath],0600);err!=nil{t.Fatal(err)}
}
