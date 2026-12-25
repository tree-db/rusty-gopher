package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Use the existing actual file-proxy archive fixture, not a hand-made
// IR registry. Both unsupported bodies are valid selected Go source;
// the cache and application are never executed or edited by diagnostics.
func TestTypedIRArchivedSourceBatchDiagnostics(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires the exact archive source qualification Go SDK")
    }
    archiveTestProfile(t)
    base:=strings.Replace(archiveTestBase,"func Report(stage string, value int){ fmt.Println(stage, value) }",
        "func discard(v int) {}\nfunc Report(stage string, value int){ go discard(value); fmt.Println(stage, value) }",1)
    main:=strings.Replace(archiveTestMain,"func main(){ middle.Run(n) }",
        "func localBad(v int) int { select { default: return v+1 } }\nfunc main(){ middle.Run(n); localBad(2) }",1)
    if base==archiveTestBase||main==archiveTestMain{t.Fatal("different original neutral archive fixture")}
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,main:main})
    outputs,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    out:=filepath.Join(outputs,"rust")
    report:=filepath.Join(outputs,"failures.json")
    cache:=os.Getenv("GOMODCACHE")
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(reportPath string)int{
        t.Helper()
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".",
            "--tests","omit","--postprocess","none","--diagnostics",reportPath,"--diagnostic-scope","selected","--out",out}
        return Run()
    }
    if code:=run(report);code!=2{t.Fatalf("different current archive diagnostic refusal %d",code)}
    raw,err:=os.ReadFile(report);if err!=nil{t.Fatal(err)}
    var batch typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&batch);err!=nil{t.Fatal(err)}
    if batch.ArchivedSourceInput==nil||len(batch.ArchivedSourceInput.Modules)!=2||
        batch.Summary["direct_failure"]!=2||len(batch.OverrideCandidates)!=0||batch.GlobalFailure!=nil{
        t.Fatalf("incomplete original archived source diagnostic inventory: %+v",batch)
    }
    expected:=map[string]string{
        "go.func/v1:example.test/base#Report":"@modules/example.test/base@v1.0.0/same.go",
        "go.func/v1:example.test/command#localBad":"same.go",
    }
    for _,row:=range batch.Functions{
        if row.ManualContract!=nil{t.Fatal("archive profile exposed unproved manual ABI authority")}
        if row.Status!="direct_failure"{continue}
        path,ok:=expected[row.ID]
        if !ok||row.GoFile!=path||row.Failure==nil||row.Failure.Path!=path{
            t.Fatalf("different actual archived failure owner: %+v",row)
        }
        delete(expected,row.ID)
    }
    if len(expected)!=0{t.Fatal("missing independently failed local or archived original body")}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("archive failure emitted a partial Rust project")}
    unsafe:=filepath.Join(cache,"must-not-exist-diagnostics.json")
    if code:=run(unsafe);code!=2{t.Fatalf("different archive report-path refusal %d",code)}
    if _,err=os.Lstat(unsafe);!os.IsNotExist(err){t.Fatal("diagnostic touched actual Go module cache")}
}
