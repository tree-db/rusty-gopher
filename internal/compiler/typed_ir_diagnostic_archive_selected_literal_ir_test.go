package compiler

import(
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

func TestTypedIRArchiveSelectedLiteralLeafFrame(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const base=`package base
type Item struct{ pageID uint64 }
type Ptr struct{ FileID uint32; Offset uint64 }
var Global int
func Marked(id uint32)bool{return id&0x80000000!=0}
func Outside(){}
func Outer(extra int){
    type Chunk struct{start,end int}
    type Scanned struct{pageID uint64;ptr Ptr}
    type Worker struct{other int;ptrs []Scanned}
    parent:=func(r Chunk){
        if extra<0{return}
        Outside()
        var wr Worker
        child:=func(item Item, ptr Ptr){
            if !Marked(ptr.FileID){return}
            if wr.ptrs==nil{
                initCap:=r.end-r.start
                if initCap<2{initCap=2}else if initCap>16{initCap=16}
                wr.ptrs=make([]Scanned,0,initCap)
            }
            wr.ptrs=append(wr.ptrs,Scanned{pageID:item.pageID,ptr:ptr})
        }
        _=child
    }
    _=parent
}
`
    const root="go.func/v1:example.test/base#Outer"
    for _,tc:=range []struct{name,source,needle,failure string;local bool}{
        {"selected_exact_leaf_frame",base,"func(item Item, ptr Ptr)","",true},
        {"selected_source_only",base,"func(item Item, ptr Ptr)","",false},
        {"parent_nested_literal_refused",base,"func(r Chunk)","selected local closure frame has nested literals",true},
        {"unproved_global_refused",strings.Replace(base,"if !Marked(ptr.FileID){return}","if Global>0{return};if !Marked(ptr.FileID){return}",1),"func(item Item, ptr Ptr)","unproved selected literal nonlocal variable storage",true},
    }{t.Run(tc.name,func(t *testing.T){
        offset:=strings.Index(tc.source,tc.needle);if offset<0{t.Fatal("missing exact selected neutral literal source")}
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:tc.source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Outer(0)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset)}
        if tc.local{args=append(args,"--archive-admission-focus-closure-local-ir")}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact selected source stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private selected literal emitted an application")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutsOnly||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticFocusClosureLocalIR!=tc.local||a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different exact selected private literal diagnostic scope")}
        f:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if f==nil||!f.RootCutsOnly||!f.CompleteSelectedLiteralCutCensus||f.CompleteRootCutCensus||f.SelectedLiteral==nil||!f.SelectedLiteral.Complete||f.SelectedLiteralLocalIRRequested!=tc.local||
            f.RootCutLocalIR!=nil||f.RootCutFragmentRequested||f.RootCutLocalIRRequested||f.SelectedLiteral.StorageAuthority||f.SelectedLiteral.EmissionAuthority{t.Fatal("different exact independently checked literal source")}
        if !tc.local{
            if f.SelectedLiteralLocalIR!=nil{t.Fatal("unrequested selected private frame")}
            return
        }
        r:=f.SelectedLiteralLocalIR
        if r==nil||r.StartupExpanded||r.ProviderAuthority||r.EmissionAuthority||r.RuntimeAuthority{t.Fatalf("different actual selected private leaf authority %+v",r)}
        if tc.failure!=""{
            if r.Status!="refused"||r.Failure!=tc.failure||r.Frame!=nil||r.Blocks!=0||len(r.InstructionRows)!=0{t.Fatalf("different selected leaf adjacent refusal %+v",r)}
            return
        }
        frame:=r.Frame
        if r.Status!="selected_literal_local_ir_checked"||r.Failure!=""||r.SelectedLiteral!=2||r.Root!=root||frame==nil||frame.StorageMaterialized||frame.AncestorBodiesLowered!=0||frame.AncestorCallGraphExpanded||
            frame.RootInstance==0||frame.SelectedClosure==0||frame.Symbol==0||len(frame.Ancestors)!=2||len(frame.Captures)!=2||len(frame.FormalRows)!=2||
            frame.Ancestors[0].Literal!=1||frame.Ancestors[0].Closure==0||frame.Ancestors[0].Parent!=0||frame.Ancestors[0].Selected||frame.Ancestors[0].CaptureCount!=1||
            frame.Ancestors[1].Literal!=2||frame.Ancestors[1].Parent!=frame.Ancestors[0].Closure||frame.Ancestors[1].Closure!=frame.SelectedClosure||!frame.Ancestors[1].Selected||frame.Ancestors[1].CaptureCount!=2{
            t.Fatalf("different actual ordered lexical parent/selected frame %+v / %+v",r,frame)
        }
        want:=[]string{"wr","r"}
        for i,c:=range frame.Captures{
            if c.Name!=want[i]||c.OwnerLiteral!=1||!c.SharedCell||!c.CallerOwnedEnvironment||c.Slot==0||c.Variable==0||c.Definition.SHA!=externalSHA([]byte(tc.source[c.Definition.Start:c.Definition.End])){t.Fatalf("different actual canonical capture slot %+v",c)}
        }
        if frame.Captures[0].Slot==frame.Captures[1].Slot||frame.FormalRows[0].Name!="item"||frame.FormalRows[1].Name!="ptr"{t.Fatal("different selected lexical slots or checked formals")}
        if r.Entry==0||r.Blocks<=0||r.Values<=0||r.Places<=0||r.Instructions<=0||len(r.BlockRows)!=r.Blocks||len(r.ValueRows)!=r.Values||len(r.PlaceRows)!=r.Places||len(r.InstructionRows)!=r.Instructions||
            len(r.Calls)!=1||r.Calls[0].Declaration.ID!="go.func/v1:example.test/base#Marked"||r.Calls[0].Site.Target!=r.Calls[0].Declaration.ID||
            len(r.Calls[0].Inputs)!=1||len(r.Calls[0].Results)!=1||r.Operations["call"]!=1||r.Operations["make"]!=1||r.Operations["append"]!=1||r.Operations["composite"]!=1||r.Operations["store"]<2{
            t.Fatalf("different actual ordinary selected closure frame IR (parent Outside must not be expanded) %+v",r)
        }
        for _,op:=range r.InstructionRows{if op.Span.Known&&(op.Span.Start<offset||op.Span.End>frame.Ancestors[1].Source.End){t.Fatalf("outside selected original closure IR source extent %+v",op)}}
        for _,slot:=range frame.Captures{
            found:=false;for _,pl:=range r.PlaceRows{if pl.Symbol==slot.Slot{found=true}}
            if !found{t.Fatal("missing actual captured symbol physical place")}
        }
    })}
}

