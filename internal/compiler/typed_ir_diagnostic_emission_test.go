package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Actual checked Go command with two independently reached pointer-method
// render failures. Go lowering/verification succeeds; the real Rust
// body renderer refuses printing each zero-size pointee pointer (nonzero-size
// pointer support is a separate feature). No Go/Rust app is run.
func TestTypedIRBatchRustEmissionFailures(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires pinned ordinary Go compiler")
    }
    for k,v:=range map[string]string{
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
        "CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
        "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOTELEMETRY":"off",
    }{t.Setenv(k,v)}
    t.Setenv("PATH",filepath.Join(runtime.GOROOT(),"bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    output,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    const module="example.invalid/render-failures"
    const source=`package main
type Token struct{}
func (p *Token) first(){ println("first", p) }
func (p *Token) second(){ println("second", p) }
func plain(v int){ println(v) }
func main(){ var p *Token; p.first(); p.second(); plain(1) }
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module "+module+"\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    makeArgs:=func(out string)[]string{return []string{"go2rust","translate","--backend","typed-ir","--source",root,
        "--package",".","--tests","omit","--postprocess","none","--out",out}}
    normalOut:=filepath.Join(output,"normal")
    normalLog:=filepath.Join(output,"normal.stderr")
    log,err:=os.Create(normalLog);if err!=nil{t.Fatal(err)}
    // Capture the real normal compiler error for exact comparison.
    oldStderr:=os.Stderr
    var status int
    func(){
        os.Stderr=log
        defer func(){os.Stderr=oldStderr}()
        os.Args=makeArgs(normalOut)
        status=Run()
    }()
    if err=log.Close();err!=nil{t.Fatal(err)}
    if status!=2{t.Fatalf("normal translation returned %d",status)}
    normalRaw,err:=os.ReadFile(normalLog);if err!=nil{t.Fatal(err)}
    var normal Reject
    if err=json.Unmarshal(normalRaw,&normal);err!=nil||
        normal.Code!="typed-ir-unsupported"||normal.Path!="main.go"||
        !strings.Contains(normal.Detail,"scalar print formatting not yet lowered"){
        t.Fatalf("different actual ordinary rendering refusal: %v %s",err,normalRaw)
    }
    batchOut:=filepath.Join(output,"batch")
    reportPath:=filepath.Join(output,"failures.json")
    os.Args=append(makeArgs(batchOut),"--diagnostics",reportPath,"--diagnostic-scope","reachable")
    if status=Run();status!=2{t.Fatalf("batch translation changed normal exit status: %d",status)}
    reportRaw,err:=os.ReadFile(reportPath);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(reportRaw,&report);err!=nil{t.Fatal(err)}
    if report.Status!="failed"||report.Stage!="emit"||report.NormalFailure!=normal||
        report.GlobalFailure!=nil||report.Emission==nil||report.Emission.Status!="complete"||
        report.Emission.Original==nil||report.Emission.Original.Failure==nil||
        report.Emission.Original.Failure.Reject!=normal||report.Emission.Unmapped!=0{
        t.Fatalf("actual emitter batch did not account for original normal failure: %+v",report)
    }
    expected:=map[string]bool{"go.method/v1:"+module+"#Token.first":true,
        "go.method/v1:"+module+"#Token.second":true}
    plainChecked:=false
    for _,body:=range report.Emission.Bodies{
        if body.Status=="body_render_checked"&&body.Instance.DeclarationID=="go.func/v1:"+module+"#plain"{plainChecked=true}
        if body.Status!="direct_emit_failure"{continue}
        if !expected[body.Instance.DeclarationID]||body.Instance.Closure!=0||body.Failure==nil||
            body.Failure.Stage!="emit"||body.Failure.Path!="main.go"||
            body.Failure.FrameSpan!=body.Instance.Span||
            !strings.Contains(body.Failure.Detail,"scalar print formatting not yet lowered"){
            t.Fatalf("different actual emitter refusal owner: %+v",body)
        }
        delete(expected,body.Instance.DeclarationID)
    }
    if len(expected)!=0||!plainChecked||report.Emission.Attempted!=len(report.Emission.Bodies)||
        len(report.OverrideCandidates)!=0{
        t.Fatalf("incomplete actual emitter batch or invented manual authority: %+v",report.Emission)
    }
    for _,out:=range []string{normalOut,batchOut}{
        if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("failed translation created partial crate")}
    }
    if raw,err:=os.ReadFile(filepath.Join(root,"main.go"));err!=nil||string(raw)!=source{
        t.Fatal("renderer diagnostics modified original source")
    }
}


// A successful checked nominal-slice function must not become a spurious
// additional renderer refusal solely because the ordinary whole-program
// render later fails in a different function. Both compiler paths remain
// source/renderer-only; neither runs the Go program nor builds Rust.
func TestTypedIRBatchRecursiveSliceEmissionProfile(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires pinned ordinary Go compiler")
    }
    for k,v:=range map[string]string{
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
        "CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
        "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOTELEMETRY":"off",
    }{t.Setenv(k,v)}
    t.Setenv("PATH",filepath.Join(runtime.GOROOT(),"bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    output,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    const module="example.invalid/recursive-render-profile"
    const source=`package main
type T []T
func good(t T)int{return len(t)}
func broken(){var values []string;println(values)}
func main(){t:=make(T,1);println(good(t));broken()}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module "+module+"\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    makeArgs:=func(out string)[]string{return []string{"go2rust","translate","--backend","typed-ir","--source",root,
        "--package",".","--tests","omit","--postprocess","none","--out",out}}
    normalOut,batchOut:=filepath.Join(output,"normal"),filepath.Join(output,"batch")
    normalLog:=filepath.Join(output,"normal.stderr")
    log,err:=os.Create(normalLog);if err!=nil{t.Fatal(err)}
    oldStderr:=os.Stderr
    var status int
    func(){
        os.Stderr=log;defer func(){os.Stderr=oldStderr}()
        os.Args=makeArgs(normalOut)
        status=Run()
    }()
    if err=log.Close();err!=nil{t.Fatal(err)}
    if status!=2{t.Fatalf("normal translation returned %d",status)}
    normalRaw,err:=os.ReadFile(normalLog);if err!=nil{t.Fatal(err)}
    var normal Reject
    if err=json.Unmarshal(normalRaw,&normal);err!=nil||normal.Code!="typed-ir-unsupported"||
        normal.Path!="main.go"||normal.Detail!="scalar print formatting not yet lowered for []string"{
        t.Fatalf("different actual unrelated renderer refusal: %v %s",err,normalRaw)
    }
    reportPath:=filepath.Join(output,"failures.json")
    os.Args=append(makeArgs(batchOut),"--diagnostics",reportPath,"--diagnostic-scope","reachable")
    if status=Run();status!=2{t.Fatalf("batch translation changed normal exit status: %d",status)}
    reportRaw,err:=os.ReadFile(reportPath);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(reportRaw,&report);err!=nil{t.Fatal(err)}
    if report.Status!="failed"||report.Stage!="emit"||report.NormalFailure!=normal||report.GlobalFailure!=nil||
        report.Emission==nil||report.Emission.Status!="complete"||report.Emission.Original==nil||
        report.Emission.Original.Failure==nil||report.Emission.Original.Failure.Reject!=normal||
        report.Emission.Original.Instance.DeclarationID!="go.func/v1:"+module+"#broken"||
        report.Emission.Unmapped!=0||report.Emission.Attempted!=len(report.Emission.Bodies)||len(report.OverrideCandidates)!=0{
        t.Fatalf("actual original refusal or plain recursive probe evidence changed: %+v",report)
    }
    good,main,broken:=0,0,0
    for _,body:=range report.Emission.Bodies{
        switch body.Instance.DeclarationID{
        case "go.func/v1:"+module+"#good":
            if body.Status!="body_render_checked"||body.Failure!=nil||body.Detail!=""{t.Fatalf("recursive function became a spurious refusal: %+v",body)}
            good++
        case "go.func/v1:"+module+"#main":
            if body.Status!="body_render_checked"||body.Failure!=nil||body.Detail!=""{t.Fatalf("recursive caller became a spurious refusal: %+v",body)}
            main++
        case "go.func/v1:"+module+"#broken":
            if body.Status!="direct_emit_failure"||body.Failure==nil||body.Failure.Reject!=normal{t.Fatalf("actual broken body lost its refusal: %+v",body)}
            broken++
        default:
            if body.Status=="direct_emit_failure"{t.Fatalf("unexpected extra direct refusal: %+v",body)}
        }
    }
    if good!=1||main!=1||broken!=1{t.Fatalf("different checked body census: good=%d main=%d broken=%d",good,main,broken)}
    for _,out:=range []string{normalOut,batchOut}{
        if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("failed translation created partial crate")}
    }
    if raw,err:=os.ReadFile(filepath.Join(root,"main.go"));err!=nil||string(raw)!=source{
        t.Fatal("renderer diagnostics modified original source")
    }
}


