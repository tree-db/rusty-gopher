package compiler

import (
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// A real checked multi-module command has two independent native fmt
// argument domains whose returned errors depend on nonlocal storage.
// The ordinary lowerer succeeds; the final formatter proof refuses.
// The diagnostic separates that prepass from both lower and Rust emit.
func TestTypedIRArchivedInterfaceFmtBatchFailures(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires pinned ordinary archive compiler")
    }
    archiveTestProfile(t)
    base:=archiveTestBase+`
var sharedError error
func archiveRead() error { return sharedError }
func ArchiveBad(){ fmt.Println(archiveRead()) }
`
    middle:=archiveTestMiddle+"\nfunc ArchiveBad(){ base.ArchiveBad() }\n"
    main:=strings.Replace(archiveTestMain,`import "example.test/middle"`,`import ("example.test/middle"; "fmt")`,1)
    main=strings.Replace(main,"middle.Run(n)","middle.Run(n); middle.ArchiveBad(); localBad()",1)+`
var localError error
func localRead() error { return localError }
func localBad(){ fmt.Println(localRead()) }
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:middle,main:main})
    // Check private graph storage on the actual selected archive
    // graph: a fresh concrete receiver/type inquiry can update only
    // the diagnostic substitution memo, never normal graph facts.
    program,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
    if err!=nil{t.Fatal(err)}
    bindings,err:=prepareTypedIRReachableFunctions(program);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(program,bindings);err!=nil{t.Fatal(err)}
    inventory,err:=collectTypedIRInterfaceInventory(program,bindings);if err!=nil{t.Fatal(err)}
    private,err:=typedIRDiagnosticInterfaceFork(inventory);if err!=nil{t.Fatal(err)}
    if private.bindings.Graph==bindings.Graph||private.bindings.Graph.context==bindings.Graph.context{
        t.Fatal("diagnostic borrowed original writable instance graph")
    }
    originalInstance:=bindings.Graph.instances[0];forkedInstance:=private.bindings.Graph.instances[0]
    if originalInstance==forkedInstance||originalInstance.sub==nil||forkedInstance.sub==nil||originalInstance.sub==forkedInstance.sub{
        t.Fatal("diagnostic borrowed original substitution storage")
    }
    sentinel:=types.NewPointer(types.NewSlice(types.Typ[types.Uint8]))
    if _,err=private.bindings.Graph.ActualType(forkedInstance.ID,sentinel);err!=nil||
        forkedInstance.sub.memo[sentinel]==nil||originalInstance.sub.memo[sentinel]!=nil{
        t.Fatalf("private checked type inquiry changed original concrete memo: %v",err)
    }
    output:=t.TempDir()
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    args:=func(out string)[]string{return []string{"go2rust","translate","--backend","typed-ir","--source",app,
        "--package",".","--tests","omit","--postprocess","none","--out",out}}
    normalOut:=filepath.Join(output,"normal")
    log,err:=os.Create(filepath.Join(output,"normal.stderr"));if err!=nil{t.Fatal(err)}
    oldStderr:=os.Stderr
    status:=0
    func(){
        os.Stderr=log;defer func(){os.Stderr=oldStderr}()
        os.Args=args(normalOut);status=Run()
    }()
    if err=log.Close();err!=nil{t.Fatal(err)}
    raw,err:=os.ReadFile(filepath.Join(output,"normal.stderr"));if err!=nil{t.Fatal(err)}
    var normal Reject
    if status!=2||json.Unmarshal(raw,&normal)!=nil||normal.Code!="typed-ir-unsupported"||
        !strings.Contains(normal.Detail,"unresolved dynamic family"){
        t.Fatalf("different actual final formatter domain refusal: %d %s",status,raw)
    }
    batchOut:=filepath.Join(output,"batch")
    pathname:=filepath.Join(output,"failures.json")
    os.Args=append(args(batchOut),"--diagnostics",pathname,"--diagnostic-scope","selected")
    if status=Run();status!=2{t.Fatalf("diagnostics changed actual normal failure status %d",status)}
    raw,err=os.ReadFile(pathname);if err!=nil{t.Fatal(err)}
    var report typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&report);err!=nil{t.Fatal(err)}
    if report.Stage!="interface"||report.NormalFailure!=normal||report.GlobalFailure!=nil||
        report.ArchivedSourceInput==nil||report.InterfaceFmt==nil||report.InterfaceFmt.Status!="complete"||
        report.InterfaceFmt.Original==nil||report.InterfaceFmt.Original.Failure==nil||
        report.InterfaceFmt.Original.Failure.Reject!=normal||report.InterfaceFmt.Unmapped!=0||
        report.Summary["direct_failure"]!=0||len(report.OverrideCandidates)!=0{
        t.Fatalf("actual interface failure was not separately accounted for: %+v",report)
    }
    const archived="@modules/example.test/base@v1.0.0/same.go"
    expected:=map[string]struct{path,producer string}{
        "go.func/v1:example.test/base#ArchiveBad":{archived,"archiveRead()"},
        "go.func/v1:example.test/command#localBad":{"same.go","localRead()"},
    }
    if got:=report.InterfaceFmt.FailedDeclarations;len(got)!=2||
        got[0]!="go.func/v1:example.test/base#ArchiveBad"||got[1]!="go.func/v1:example.test/command#localBad"{
        t.Fatalf("different distinct checked failed function batch: %v",got)
    }
    checked:=false
    for _,site:=range report.InterfaceFmt.Sites{
        if site.Status=="fmt_domain_checked"{checked=true;continue}
        want,ok:=expected[site.Instance.DeclarationID]
        if !ok||site.Status!="direct_fmt_domain_failure"||site.Failure==nil||site.Failure.Path!=want.path||
            site.Instance.GoFile!=want.path||site.Failure.Stage!="interface"||
            site.Failure.FrameSpan!=site.Instance.Span||site.CallSpan==site.Failure.Span||
            !strings.Contains(site.Failure.Detail,"unresolved dynamic family"){
            t.Fatalf("different actual archived/local formatter failure source owner: %+v",site)
        }
        original:=main
        if want.path==archived{original=base}
        if site.Failure.Span.Start<0||site.Failure.Span.End>len(original)||
            original[site.Failure.Span.Start:site.Failure.Span.End]!=want.producer{
            t.Fatalf("different actual failed argument producer span: %+v",site.Failure)
        }
        delete(expected,site.Instance.DeclarationID)
    }
    if len(expected)!=0||!checked||report.InterfaceFmt.Attempted!=len(report.InterfaceFmt.Sites){
        t.Fatalf("incomplete actual independent formatter-domain site batch: %+v",report.InterfaceFmt)
    }
    for _,path:=range []string{normalOut,batchOut}{if _,err=os.Lstat(path);!os.IsNotExist(err){t.Fatal("interface diagnostics emitted partial Rust")}}
    for path,want:=range map[string]string{
        filepath.Join(app,"same.go"):main,
        filepath.Join(os.Getenv("GOMODCACHE"),"example.test/base@v1.0.0","same.go"):base,
    }{if raw,err=os.ReadFile(path);err!=nil||string(raw)!=want{t.Fatalf("original checked source changed: %v",err)}}
}
