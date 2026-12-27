package compiler

import (
    "encoding/json"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveDiagnosticFocusedTwoMethodClosure(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    source:=
`package base
import "unsafe"
// This unentered source marker forces the ordinary archive preflight
// refusal, as the existing focused-source fixture does. No unsafe body
// is part of either checked method or executed.
func ClosureUnenteredUnsafe(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }
type ClosureValue struct { parts [2]uint32; valid bool }
type ClosureEntry struct { tag uint8; data []ClosureValue }
type ClosureOwner struct { pad bool; records []ClosureEntry }
func (h *ClosureOwner) Lookup(needle uint8) []ClosureValue {
    if h==nil || len(h.records)==0 { return nil }
    lo,hi:=0,len(h.records)
    for lo<hi {
        mid:=int(uint(lo+hi)>>1)
        if h.records[mid].tag<needle { lo=mid+1 } else { hi=mid }
    }
    if lo<len(h.records) && h.records[lo].tag==needle { return h.records[lo].data }
    return nil
}
func (h *ClosureOwner) Forward(needle uint8, fn func(ClosureValue) error) error {
    for _,value:=range h.Lookup(needle) {
        if err:=fn(value);err!=nil { return err }
    }
    return nil
}
func (h *ClosureOwner) WrongReturn(needle uint8, fn func(ClosureValue) error) error {
    for _,value:=range h.Lookup(needle) {
        if err:=fn(value);err!=nil { return nil }
    }
    return nil
}
func (h *ClosureOwner) Rebind(needle uint8, fn func(ClosureValue) error) error {
    fn=nil
    for _,value:=range h.Lookup(needle) {
        if err:=fn(value);err!=nil { return err }
    }
    return nil
}
func (h *ClosureOwner) WrongChild(needle uint8) []ClosureValue { return h.records[0].data }
func (h *ClosureOwner) UnprovedChild(needle uint8, fn func(ClosureValue) error) error {
    for _,value:=range h.WrongChild(needle) {
        if err:=fn(value);err!=nil { return err }
    }
    return nil
}
func (h *ClosureOwner) WrongKey(needle uint8, fn func(ClosureValue) error) error {
    for _,value:=range h.Lookup(0) {
        if err:=fn(value);err!=nil { return err }
    }
    return nil
}
type ClosureRef struct { ptr *int }
type ClosureRefEntry struct { values []ClosureRef }
type ClosureRefOwner struct { entries []ClosureRefEntry }
func (h *ClosureRefOwner) Lookup(i int) []ClosureRef { return h.entries[i].values }
func (h *ClosureRefOwner) Forward(i int, fn func(ClosureRef) error) error {
    for _,v:=range h.Lookup(i) {
        if err:=fn(v);err!=nil { return err }
    }
    return nil
}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"method_closure_extra.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const ownerPrefix="go.method/v1:example.test/base#ClosureOwner."
    const refPrefix="go.method/v1:example.test/base#ClosureRefOwner."
    run:=func(name,root string,fragment bool)*typedIRArchiveDiagnosticFocusedCalls{
        t.Helper()
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-local-body"}
        if fragment{args=append(args,"--archive-admission-local-fragment")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused two-method report emitted a project")}
        reportRaw,e:=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(reportRaw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
            admission.DiagnosticFocus!=root||!admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment!=fragment||
            report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||
            len(report.Functions)!=0||len(report.OverrideCandidates)!=0||!strings.Contains(reject.Detail,"method_closure_extra.go"){
            t.Fatal("focused two-method source report acquired another graph/source authority")
        }
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||!checked.CensusOnly||checked.SourceCalls!=nil||checked.SourceReferences!=nil||
            checked.StartupRoots!=nil||checked.FocusedSourceCalls==nil{t.Fatal("two-method focus lacks compact source receipt")}
        mods:=map[string]typedIRArchiveAdmissionModule{}
        for _,m:=range admission.Modules{mods[m.Path]=m}
        for _,p:=range admission.Packages{
            m:=mods[p.Module]
            if m.Status=="refused"{
                if p.Status!="blocked_by_module"||p.Failure!=m.Failure{t.Fatal("different actual refused module package receipt")}
            }else if p.Status=="blocked_by_module"{t.Fatal("package claimed unproved module blockage")}
        }
        focus:=checked.FocusedSourceCalls
        if !focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root||len(focus.Bodies)!=2||focus.LocalBody==nil{
            t.Fatalf("missing exact complete checked two-method focus: %+v",focus)
        }
        return focus
    }
    focus:=run("positive",ownerPrefix+"Forward",false)
    local:=focus.LocalBody
    if local.Status!="local_method_closure_checked"||local.MethodClosure==nil||local.StartupExpanded||local.EmissionAuthority||local.Fragment!=nil{
        t.Fatalf("different actual checked private two-method local IR: %+v",local)
    }
    c:=local.MethodClosure
    if c.Schema!="go2rust-archive-diagnostic-focused-two-method-ir/v1"||c.StartupAuthority||c.EmissionAuthority||c.DynamicTargetResolved||
        len(c.Bodies)!=2||c.Bodies[0].Declaration!=focus.Bodies[0]||c.Bodies[1].Declaration!=focus.Bodies[1]||
        c.Bodies[0].Instance==0||c.Bodies[1].Instance==0||c.Bodies[0].Instance==c.Bodies[1].Instance||
        c.Bodies[0].Symbol==0||c.Bodies[1].Symbol==0||c.Bodies[0].Symbol==c.Bodies[1].Symbol||
        c.ChildSourceProof==nil||c.ChildSourceProof.Status!="local_ir_checked"||
        len(c.ChildSourceProof.ReturnedReceiverDescriptors)!=1||c.ChildSourceProof.EmissionAuthority{
        t.Fatalf("different actual two-body source/callee proof: %+v",c)
    }
    direct,dynamic:=c.StaticCall,c.DynamicCall
    if direct.Dynamic||direct.Target!=c.Bodies[1].Instance||direct.TargetSymbol!=c.Bodies[1].Symbol||direct.Receiver==0||
        direct.Callee==0||direct.Result==0||dynamic.Dynamic!=true||dynamic.Target!=0||dynamic.TargetSymbol!=0||
        dynamic.Formal==0||dynamic.Callee==0||dynamic.Result==0||dynamic.Callee==direct.Callee||
        c.Range.Descriptor!=direct.Result||c.Range.State==0||c.Range.Element==0||c.Range.ElementSymbol==0||
        c.Error.Result!=dynamic.Result||c.Error.Predicate==0||c.Error.ErrorReturnValue==0||c.Error.NilReturnValue==0||
        c.Error.ErrorReturnBlock==c.Error.NilReturnBlock||c.Range.ContinueBlock!=dynamic.Block{
        t.Fatalf("different physical static/dynamic/range/error receipt: %+v",c)
    }
    for _,test:=range []struct{name,root,reason string;fragment bool}{
        {"wrong-return",ownerPrefix+"WrongReturn","error forwarding return",false},
        {"rebind",ownerPrefix+"Rebind","other statements",false},
        {"unproved-child",ownerPrefix+"UnprovedChild","child",false},
        {"wrong-key",ownerPrefix+"WrongKey","direct method range expression",false},
        {"reference-value",refPrefix+"Forward","reference-free slice iteration value",false},
        {"fragment-not-granted",ownerPrefix+"Forward","one exact non-generic checked focus",true},
    }{
        got:=run(test.name,test.root,test.fragment).LocalBody
        if got.Status!="refused"||!strings.Contains(got.Failure,test.reason)||got.MethodClosure!=nil||got.EmissionAuthority||
            got.StartupExpanded||got.Blocks!=0||len(got.Calls)!=0||len(got.InstructionRows)!=0||len(got.ValueRows)!=0||
            len(got.PlaceRows)!=0||len(got.Returns)!=0||got.Receiver!=nil||len(got.Branches)!=0||len(got.Jumps)!=0||
            len(got.ReturnedReceiverDescriptors)!=0{t.Fatalf("genuine adjacent two-method scope acquired authority: %s %+v",test.name,got)}
    }
}

func TestTypedIRArchiveClosureExactCheckedSelection(t *testing.T){
    fs:=token.NewFileSet()
    file,e:=parser.ParseFile(fs,"checked.go",`package checked
type Owner struct{}
func (*Owner) A(){}
func (*Owner) B(){}
func (p *Owner) C(){p.B()}
`,0);if e!=nil{t.Fatal(e)}
    info:=&types.Info{Selections:map[*ast.SelectorExpr]*types.Selection{}}
    conf:=types.Config{}
    if _,e=conf.Check("example.test/checked",fs,[]*ast.File{file},info);e!=nil{t.Fatal(e)}
    var actual *types.Selection
    for expr,selection:=range info.Selections{
        if expr.Sel.Name=="B"{if actual!=nil{t.Fatal("duplicate checked method selection")};actual=selection}
    }
    if actual==nil||len(actual.Index())!=1{t.Fatal("missing actual checked nonpromoted method")}
    row:=typedIRArchiveDiagnosticSourceCall{Selection:append([]int(nil),actual.Index()...),Indirect:actual.Indirect()}
    if !typedIRArchiveClosureSelectionMatches(actual,row){t.Fatal("exact actual selection refused")}
    row.Selection[0]++
    if typedIRArchiveClosureSelectionMatches(actual,row){t.Fatal("different exact selection index admitted")}
}

func TestTypedIRArchiveClosureSyntheticSymbolBijection(t *testing.T){
    p:=&IRProgram{Symbols:make([]IRSymbol,3)}
    frame:=&IRFunction{Package:1,File:1}
    source:=IRSpan{File:1,Start:10,End:20}
    actual:=p.NewTemp(frame,1,source)
    old:=IRSymbolID(7)
    span:=typedIRArchiveLocalIRSpan{Known:true,Start:10,End:20}
    j:=&typedIRArchiveClosureSymbolRejoin{}
    if e:=j.match(p,frame,old,"tmp_7",actual,span);e!=nil{t.Fatal(e)}
    if e:=j.match(p,frame,old,"tmp_7",actual,span);e!=nil{t.Fatal("different same temporary correspondence",e)}
    if e:=j.match(p,frame,8,"tmp_8",actual,span);e==nil{t.Fatal("two distinct old temporaries merged")}
    another:=p.NewTemp(frame,1,source)
    if e:=j.match(p,frame,old,"tmp_7",another,span);e==nil{t.Fatal("one prior temporary split")}
    if e:=(&typedIRArchiveClosureSymbolRejoin{}).match(p,frame,old,"tmp_7",actual,typedIRArchiveLocalIRSpan{Known:true,Start:11,End:20});e==nil{
        t.Fatal("wrong actual temporary source accepted")
    }
    pkg:=types.NewPackage("example.test/checked","checked")
    obj:=types.NewVar(token.NoPos,pkg,"tmp_7",types.Typ[types.Int])
    checked:=IRSymbolID(len(p.Symbols))
    p.Symbols=append(p.Symbols,IRSymbol{ID:checked,Name:obj.Name(),Object:obj,Type:1,Package:1,Kind:IRSymbolVar,Span:source})
    if e:=(&typedIRArchiveClosureSymbolRejoin{}).match(p,frame,old,"tmp_7",checked,span);e!=nil{t.Fatal(e)}
    if e:=(&typedIRArchiveClosureSymbolRejoin{}).match(p,frame,8,"tmp_8",checked,span);e==nil{t.Fatal("source spelling treated as synthetic")}
}