// A successful checked complex-scalar function must not become a spurious
// additional renderer refusal solely because the ordinary whole-program
// render later fails in a different function. Both compiler paths remain
// source/renderer-only; neither runs the Go program nor builds Rust.
func TestTypedIRBatchComplexScalarEmissionProfile(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires pinned ordinary Go compiler")
    }
    for k,v:=range map[string]string{
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
        "CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
        "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOTELEMETRY":"off",
    }{t.Setenv(k,v)}
    t.Setenv("PATH",filepath.Join(runtime.GOROOT(),"bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    output,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    const module="example.invalid/complex-render-profile"
    const source=`package main
func good(x complex128)complex128{return x+(1+2i)}
func broken(){var values []string;println(values)}
func main(){x:=complex(2.0,3.0);println(good(x));broken()}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module "+module+"\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    makeArgs:=func(out string)[]string{return []string{"go2rust","translate","--backend","typed-ir","--source",root,
        "--package",".","--tests","omit","--postprocess","none","--out",out}}
    normalOut,batchOut:=filepath.Join(output,"normal"),filepath.Join(output,"batch")
    normalLog:=filepath.Join(output,"normal.stderr")
    log,err:=os.Create(normalLog);if err!=nil{t.Fatal(err)}
    oldStderr:=os.Stderr
    var status int
    func(){
        os.Stderr=log;defer func(){os.Stderr=oldStderr}()
        os.Args=makeArgs(normalOut)
        status=Run()
    }()
    if err=log.Close();err!=nil{t.Fatal(err)}
    if status!=2{t.Fatalf("normal translation returned %d",status)}
    normalRaw,err:=os.ReadFile(normalLog);if err!=nil{t.Fatal(err)}
    var normal Reject
    if err=json.Unmarshal(normalRaw,&normal);err!=nil||normal.Code!="typed-ir-unsupported"||
        normal.Path!="main.go"||normal.Detail!="scalar print formatting not yet lowered for []string"{
        t.Fatalf("different actual unrelated renderer refusal: %v %s",err,normalRaw)
    }
    reportPath:=filepath.Join(output,"failures.json")
    os.Args=append(makeArgs(batchOut),"--diagnostics",reportPath,"--diagnostic-scope","reachable")
    if status=Run();status!=2{t.Fatalf("batch translation changed normal exit status: %d",status)}
    reportRaw,err:=os.ReadFile(reportPath);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(reportRaw,&report);err!=nil{t.Fatal(err)}
    if report.Status!="failed"||report.Stage!="emit"||report.NormalFailure!=normal||report.GlobalFailure!=nil||
        report.Emission==nil||report.Emission.Status!="complete"||report.Emission.Original==nil||
        report.Emission.Original.Failure==nil||report.Emission.Original.Failure.Reject!=normal||
        report.Emission.Original.Instance.DeclarationID!="go.func/v1:"+module+"#broken"||
        report.Emission.Unmapped!=0||report.Emission.Attempted!=len(report.Emission.Bodies)||len(report.OverrideCandidates)!=0{
        t.Fatalf("actual original refusal or plain complex scalar probe evidence changed: %+v",report)
    }
    good,main,broken:=0,0,0
    for _,body:=range report.Emission.Bodies{
        switch body.Instance.DeclarationID{
        case "go.func/v1:"+module+"#good":
            if body.Status!="body_render_checked"||body.Failure!=nil||body.Detail!=""{t.Fatalf("complex function became a spurious refusal: %+v",body)}
            good++
        case "go.func/v1:"+module+"#main":
            if body.Status!="body_render_checked"||body.Failure!=nil||body.Detail!=""{t.Fatalf("complex caller became a spurious refusal: %+v",body)}
            main++
        case "go.func/v1:"+module+"#broken":
            if body.Status!="direct_emit_failure"||body.Failure==nil||body.Failure.Reject!=normal{t.Fatalf("actual broken body lost its refusal: %+v",body)}
            broken++
        default:
            if body.Status=="direct_emit_failure"{t.Fatalf("unexpected extra direct refusal: %+v",body)}
        }
    }
    if good!=1||main!=1||broken!=1{t.Fatalf("different checked body census: good=%d main=%d broken=%d",good,main,broken)}
    for _,out:=range []string{normalOut,batchOut}{
        if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("failed translation created partial crate")}
    }
    if raw,err:=os.ReadFile(filepath.Join(root,"main.go"));err!=nil||string(raw)!=source{
        t.Fatal("renderer diagnostics modified original source")
    }
}
