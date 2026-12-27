package compiler

import (
    "encoding/json"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRFocusedLocalTwoMethodFragmentReportOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    source:=`package base
import "unsafe"
// Unentered marker forces ordinary preflight refusal. The exact
// two-method focus contains none of this body and never runs it.
func ClosureFragmentUnentered(p *byte) unsafe.Pointer {return unsafe.Pointer(p)}
type FragmentValue struct{code uint32; flags [2]uint8}
type FragmentEntry struct{tag uint8; data []FragmentValue}
type FragmentOwner struct{pad uint8; entries []FragmentEntry; arena []FragmentValue}
func (o *FragmentOwner) Find(key uint8) []FragmentValue {
    if o==nil||len(o.entries)==0{return nil}
    lo,hi:=0,len(o.entries)
    for lo<hi{
        mid:=int(uint(lo+hi)>>1)
        if o.entries[mid].tag<key{lo=mid+1}else{hi=mid}
    }
    if lo<len(o.entries)&&o.entries[lo].tag==key{return o.entries[lo].data}
    return nil
}
func (o *FragmentOwner) Pass(key uint8,fn func(FragmentValue)error)error{
    for _,v:=range o.Find(key){
        if err:=fn(v);err!=nil{return err}
    }
    return nil
}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"method_closure_fragment.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"report.json")
    const rootID="go.method/v1:example.test/base#FragmentOwner.Pass"
    const childID="go.method/v1:example.test/base#FragmentOwner.Find"
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit",
        "--postprocess","none","--out",out,"--diagnostics",diagnostics,"--diagnostic-scope","selected",
        "--archive-source-module-limit","24","--archive-admission-census-only","--archive-admission-focus",rootID,
        "--archive-admission-local-body","--archive-admission-local-fragment"}
    log,e:=os.Create(filepath.Join(work,"source.stderr"));if e!=nil{t.Fatal(e)}
    oldStderr:=os.Stderr;got:=0
    func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
    if e=log.Close();e!=nil{t.Fatal(e)}
    raw,e:=os.ReadFile(filepath.Join(work,"source.stderr"));if e!=nil{t.Fatal(e)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source refusal: %d %s",got,raw)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private source fragment emitted an ordinary project")}
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport
    if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    a:=report.ArchiveAdmission
    if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticLocalBody||!a.DiagnosticLocalFragment||
        a.DiagnosticFocus!=rootID||report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||
        len(report.Functions)!=0||len(report.OverrideCandidates)!=0||a.DiagnosticCheckedSource==nil{
        t.Fatal("focused two-method fragment acquired ordinary authority")
    }
    focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
    if focus==nil||!focus.Complete||focus.LocalBody==nil||focus.LocalBody.Status!="local_method_closure_checked"||focus.LocalBody.MethodClosure==nil||
        focus.LocalBody.StartupExpanded||focus.LocalBody.EmissionAuthority||focus.LocalBody.Fragment==nil{
        t.Fatalf("missing exact checked private closure: %+v",focus)
    }
    local:=focus.LocalBody
    fragment:=local.Fragment
    if fragment.Status!="fragment_rendered"||fragment.Failure!=""||fragment.Receipt!=nil||fragment.MethodReceipt!=nil||
        fragment.SearchMethodReceipt!=nil||fragment.ClosureReceipt==nil{t.Fatalf("different private closure fragment: %+v",fragment)}
    r:=fragment.ClosureReceipt
    if r.Schema!="go2rust-focused-local-two-method-fragment/v1"||r.PackageModule==""||r.Root.Declaration.ID!=rootID||r.Child.Declaration.ID!=childID||
        r.Root.Declaration!=focus.Bodies[0]||r.Child.Declaration!=focus.Bodies[1]||r.Root.RustSymbol==r.Child.RustSymbol||
        !r.CallerOwnedCallbackABI||r.DynamicTargetResolved||r.NilCallbackExecutionQualified||r.StartupAuthority||r.ApplicationAuthority||
        r.ReturnedReceiverDescriptor!=local.MethodClosure.ChildSourceProof.ReturnedReceiverDescriptors[0]{
        t.Fatalf("different actual checked private closure receipt/source/alias")
    }
    for _,method:=range []typedIRFocusedClosureFragmentBody{r.Root,r.Child}{
        if method.RustSymbol==""||!strings.HasPrefix(method.Rust,"pub fn "+method.RustSymbol+"(")||
            externalSHA([]byte(method.Rust))!=method.RustSHA256||!strings.Contains(method.Receiver.RustType,"crate::go_memory::Ptr<"){
            t.Fatal("different actual ordinary rendered method and ABI")
        }
    }
    if r.Root.Receiver!=r.Child.Receiver||len(r.Root.Params)!=2||len(r.Child.Params)!=1||
        r.Root.Params[0]!=r.Child.Params[0]||r.Root.Params[0].GoType!="uint8"||r.Root.Params[0].RustType!="u8"||
        len(r.Root.Results)!=1||r.Root.Results[0].GoType!="error"||r.Root.Results[0].RustType!="crate::go_interface::InterfaceValue"||
        !strings.Contains(r.Root.Params[1].RustType,"crate::go_callable::Func<")||
        !strings.Contains(r.Root.Params[1].RustType,"crate::go_interface::InterfaceValue")||
        len(r.Child.Results)!=1||!strings.Contains(r.Child.Results[0].RustType,"crate::go_memory::Slice<")||
        strings.Count(r.Root.Rust,".call_or(")!=2||!strings.Contains(r.Root.Rust,".is_nil()")||
        !strings.Contains(r.Root.Rust,"crate::"+r.PackageModule+"::"+r.Child.RustSymbol+"("){
        t.Fatal("different concrete callback/error/descriptor/method Rust ABI")
    }
    if externalSHA([]byte(r.TypesRust))!=r.TypesRustSHA256||len(r.Records)<3||len(r.MetadataOnlyTypes)!=1||
        r.MetadataOnlyTypes[0].CanonicalLenUses!=3||r.MetadataOnlyTypes[0].CanonicalMapLenUses!=0{
        t.Fatal("different full nominal record and canonical child len metadata")
    }
    named:=map[string]bool{}
    for _,row:=range r.Records{if row.GoOwner=="example.test/base"{named[row.GoType]=true}}
    for _,name:=range []string{"example.test/base.FragmentValue","example.test/base.FragmentEntry","example.test/base.FragmentOwner"}{
        if !named[name]{t.Fatalf("missing full checked nominal record %s",name)}
    }
    required:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),
        "go_interface.rs":typedIRInterfaceRuntime,"go_interface_std.rs":typedIRInterfaceStdRuntime}
    seen:=map[string]bool{}
    if len(r.RuntimeAssets)!=len(r.RuntimeSources){t.Fatal("different complete runtime asset roster")}
    for i,row:=range r.RuntimeSources{
        if seen[row.Path]||row.Source==""||externalSHA([]byte(row.Source))!=row.SHA256||
            row.Path!=r.RuntimeAssets[i].Path||row.SHA256!=r.RuntimeAssets[i].SHA256{t.Fatal("different exact runtime source receipt")}
        seen[row.Path]=true
        if fixed,ok:=required[row.Path];ok{
            if string(fixed)!=row.Source{t.Fatal("different embedded ordinary runtime asset")}
        }else if row.Path=="go_fmt_scalar.rs"{
            if !strings.HasPrefix(row.Source,typedIRFmtScalarRust)||!strings.Contains(row.Source,"const GO_SHORTEST_FLOAT_DBOX_TABLE:")||
                !strings.Contains(row.Source,"const GO_FMT_PRINT_RANGES:"){t.Fatal("incomplete materialized ordinary interface dependency")}
        }else if row.Path!="typed_ir_runtime.rs"||row.Source!=typedIRRustRuntime{t.Fatal("unproved runtime source asset")}
    }
    for path:=range required{if !seen[path]{t.Fatal("missing exact runtime source asset")}}
    if !seen["go_fmt_scalar.rs"]{t.Fatal("missing exact interface formatting dependency")}
    typedIRRunNeutralClosureRuntime(t,work,source,r)
}

func TestTypedIRFocusedClosureCanonicalErrorNilSite(t *testing.T){
    // Pure physical capability adversaries; the report test above
    // independently proves/lowers the actual source, not this fixture.
    errorType:=types.Universe.Lookup("error").Type()
    span:=IRSpan{File:1,Start:10,End:20}
    op:=IRInstr{Op:IRIsNil,Token:token.NEQ,Inputs:[]IRValueID{1},Results:[]IRValueID{2},Type:2,Span:span}
    f:=&IRFunction{Symbol:1,File:1,Entry:1,Values:[]IRValue{{},{ID:1,Type:1},{ID:2,Type:2}},
        Blocks:[]IRBlock{{},{ID:1,Instrs:[]IRInstr{op}}}}
    p:=&IRProgram{Types:[]IRType{{},{ID:1,Kind:IRTypeNamed,Go:errorType},{ID:2,Kind:IRTypeBasic,Basic:types.Bool,Go:types.Typ[types.Bool]}},
        funcBySymbol:map[IRSymbolID]*IRFunction{1:f}}
    n:=&typedIRFocusedClosureNilPredicate{program:p,frame:f,block:1,index:0,source:span,input:1,result:2,resultType:2}
    if !n.matches(p,f,1,0,op){t.Fatal("exact private canonical error nil site refused")}
    wrongFrame:=*f
    if n.matches(p,&wrongFrame,1,0,op)||n.matches(p,f,1,1,op){t.Fatal("different frame or instruction site admitted")}
    for _,wrong:=range []IRInstr{
        {Op:IRIsNil,Token:token.EQL,Inputs:[]IRValueID{1},Results:[]IRValueID{2},Type:2,Span:span},
        {Op:IRIsNil,Token:token.NEQ,Inputs:[]IRValueID{2},Results:[]IRValueID{2},Type:2,Span:span},
        {Op:IRIsNil,Token:token.NEQ,Inputs:[]IRValueID{1},Results:[]IRValueID{2},Type:2,Span:span,Spread:true},
    }{if n.matches(p,f,1,0,wrong){t.Fatal("different exact nil token/operand/metadata admitted")}}
    p.Types[1].Go=types.NewPointer(types.Typ[types.Int])
    if n.matches(p,f,1,0,op){t.Fatal("different actual non-error operand admitted")}
    p.Types[1].Go=errorType
    p.Types[2].Go=types.Typ[types.Int]
    if n.matches(p,f,1,0,op){t.Fatal("different actual nonboolean result admitted")}
    p.Types[2].Go=types.Typ[types.UntypedBool]
    if !n.matches(p,f,1,0,op){t.Fatal("actual checked untyped bool nil result refused")}
    p.Types[2].Go=types.Typ[types.Bool]
    ordinary:=irRustEmitter{p:p,fn:f,block:1,instructionIndex:0}
    if _,handled,e:=ordinary.interfaceInstruction(op);handled||e!=nil{t.Fatal("nil plan without private capability changed ordinary route")}
    emitter:=ordinary;emitter.focusedClosureNilPredicate=n
    text,handled,e:=emitter.interfaceInstruction(op)
    if e!=nil||!handled||!strings.Contains(text,".is_nil()")||!n.recheck(){t.Fatalf("different exact private nil render: %q %v",text,e)}
    if _,handled,e=emitter.interfaceInstruction(op);!handled||e==nil{t.Fatal("duplicate private nil render accepted")}
    f.Blocks[1].Instrs[0].Token=token.EQL
    if n.recheck(){t.Fatal("different actual final physical predicate accepted")}
}
