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

func TestTypedIRArchiveSelectedLiteralCaptureSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
type R struct{ x int }
var Global int
func Leaf(v int)int{return v}
func Outside()int{return 78}
func New()*R{return &R{}}
func(r *R) Focus(p int,obj any)(result int){
    x:=p
    outside:=func()int{return Outside()+x}
    _=outside
    selected:=func(k int)func()int{
        local:=k
        x:=x+local
        self:=func()int{return Leaf(x+r.x+p+result+Global+local)}
        switch value:=obj.(type){
        case int:
            return func()int{return Leaf(value)+self()}
        }
        return func()int{return self()+local}
    }
    _=selected
    return 0
}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.New().Focus(2,3)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    const root="go.method/v1:example.test/base#R.Focus"
    // Exact source offsets select the real literal, not its binding name.
    for _,tc:=range []struct{name,needle string;path []int;complete bool}{
        {"selected_worker","func(k int)func()int{",[]int{2},true},
        {"selected_real_child","func()int{return Leaf(x+r.x",[]int{2,3},true},
        {"not_literal","selected:=",nil,false},
    }{t.Run(tc.name,func(t *testing.T){
        offset:=strings.Index(source,tc.needle);if offset<0{t.Fatal("missing exact neutral source extent")}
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
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact opt-in source stop: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("literal source diagnostic emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutsOnly||a.DiagnosticFocusClosure!=strconv.Itoa(offset)||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatalf("different exact source-only literal diagnostic %+v",a)}
        f:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if f==nil||f.SelectedLiteralOffset!=strconv.Itoa(offset)||!f.RootCutsOnly||f.Complete||f.CompleteRootCutCensus||f.RootCutLocalIR!=nil||f.RootCutLocalIRRequested||f.RootCutFragmentRequested||f.LocalBody!=nil{t.Fatal("different selected literal authority")}
        if !tc.complete{
            if f.Status!="incomplete"||f.Failure==""||f.SelectedLiteral!=nil||f.CompleteSelectedLiteralCutCensus||len(f.Bodies)!=0||len(f.Sites)!=0||len(f.CutDeclarations)!=0{t.Fatalf("bad literal offset acquired authority %+v",f)}
            return
        }
        r:=f.SelectedLiteral
        if !f.CompleteSelectedLiteralCutCensus||f.Status!="complete_selected_literal_cut_census"||f.Failure!=""||len(f.Bodies)!=1||f.Bodies[0].ID!=root||r==nil||!r.Complete||r.StorageAuthority||r.EmissionAuthority||
            r.Schema!="go2rust-archive-selected-literal-capture-source/v1"||r.Root!=root||r.RootDeclarationSHA!=f.Bodies[0].DeclarationSHA256||r.GoFile!=f.Bodies[0].GoFile||r.GoSHA!=externalSHA([]byte(source))||!reflect.DeepEqual(r.SelectedPath,tc.path)||r.Selected!=tc.path[len(tc.path)-1]||len(r.Literals)!=5{
            t.Fatalf("different actual lexical source receipt %+v / %+v",f,r)
        }
        checkSpan:=func(s typedIRArchiveLexicalSpan){
            if s.Start<0||s.Start>=s.End||s.End>len(source)||s.SHA!=externalSHA([]byte(source[s.Start:s.End])){t.Fatalf("different physical lexical extent %+v",s)}
        }
        for i,row:=range r.Literals{
            checkSpan(row.Source);checkSpan(row.Body)
            parents:=[]int{0,0,2,2,2};depth:=1;if i>=2{depth=2}
            if row.ID!=i+1||row.Parent!=parents[i]||row.Depth!=depth||row.Signature==""||!strings.HasPrefix(source[row.Source.Start:row.Source.End],"func(")||row.Source.End!=row.Body.End{t.Fatalf("different exact literal ancestry %+v",row)}
        }
        if r.Literals[r.Selected-1].Source.Start!=offset{t.Fatal("different selected physical literal source")}
        type varKey struct{owner int;name string}
        expected:=map[varKey]int{
            {2,"x"}:strings.Index(source,"x:=x+local"),
            {2,"local"}:strings.Index(source,"local:=k"),
            {0,"r"}:strings.Index(source,"r *R"),
            {0,"p"}:strings.Index(source,"p int"),
            {0,"result"}:strings.Index(source,"result int"),
        }
        if tc.name=="selected_worker"{
            expected[varKey{0,"x"}]=strings.Index(source,"x:=p")
            expected[varKey{0,"obj"}]=strings.Index(source,"obj any")
            expected[varKey{2,"self"}]=strings.Index(source,"self:=")
            expected[varKey{2,"value"}]=strings.Index(source,"value:=")
        }
        variables:=map[int]varKey{}
        for _,v:=range r.Captures{
            key:=varKey{v.Owner,v.Name};start,ok:=expected[key]
            if !ok||variables[v.ID]!=(varKey{})||v.ID==0||v.Type==""||start!=v.ObjectStart{t.Fatalf("different actual checked capture identity %+v",v)}
            delete(expected,key);variables[v.ID]=key;checkSpan(v.Definition)
            if v.Name=="value"{
                if v.DefinitionKind!="type_switch_case"||!strings.HasPrefix(source[v.Definition.Start:v.Definition.End],"case int:"){t.Fatalf("different checked implicit case variable %+v",v)}
            }else if v.DefinitionKind!="identifier"||v.Definition.Start!=start||source[v.Definition.Start:v.Definition.End]!=v.Name{t.Fatalf("different direct variable definition %+v",v)}
            if v.Name=="x"&&v.Type!="int"{t.Fatal("different same-name shadow type")}
        }
        if len(expected)!=0{t.Fatal("missing exact lexical captures",expected)}
        uses:=map[[2]int]bool{}
        for _,u:=range r.Uses{
            checkSpan(u.Source);key,ok:=variables[u.Variable]
            if !ok||source[u.Source.Start:u.Source.End]!=key.name||u.Literal<r.Selected||u.Literal>5{t.Fatalf("different actual capture use %+v",u)}
            uses[[2]int{u.Literal,u.Variable}]=true
        }
        for _,d:=range r.Demands{
            k,ok:=variables[d.Variable]
            if !ok||(!d.Direct&&!d.Transitive)||d.Direct!=uses[[2]int{d.Literal,d.Variable}]||d.Transitive&&(tc.name!="selected_worker"||d.Literal!=2||k.owner!=0){t.Fatalf("different capture demand ownership %+v",d)}
            if d.Literal==2&&k.name=="r"&&(!d.Transitive||d.Direct){t.Fatal("grandchild-only root receiver not correctly distinguished from direct capture")}
            delete(uses,[2]int{d.Literal,d.Variable})
        }
        if len(uses)!=0{t.Fatal("missing exact direct capture demand")}
        if len(f.CutDeclarations)!=1||f.CutDeclarations[0].ID!="go.func/v1:example.test/base#Leaf"{t.Fatalf("different selected literal cut roster %+v",f.CutDeclarations)}
        leafCalls:=0
        for _,call:=range f.Sites{
            site:=call.Site
            if site.Start<r.Literals[r.Selected-1].Source.Start||site.End>r.Literals[r.Selected-1].Source.End||site.ClosureDepth< len(tc.path){t.Fatalf("outside selected actual literal call %+v",call)}
            if site.Target!=""{if site.Target!=f.CutDeclarations[0].ID||call.Boundary!="nested_closure"{t.Fatalf("unexpected other literal/root cut %+v",call)};leafCalls++}
        }
        wantCalls:=1;if tc.name=="selected_worker"{wantCalls=2}
        if leafCalls!=wantCalls{t.Fatal("different exact selected callable occurrence count",leafCalls)}
    })}
    for _,bad:=range []string{"","-1","+1","01","1x","99999999999"}{if _,ok:=typedIRArchiveLiteralOffset(bad);ok{t.Fatal("noncanonical selected literal offset accepted")}}
}
