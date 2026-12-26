package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "os/exec"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryCheckedSourceCallChainActualCLI(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("could not establish canonical private source root",err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||
        env.GOFLAGS!=""||env.GOEXPERIMENT!=""{t.Skip("ordinary selected library source chain requires pinned Go source profile")}
    reportAvailable:=typedIRInitializedLibraryDiagnosticTestCapability(t,root)
    source:=filepath.Join(root,"source")
    if err=os.MkdirAll(filepath.Join(source,"dep"),0700);err!=nil{t.Fatal(err)}
    const module="example.test/librarysourcechain"
    const prefix="go.func/v1:"+module
    inputs:=map[string]string{
        "go.mod":"module "+module+"\n\ngo 1.23\n",
        "lib.go":`package lib
import "example.test/librarysourcechain/dep"
func Outer(value int64) int64 {
    if value < 0 { return dep.Beta(value) }
    return dep.Alpha(value)
}
func Direct(value int64) int64 { return dep.Leaf(value) }
func Valid(value int64) int64 { return value+10 }
func Dynamic(value int64) int64 {
    callable := dep.Leaf
    return callable(value)
}
func Cycle(value int64) int64 { return dep.CycleB(value) }
`,
        "dep/functions.go":`package dep
func deliverUp(done chan int64,value int64){done <- value+2}
func deliverDown(done chan int64,value int64){done <- value-2}
func Leaf(value int64) int64 {
    done := make(chan int64,1)
    selected := deliverUp
    if value < 0 { selected=deliverDown }
    go selected(done,value)
    return <-done
}
func Alpha(value int64) int64 { return Leaf(value)+1 }
func Beta(value int64) int64 { return Leaf(value)+2 }
func CycleA(value int64) int64 {
    if value<=0 { return Leaf(value) }
    return CycleB(value-1)
}
func CycleB(value int64) int64 { return CycleA(value) }
`,
    }
    for name,body:=range inputs{
        if err=os.WriteFile(filepath.Join(source,filepath.FromSlash(name)),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    t.Setenv("GOENV","off")
    t.Setenv("GOWORK","off")
    t.Setenv("GOFLAGS","")
    t.Setenv("GOEXPERIMENT","")
    t.Setenv("GOOS","linux")
    t.Setenv("GOARCH","amd64")
    t.Setenv("GOAMD64","v1")
    t.Setenv("CGO_ENABLED","0")
    t.Setenv("GOTOOLCHAIN","local")
    t.Setenv("GOTELEMETRY","off")
    // The source witness is a checked original AST relation even where
    // a selected root cannot be lowered. Exercise actual checked source
    // with two equally short candidates, a cycle, and a dynamic value.
    p,err:=loadTypedIR(source,".","omit")
    if err!=nil{t.Fatal("actual checked source graph",err)}
    rows,err:=typedIRDiagnosticDeclarations(p)
    if err!=nil{t.Fatal("actual checked declaration identities",err)}
    targets:=typedIRInitializedLibraryDiagnosticCallTargets(rows)
    if len(targets)==0{t.Fatal("missing checked source target index")}
    count:=len(targets)
    leaf:=prefix+"/dep#Leaf"
    outerPath:=[]string{prefix+"#Outer",prefix+"/dep#Alpha",leaf}
    if got:=typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p,rows,targets,prefix+"#Outer",leaf);!slices.Equal(got,outerPath){
        t.Fatal("different deterministic shortest checked source path",got)
    }
    directPath:=[]string{prefix+"#Direct",leaf}
    if got:=typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p,rows,targets,prefix+"#Direct",leaf);!slices.Equal(got,directPath){
        t.Fatal("missing checked source direct path",got)
    }
    cyclePath:=[]string{prefix+"#Cycle",prefix+"/dep#CycleB",prefix+"/dep#CycleA",leaf}
    if got:=typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p,rows,targets,prefix+"#Cycle",leaf);!slices.Equal(got,cyclePath){
        t.Fatal("cyclic checked source walk did not terminate at shortest witness",got)
    }
    for _,from:=range []string{prefix+"#Dynamic",prefix+"#Valid",prefix+"/dep#Leaf","absent-source-id"}{
        if got:=typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p,rows,targets,from,leaf);len(got)!=0{
            t.Fatal("invented source path for dynamic/unrelated/absent/identical source",from,got)
        }
    }
    if len(targets)!=count||!slices.Equal(typedIRInitializedLibraryDiagnosticSourceCallPath(p,rows,prefix+"#Outer",leaf),outerPath){
        t.Fatal("probe-local checked target map changed or independent helper disagreed")
    }
    // A real production combined refusal and independent selected-root
    // reports must use the actual located source owner; no inferred path
    // is added solely because the source algorithm found a witness.
    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    names:=[]string{"Outer","Direct","Valid"}
    call:=func(output string,extra ...string)(int,[]byte,[]byte){
        args:=[]string{"-test.run=^TestTypedIRInitializedLibraryBatchDiagnosticsCLIChild$","--","translate",
            "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",output}
        for _,name:=range names{args=append(args,"--initialized-library-export",name)}
        args=append(args,extra...)
        cmd:=exec.Command(binary,args...)
        cmd.Env=append(os.Environ(),"RG_INITIALIZED_LIBRARY_BATCH_DIAGNOSTIC_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        e:=cmd.Run();code:=0
        if e!=nil{status,ok:=e.(*exec.ExitError);if !ok{t.Fatal(e)};code=status.ExitCode()}
        return code,stdout.Bytes(),stderr.Bytes()
    }
    normal:=filepath.Join(root,"normal-refused")
    code,stdout,stderr:=call(normal)
    if code!=2||len(stdout)!=0{t.Fatalf("actual ordinary original combined refusal: %d %s %s",code,stdout,stderr)}
    var original Reject
    if err=json.Unmarshal(stderr,&original);err!=nil||original.Code!="typed-ir-unsupported"||original.Path==""||
        original.Line<=0||original.Column<=0{
        t.Fatal("actual original refusal has no checked source location; do not infer a witness",err,string(stderr))
    }
    out,reportPath:=filepath.Join(root,"diagnostic-refused"),filepath.Join(root,"failure.json")
    code,stdout,diagnosticErr:=call(out,"--diagnostics",reportPath,"--diagnostic-scope","selected")
    if code!=2||!bytes.Equal(stderr,diagnosticErr){t.Fatalf("diagnostics changed actual original refusal: %d %s %s",code,stdout,diagnosticErr)}
    if reportAvailable{
        raw,err=os.ReadFile(reportPath);if err!=nil{t.Fatal("missing actual selected source failure report",err)}
        var report typedIRInitializedLibraryFailureReport
        if err=json.Unmarshal(raw,&report);err!=nil||report.Schema!="go2rust-initialized-library-diagnostics/v1"||
            report.Package!=module||report.OriginalFailure!=original||!slices.Equal(report.RequestedExports,names)||
            report.OutputPublished||report.RuntimeExecuted||report.ManualOverrideAuthority||len(report.Exports)!=3{
            t.Fatal("different actual selected failure evidence",err)
        }
        outer,direct,valid:=report.Exports[0],report.Exports[1],report.Exports[2]
        if outer.Name!="Outer"||outer.Status!="selected_graph_refused"||outer.Source==nil||outer.Source.ID!=prefix+"#Outer"||
            outer.Failure==nil||outer.FailureOwner==nil||outer.FailureOwner.ID!=leaf||
            outer.ObservedRelation!="failure_owner_on_checked_source_call_chain"||!slices.Equal(outer.ObservedSourceCallPath,outerPath){
            t.Fatal("actual deeper located owner did not yield the checked lexical source path",outer)
        }
        if direct.Name!="Direct"||direct.Status!="selected_graph_refused"||direct.Failure==nil||
            direct.FailureOwner==nil||direct.FailureOwner.ID!=leaf||!slices.Equal(direct.DirectSourceCalls,[]string{leaf})||
            direct.ObservedRelation!="failure_in_checked_direct_source_callee"||len(direct.ObservedSourceCallPath)!=0{
            t.Fatal("existing actual direct source relation changed",direct)
        }
        if valid.Name!="Valid"||valid.Status!="selected_emission_checked"||valid.Failure!=nil||
            valid.FailureOwner!=nil||valid.ObservedRelation!=""||len(valid.ObservedSourceCallPath)!=0{
            t.Fatal("independently checked export falsely attributed a failure",valid)
        }
    }else{
        if _,err=os.Lstat(reportPath);!os.IsNotExist(err){t.Fatal("unavailable report unexpectedly published",err)}
        if !strings.Contains(string(stdout),errTypedIRInitializedLibraryDiagnosticReportCapability.Error()){
            t.Fatal("unavailable report did not retain explicit capability refusal",string(stdout))
        }
    }
    for _,path:=range []string{normal,out}{
        if _,err=os.Lstat(path);!os.IsNotExist(err){t.Fatal("unexpected partial Rust output",path,err)}
    }
    for name,body:=range inputs{
        if raw,err=os.ReadFile(filepath.Join(source,filepath.FromSlash(name)));err!=nil||string(raw)!=body{t.Fatal("diagnostic source changed",name,err)}
    }
}