func TestTypedIRArchiveSelectedLiteralRangeParentAndFormalDiagnostics(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const base=`package base
func Iter(yield func(int)bool){yield(0)}
func Index(f func())int{f();return 0}
func Outer(extra int){
    for v:=range Iter{
        f:=func(){ /* selected in yield body */ }
        _=f;_=v
    }
    var a [1]int
    for a[Index(func(){ /* selected in yield target */ })]=range Iter{}
    for range func(yield func()bool){ /* selected iterator expression */ } {}
    unnamed:=func(int){ /* selected unnamed parameter */ }
    _=unnamed
    ordinaryRange:=func(xs []int){for i,v:=range xs{if i==v{return}}}
    _=ordinaryRange
}
`
    const root="go.func/v1:example.test/base#Outer"
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Outer(0)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    for _,tc:=range []struct{name,needle,kind string}{
        {"yield_body_refused","func(){ /* selected in yield body */ }","refused"},
        {"yield_assignment_target_refused","func(){ /* selected in yield target */ }","refused"},
        {"iterator_expression_eligible","func(yield func()bool){ /* selected iterator expression */ }","iterator"},
        {"unnamed_type_span","func(int){ /* selected unnamed parameter */ }","unnamed"},
        {"ordinary_slice_range_state","func(xs []int){for i,v:=range xs{if i==v{return}}}","range"},
    }{t.Run(tc.name,func(t *testing.T){
        offset:=strings.Index(base,tc.needle);if offset<0{t.Fatal("missing exact neutral selected lexical source")}
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diag:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cuts-only","--archive-admission-focus-closure",strconv.Itoa(offset),"--archive-admission-focus-closure-local-ir"}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact selected diagnostic-only stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("selected literal emitted application")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticFocusClosureLocalIR||!admission.DiagnosticFocusCutsOnlyStop||
            admission.DiagnosticFocusClosureFragmentProfile!=""||admission.DiagnosticCheckedSource==nil||report.GraphState!="not_built"||len(report.Functions)!=0{t.Fatal("different exact selected local-only authority")}
        focus:=admission.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.CompleteSelectedLiteralCutCensus||focus.SelectedLiteral==nil||!focus.SelectedLiteral.Complete||focus.SelectedLiteralLocalIR==nil||focus.SelectedLiteralFragmentRequested{
            t.Fatal("different selected checked source receipt")
        }
        r:=focus.SelectedLiteralLocalIR
        if r.Root!=root||r.StartupExpanded||r.ProviderAuthority||r.EmissionAuthority||r.RuntimeAuthority||r.Fragment!=nil{t.Fatal("different selected source-only/local IR authority")}
        if tc.kind=="refused"{
            if r.Status!="refused"||r.Failure!="selected literal is inside unmodeled function-range yield callback"||r.Frame!=nil||r.Blocks!=0||len(r.InstructionRows)!=0{t.Fatalf("different synthetic callback-owned literal refusal %+v",r)}
            return
        }
        if r.Status!="selected_literal_local_ir_checked"||r.Failure!=""||r.Frame==nil||len(r.Frame.Ancestors)!=1||r.Frame.Ancestors[0].Parent!=0||
            r.Frame.StorageMaterialized||r.Frame.AncestorBodiesLowered!=0||r.Frame.AncestorCallGraphExpanded||len(r.Frame.FormalRows)!=1{t.Fatalf("different actual eligible ordinary selected frame %+v",r)}
        formal:=r.Frame.FormalRows[0]
        if !formal.Span.Known||formal.Span.Start<offset||formal.Span.End<=formal.Span.Start||formal.Span.End>offset+len(tc.needle){t.Fatal("different actual checked parameter extent")}
        switch tc.kind{
        case "iterator":
            if formal.Name!="yield"||base[formal.Span.Start:formal.Span.End]!="yield"||formal.Type!="func() bool"{t.Fatal("different actual iterator-expression named formal")}
        case "unnamed":
            if formal.Name!=""||formal.Type!="int"||base[formal.Span.Start:formal.Span.End]!="int"{t.Fatal("different unnamed actual checked type span")}
        case "range":
            if formal.Name!="xs"||formal.Type!="[]int"||r.Operations["range_init"]!=1||r.Operations["range_next"]!=1{t.Fatalf("different actual two-variable slice range IR %+v",r)}
            got:=0
            for _,v:=range r.ValueRows{if v.Type=="range-state(source=[]int;key=int;value=int)"{got++}}
            if got==0{t.Fatal("missing actual verified synthetic range-state diagnostic metadata")}
        }
    })}
}
