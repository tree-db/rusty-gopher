package compiler

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveDiagnosticFocusedSourceCalls(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    source:=`package base
import (
    "encoding/binary"
    "unsafe"
)
func FocusLeaf() int { return len([]byte{1}) }
func FocusNested() int { return 7 }
func FocusAsync() {}
func FocusDeferred() {}
func FocusUnsafe(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }
func FocusRoot(f func() int) int {
    var buf [binary.MaxVarintLen64]byte
    a:=binary.PutUvarint(buf[:],300)
    b:=FocusLeaf()
    c:=f()
    d:=func() int { return FocusNested() }()
    go FocusAsync()
    defer FocusDeferred()
    return a+b+c+d
}
`
    // A separate legal ordinary direct chain crosses exactly the
    // focused body budget, without any runtime or unsafe execution.
    for i:=0;i<=typedIRArchiveFocusMaxBodies;i++{
        if i==typedIRArchiveFocusMaxBodies{source+=fmt.Sprintf("func FocusWide%d() int { return 1 }\n",i)
        }else{source+=fmt.Sprintf("func FocusWide%d() int { return FocusWide%d() }\n",i,i+1)}
    }
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"focus_extra.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const prefix="go.func/v1:example.test/base#"
    run:=func(name,root string,compact bool)(Reject,*typedIRArchiveDiagnosticFocusedCalls){
        t.Helper()
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-focus",root}
        if compact{args=append(args,"--archive-admission-census-only")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual focus source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused source-only report emitted a project")}
        if !compact{
            if !strings.Contains(reject.Detail,"requires census-only reporting"){t.Fatalf("unscoped focus not refused: %+v",reject)}
            if _,e=os.Lstat(diagnostics);!os.IsNotExist(e){t.Fatal("invalid focus created a report")}
            return reject,nil
        }
        reportRaw,e:=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(reportRaw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
            admission.ArchiveModuleLimit!=24||report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||
            len(report.Functions)!=0||len(report.OverrideCandidates)!=0||!strings.Contains(reject.Detail,"focus_extra.go"){
            t.Fatal("focused source report acquired other graph/source authority")
        }
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||!checked.CensusOnly||checked.TypecheckedPackages!=3||
            checked.SourceCalls!=nil||checked.SourceReferences!=nil||checked.StartupRoots!=nil||checked.FocusedSourceCalls==nil{
            t.Fatal("focused reporting changed actual compact checker completeness or optional graphs")
        }
        focus:=checked.FocusedSourceCalls
        if focus.Schema!="go2rust-archive-diagnostic-focused-source-calls/v1"||focus.Root!=root{
            t.Fatal("different actual focused declaration identity")
        }
        return reject,focus
    }
    run("invalid",prefix+"FocusRoot",false)
    first,focus:=run("focused",prefix+"FocusRoot",true)
    if !focus.Complete||focus.Status!="complete_static_census"||focus.Failure!=""||focus.IndexedOwners!=1||
        len(focus.Bodies)!=2||focus.Bodies[0].ID!=prefix+"FocusRoot"||focus.Bodies[1].ID!=prefix+"FocusLeaf"||len(focus.Sites)!=8{
        t.Fatalf("different exact bounded focused bodies and sites: %+v",focus)
    }
    observed:=map[string]bool{}
    for _,edge:=range focus.Sites{
        site:=edge.Site
        if site.GoFile!="@modules/example.test/base@v1.0.0/focus_extra.go"||site.Start<0||site.End<=site.Start||site.End>len(source)||
            site.GoSHA256!=externalSHA([]byte(source))||site.SHA256!=externalSHA([]byte(source[site.Start:site.End])){
            t.Fatal("focused call not bound to exact source bytes")
        }
        switch source[site.Start:site.End]{
        case "binary.PutUvarint(buf[:],300)":
            observed["opaque"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="opaque_callable"&&site.Package=="encoding/binary"&&site.Name=="PutUvarint"&&edge.Boundary=="opaque_package"&&site.Target==""
        case "FocusLeaf()":
            observed["direct"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="direct_function"&&site.Target==prefix+"FocusLeaf"&&edge.Boundary==""
        case "f()":
            observed["indirect"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="indirect"&&edge.Boundary=="indirect"&&site.Target==""
        case "func() int { return FocusNested() }()":
            observed["closure"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="closure"&&edge.Boundary=="closure"
        case "FocusNested()":
            observed["nested"]=site.Owner==prefix+"FocusRoot"&&site.ClosureDepth==1&&site.Target==prefix+"FocusNested"&&edge.Boundary=="nested_closure"
        case "FocusAsync()":
            observed["go"]=site.Owner==prefix+"FocusRoot"&&site.Invocation=="go"&&site.Target==prefix+"FocusAsync"&&edge.Boundary=="go_invocation"
        case "FocusDeferred()":
            observed["defer"]=site.Owner==prefix+"FocusRoot"&&site.Invocation=="defer"&&site.Target==prefix+"FocusDeferred"&&edge.Boundary=="defer_invocation"
        case "len([]byte{1})":
            observed["builtin"]=site.Owner==prefix+"FocusLeaf"&&site.Kind=="builtin"&&edge.Boundary==""
        default:t.Fatalf("unexpected focused call bytes %q",source[site.Start:site.End])
        }
    }
    if len(observed)!=8{t.Fatal("incomplete exact focused edge roster")}
    for name,ok:=range observed{if !ok{t.Fatalf("different exact focused edge %s",name)}}
    missing,unavailable:=run("unavailable",prefix+"MissingFocusRoot",true)
    if first!=missing||unavailable.Complete||unavailable.Status!="root_unavailable"||unavailable.Failure==""||
        len(unavailable.Bodies)!=0||len(unavailable.Sites)!=0{t.Fatal("unavailable focus claimed body or edge evidence")}
    limited,wide:=run("bounded",prefix+"FocusWide0",true)
    if first!=limited||wide.Complete||wide.Status!="incomplete"||!strings.Contains(wide.Failure,"body budget exceeded")||
        len(wide.Bodies)!=0||len(wide.Sites)!=0{t.Fatal("bounded focus reported a partial graph as complete")}
}
