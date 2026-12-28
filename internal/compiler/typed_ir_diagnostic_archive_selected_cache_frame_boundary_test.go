package compiler

import(
    "encoding/json"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

// A distinct neutral selected lexical cache frame with an ordinary
// receiverless typed local error cut. This requests private verified
// IR diagnostics only. The existing selected frame route is void;
// local pointer/error observations avoid granting nonvoid original
// result authority. The current map-row reporting boundary is
// measured rather than granted new provider or storage authority.
func TestTypedIRArchiveSelectedLexicalCacheFrameMapBoundary(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
type State struct{ generation uint64; source *int; extent uint64 }
type Context struct{ byID map[uint32]*State }
type CacheError struct{ key uint32; unavailable bool }
func(e CacheError) Error()string{return "cache"}
func Failure(key uint32, unavailable bool)error{return CacheError{key,unavailable}}
type Owner struct{}
func New()*Owner{return &Owner{}}
func(o *Owner) Focus(c *Context){
 worker:=func(){
  var lastID uint32
  var lastValid bool
  var lastState State
  resolve:=func(key uint32){
   if lastValid&&lastID==key{var result *State=&lastState;_=result;return}
   src,ok:=c.byID[key]
   if !ok||src==nil{var e error=Failure(key,false);_=e;return}
   if src.source==nil{var e error=Failure(key,true);_=e;return}
   lastID=key
   lastState=*src
   lastValid=true
   var result *State=&lastState
   _=result
  }
  _=resolve
 }
 _=worker
}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.New().Focus(nil)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    const root="go.method/v1:example.test/base#Owner.Focus"
    const cut="go.func/v1:example.test/base#Failure"
    offset:=strings.Index(source,"func(key uint32){")
    if offset<0{t.Fatal("missing exact selected neutral cache closure")}
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diag:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
    args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
        "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
        "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset),"--archive-admission-focus-closure-local-ir"}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
    log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    oldStderr:=os.Stderr;got:=0
    func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
    if e=log.Close();e!=nil{t.Fatal(e)}
    raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact selected cache frame source stop: %d %s",got,raw)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("selected cache diagnostic emitted ordinary project")}
    raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    a:=report.ArchiveAdmission
    if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutsOnly||a.DiagnosticFocusClosure!=strconv.Itoa(offset)||!a.DiagnosticFocusCutsOnlyStop||
        !a.DiagnosticFocusClosureLocalIR||a.DiagnosticFocusClosureFragmentProfile!=""||a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||
        report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different selected cache diagnostic-only scope")}
    f:=a.DiagnosticCheckedSource.FocusedSourceCalls
    if f==nil||!f.CompleteSelectedLiteralCutCensus||f.Status!="complete_selected_literal_cut_census"||f.Failure!=""||!f.RootCutsOnly||f.Complete||f.CompleteRootCutCensus||f.RootCutLocalIR!=nil||f.RootCutLocalIRRequested||f.RootCutFragmentRequested||
        f.LocalBody!=nil||!f.SelectedLiteralLocalIRRequested||f.SelectedLiteralFragmentRequested||len(f.Bodies)!=1||f.Bodies[0].ID!=root||len(f.CutDeclarations)!=1||f.CutDeclarations[0].ID!=cut{t.Fatalf("different exact selected cache direct typed cut source %+v",f)}
    r:=f.SelectedLiteral
    if r==nil||!r.Complete||r.StorageAuthority||r.EmissionAuthority||r.Root!=root||r.GoSHA!=externalSHA([]byte(source))||r.Selected!=2||!reflect.DeepEqual(r.SelectedPath,[]int{1,2})||len(r.Literals)!=2||r.Literals[1].Source.Start!=offset||
        r.Literals[1].Signature!="func(key uint32)"{t.Fatalf("different selected cache lexical signature/ancestry %+v",r)}
    type def struct{owner,start,uses int;typ string}
    expected:=map[string]def{
        "c":{0,strings.Index(source,"c *Context"),1,"*example.test/base.Context"},
        "lastID":{1,strings.Index(source,"var lastID")+4,2,"uint32"},
        "lastValid":{1,strings.Index(source,"var lastValid")+4,2,"bool"},
        "lastState":{1,strings.Index(source,"var lastState")+4,3,"example.test/base.State"},
    }
    checkedSpan:=func(s typedIRArchiveLexicalSpan)string{if s.Start<0||s.Start>=s.End||s.End>len(source)||s.SHA!=externalSHA([]byte(source[s.Start:s.End])){t.Fatal("different neutral cache exact source span")};return source[s.Start:s.End]}
    byID:=map[int]typedIRArchiveLexicalVariable{}
    names:=map[string]bool{}
    if len(r.Captures)!=4||len(r.Uses)!=8||len(r.Demands)!=4{t.Fatalf("different complete neutral cache source census %+v",r)}
    for _,v:=range r.Captures{
        want,ok:=expected[v.Name]
        if !ok||v.ID<=0||byID[v.ID].ID!=0||names[v.Name]||v.Owner!=want.owner||v.ObjectStart!=want.start||v.Type!=want.typ||v.Definition.Start!=want.start||checkedSpan(v.Definition)!=v.Name{t.Fatalf("different exact neutral cache captured source identity %+v",v)}
        byID[v.ID]=v;names[v.Name]=true
    }
    seen:=map[int]bool{};counts:=map[string]int{}
    for _,u:=range r.Uses{
        v:=byID[u.Variable];if v.ID==0||u.Literal!=2||checkedSpan(u.Source)!=v.Name||seen[u.Source.Start]{t.Fatalf("different neutral cache checked source use %+v",u)}
        seen[u.Source.Start]=true;counts[v.Name]++
    }
    for name,want:=range expected{if counts[name]!=want.uses{t.Fatalf("different exact selected cache use count %s",name)}}
    demanded:=map[int]bool{}
    for _,d:=range r.Demands{if d.Literal!=2||!d.Direct||d.Transitive||byID[d.Variable].ID==0||demanded[d.Variable]{t.Fatalf("different selected cache demand %+v",d)};demanded[d.Variable]=true}
    if len(f.Sites)!=2{t.Fatalf("different selected cache direct source sites %+v",f.Sites)}
    for i,item:=range f.Sites{
        s:=item.Site;wants:=[]string{"Failure(key,false)","Failure(key,true)"};want:=wants[i]
        if item.Boundary!="nested_closure"||s.Kind!="direct_function"||s.Target!=cut||s.Package!="example.test/base"||s.Name!="Failure"||s.ClosureDepth!=2||s.Invocation!="call"||
            s.Start!=strings.Index(source,want)||s.End!=s.Start+len(want)||s.SHA256!=externalSHA([]byte(want)){t.Fatalf("different selected cache exact caller cut %+v",item)}
    }
    // The source-only scope has no parent materialization. The current
    // private selected frame lowers ordinary verified IR but does not
    // yet accept its map-lookup reporting row. Measure this exact first
    // boundary rather than pretending the fixture compiled or executed.
    local:=f.SelectedLiteralLocalIR
    if local==nil||local.Status!="refused"||local.Failure!="unproved selected leaf IR operation map_lookup"||local.Frame==nil||local.Fragment!=nil||
        local.StartupExpanded||local.ProviderAuthority||local.EmissionAuthority||local.RuntimeAuthority||local.Blocks!=0||local.Instructions!=0{
        t.Fatalf("different actual selected cache first local-IR boundary %+v",local)
    }
    frame:=local.Frame
    if frame.StorageMaterialized||frame.AncestorBodiesLowered!=0||frame.AncestorCallGraphExpanded||frame.SelectedClosure==0||frame.Symbol==0||
        len(frame.Captures)!=4||len(frame.FormalRows)!=1||len(frame.Ancestors)!=2{t.Fatalf("different exact abstract selected cache frame %+v",frame)}
    slots:=map[IRSymbolID]bool{};frameVariables:=map[int]bool{}
    for _,v:=range frame.Captures{
        checked:=byID[v.Variable]
        if checked.ID==0||frameVariables[v.Variable]||v.Slot==0||slots[v.Slot]||!v.SharedCell||!v.CallerOwnedEnvironment||v.Name!=checked.Name||v.OwnerLiteral!=checked.Owner||v.Type!=checked.Type||v.Definition!=checked.Definition{
            t.Fatalf("different exact abstract selected cache capture %+v",v)
        }
        slots[v.Slot]=true;frameVariables[v.Variable]=true
    }
    formal:=frame.FormalRows[0]
    if formal.Symbol==0||slots[formal.Symbol]||formal.Name!="key"||formal.Type!="uint32"{t.Fatalf("different selected cache exact formal slot %+v",formal)}
    t.Logf("selected cache lexical source complete: four captures, eight checked uses, two calls to one typed local error cut; verified frame sealed, measured first local diagnostic boundary: %s; no storage/provider/emission/execution",local.Failure)
}
