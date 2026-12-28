package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

// Source-only selected nested cache fixture: no parent frame lowering,
// storage/provider authorization, or canonical error runtime claim.
func TestTypedIRArchiveSelectedLiteralCacheMapSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source="package base\n"+
        "import (\"errors\"; \"fmt\")\n"+
        "var Missing = errors.New(\"missing\")\n"+
        "type State struct { id uint64; source *int; extent uint64 }\n"+
        "type Context struct { byID map[uint32]*State }\n"+
        "type Owner struct{}\nfunc New()*Owner{return &Owner{}}\n"+
        "func(o *Owner) Focus(c *Context){\n"+
        " worker:=func(){\n"+
        "  var lastID uint32\n  var lastValid bool\n  var lastState State\n"+
        "  resolve:=func(key uint32)(*State,error){\n"+
        "   if lastValid && lastID==key{return &lastState,nil}\n"+
        "   src,ok:=c.byID[key]\n"+
        "   if !ok || src==nil{return nil,fmt.Errorf(\"absent %d\",key)}\n"+
        "   if src.source==nil{return nil,fmt.Errorf(\"no source %d: %w\",key,Missing)}\n"+
        "   lastID=key\n   lastState=*src\n   lastValid=true\n"+
        "   return &lastState,nil\n"+
        "  }\n  _=resolve\n }\n _=worker\n}\n"
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.New().Focus(nil)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    const root="go.method/v1:example.test/base#Owner.Focus"
    offset:=strings.Index(source,"func(key uint32)")
    if offset<0{t.Fatal("missing selected lexical source")}
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
    args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
        "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
        "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
    log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    oldStderr:=os.Stderr;got:=0
    func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
    if e=log.Close();e!=nil{t.Fatal(e)}
    raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different neutral selected root source-only stop: %d %s",got,raw)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("selected cache source diagnostic emitted ordinary project")}
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    a:=report.ArchiveAdmission
    if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutsOnly||a.DiagnosticFocusClosure!=strconv.Itoa(offset)||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different neutral source-only cache diagnostic")}
    f:=a.DiagnosticCheckedSource.FocusedSourceCalls
    if f==nil||!f.CompleteSelectedLiteralCutCensus||f.Status!="complete_selected_literal_cut_census"||f.Failure!=""||!f.RootCutsOnly||f.Complete||f.CompleteRootCutCensus||f.RootCutLocalIR!=nil||f.RootCutLocalIRRequested||f.RootCutFragmentRequested||f.LocalBody!=nil||f.SelectedLiteralLocalIRRequested||f.SelectedLiteralLocalIR!=nil||f.SelectedLiteralFragmentRequested||len(f.Bodies)!=1||f.Bodies[0].ID!=root||len(f.CutDeclarations)!=0{t.Fatalf("different selected neutral cache source authority %+v",f)}
    r:=f.SelectedLiteral
    if r==nil||!r.Complete||r.StorageAuthority||r.EmissionAuthority||r.Root!=root||r.GoSHA!=externalSHA([]byte(source))||r.Selected!=2||!reflect.DeepEqual(r.SelectedPath,[]int{1,2})||len(r.Literals)!=2||r.Literals[1].Source.Start!=offset{t.Fatalf("different selected cache lexical ancestry %+v",r)}
    type def struct{owner,start,uses int}
    expected:=map[string]def{
        "c":{0,strings.Index(source,"c *Context"),1},
        "lastID":{1,strings.Index(source,"var lastID")+4,2},
        "lastValid":{1,strings.Index(source,"var lastValid")+4,2},
        "lastState":{1,strings.Index(source,"var lastState")+4,3},
    }
    checkedSpan:=func(s typedIRArchiveLexicalSpan)string{if s.Start<0||s.Start>=s.End||s.End>len(source)||s.SHA!=externalSHA([]byte(source[s.Start:s.End])){t.Fatal("different neutral exact source span")};return source[s.Start:s.End]}
    vars:=map[int]string{}
    if len(r.Captures)!=4||len(r.Uses)!=8||len(r.Demands)!=4{t.Fatalf("different neutral capture census %+v",r)}
    for _,v:=range r.Captures{
        item,ok:=expected[v.Name];if !ok||v.ID<=0||vars[v.ID]!=""||v.Owner!=item.owner||v.ObjectStart!=item.start||v.Definition.Start!=item.start||checkedSpan(v.Definition)!=v.Name{t.Fatalf("different actual selected cache capture %+v",v)}
        vars[v.ID]=v.Name
    }
    seen:=map[int]bool{};counts:=map[string]int{}
    for _,u:=range r.Uses{
        name:=vars[u.Variable];if name==""||u.Literal!=2||checkedSpan(u.Source)!=name||seen[u.Source.Start]{t.Fatalf("different actual selected cache source use %+v",u)}
        seen[u.Source.Start]=true;counts[name]++
    }
    for name,want:=range expected{if counts[name]!=want.uses{t.Fatalf("different selected source cache use count %s",name)}}
    demanded:=map[int]bool{};for _,d:=range r.Demands{if d.Literal!=2||!d.Direct||d.Transitive||vars[d.Variable]==""||demanded[d.Variable]{t.Fatalf("different selected cache demand %+v",d)};demanded[d.Variable]=true}
    if len(f.Sites)!=2{t.Fatalf("different neutral fmt source census %+v",f.Sites)}
    for _,site:=range f.Sites{
        q:=site.Site
        if site.Boundary!="opaque_package"||q.Kind!="opaque_callable"||q.Target!=""||q.Package!="fmt"||q.Name!="Errorf"||q.ClosureDepth!=2||q.Invocation!="call"||q.Start<offset||q.End>len(source)||!strings.HasPrefix(source[q.Start:q.End],"fmt.Errorf("){t.Fatalf("different selected opaque fmt source %+v",site)}
    }
}
