package compiler

import(
    "encoding/json"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const typedIRScalarSwitchBase=`package base
const Marker="base"`
const typedIRScalarSwitchNeutral=`package middle
var aCalls,bCalls int
func first(b []byte,at int) uint16{aCalls++;return uint16(b[at])+0x100}
func second(b []byte,at int) uint16{bCalls++;return uint16(b[at])+0x200}
func Probe(seed uint64,data []byte,at int,mode int) uint64{
 switch mode {
 case 2:return seed
 case 5:return (seed & 0xff00)|uint64(data[at])
 case 9:return (seed & 0xff0000)|uint64(first(data,at))<<8|uint64(second(data,at+1))
 default:return seed^uint64(second(data,at))
 }
}
func Observe(seed uint64,data []byte,at int,mode int)(v uint64,caught bool,a,b int){
 aCalls=0;bCalls=0
 defer func(){if recover()!=nil{v=0;caught=true};a=aCalls;b=bCalls}()
 v=Probe(seed,data,at,mode);return
}
`
const typedIRScalarSwitchNative=`package main
import("fmt";"bytes";"example.test/middle")
func main(){
 for _,c:=range []struct{label string;data []byte;at,mode int}{
 {"plain",[]byte{0x12,0x34,0x56},1,2},{"index",[]byte{0x12,0x34,0x56},1,5},
 {"two",[]byte{0x12,0x34,0x56},1,9},{"default",[]byte{0x12,0x34,0x56},1,-1},
 {"second-catch",[]byte{0x12,0x34},1,9},{"first-catch",[]byte{},0,9},
 {"index-catch",[]byte{},0,5},{"nil-inactive",nil,-99,2},{"nil-default",nil,0,44},
 {"subview",[]byte{0xbb,0xaa,0xcc}[1:2:2],0,5},
 }{old:=append([]byte(nil),c.data...);nilBefore,n,k:=c.data==nil,len(c.data),cap(c.data)
 v,caught,a,b:=middle.Observe(0x12345678,c.data,c.at,c.mode)
 fmt.Printf("%s|%016x|%t|%d|%d|%t\n",c.label,v,caught,a,b,bytes.Equal(old,c.data)&&(c.data==nil)==nilBefore&&len(c.data)==n&&cap(c.data)==k)}
}
`
const typedIRScalarSwitchExpected=`plain|0000000012345678|false|0|0|true
index|0000000000005634|false|0|0|true
two|0000000000353656|false|1|1|true
default|000000001234544c|false|0|1|true
second-catch|0000000000000000|true|1|1|true
first-catch|0000000000000000|true|1|0|true
index-catch|0000000000000000|true|0|0|true
nil-inactive|0000000012345678|false|0|0|true
nil-default|0000000000000000|true|0|1|true
subview|00000000000056aa|false|0|0|true
`
const typedIRScalarSwitchRust=`#![allow(dead_code,non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments)]
mod root;mod go_root_observation_abi; @RUNTIME@
use go_memory::Slice;
use std::cell::Cell;
thread_local!{static A:Cell<usize>=const{Cell::new(0)};static B:Cell<usize>=const{Cell::new(0)};}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut{
 fn @A@(b:Slice<u8>,at:i64)->u16{A.with(|c|c.set(c.get()+1));u16::from(b.index_place(at).load())+0x100}
 fn @B@(b:Slice<u8>,at:i64)->u16{B.with(|c|c.set(c.get()+1));u16::from(b.index_place(at).load())+0x200}
}
fn main(){
 std::panic::set_hook(Box::new(|_|{}));
 for (label,data,at,mode) in [
 ("plain",Slice::literal(vec![0x12,0x34,0x56]),1,2),("index",Slice::literal(vec![0x12,0x34,0x56]),1,5),
 ("two",Slice::literal(vec![0x12,0x34,0x56]),1,9),("default",Slice::literal(vec![0x12,0x34,0x56]),1,-1),
 ("second-catch",Slice::literal(vec![0x12,0x34]),1,9),("first-catch",Slice::literal(vec![]),0,9),
 ("index-catch",Slice::literal(vec![]),0,5),("nil-inactive",Slice::default(),-99,2),("nil-default",Slice::default(),0,44),
 ("subview",Slice::literal(vec![0xbb,0xaa,0xcc]).view(Some(1),Some(2),Some(2)),0,5),
 ]{A.with(|c|c.set(0));B.with(|c|c.set(0));let prior=(data.is_nil(),data.len(),data.cap(),data.to_vec());
 let got=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||root::@ROOT@::<Cut>(0x12345678,data.clone(),at,mode)));
 let (v,caught)=match got{Ok(v)=>(v,false),Err(_)=>(0,true)};
 let same=prior==(data.is_nil(),data.len(),data.cap(),data.to_vec());
 println!("{}|{:016x}|{}|{}|{}|{}",label,v,caught,A.with(|c|c.get()),B.with(|c|c.get()),same);
 }
}
`

// Exercise the actual checked source and ordinary physical frame directly.
// Each copied control is independently verifier-valid, then restored.
func TestTypedIRFocusedScalarSwitchPhysicalIdentity(t *testing.T){
    src:=strings.Replace(typedIRScalarSwitchNeutral,"package middle","package main",1)+
        "\nfunc main(){_=Probe(0,[]byte{1,2,3},0,9)}"
    p:=diagnosticCheckedCommand(t,src)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Probe"{if f!=nil{t.Fatal("duplicate actual switch")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing exact actual switch frame")}
    info:=p.SourcePackage(f.Package).Info;fn,ok:=info.Defs[f.Decl.Name].(*types.Func)
    if !ok{t.Fatal("missing exact checked switch source")}
    plan:=typedIRFocusedScalarSwitchAST(info,fn.Type().(*types.Signature),f.Body)
    if plan==nil{t.Fatal("actual generic switch source refused")}
    prove:=func()(*typedIRFocusedScalarSwitchProof,error){return typedIRFocusedScalarSwitchPhysical(p,b,f,info,plan)}
    good,e:=prove();if e!=nil||good==nil||len(good.Cases)!=4||len(good.Cuts)!=3||len(good.Reads)!=1{t.Fatalf("actual complete ordinary switch proof refused: %+v %v",good,e)}
    refuse:=func(label string,change,restore func()){
        t.Helper();change();ordinary:=verifyTypedIR(p);bad,err:=prove();restore();again,back:=prove()
        if ordinary!=nil||bad!=nil||err==nil||again==nil||back!=nil||verifyTypedIR(p)!=nil{t.Fatal("different verifier-valid scalar switch copied control",label,ordinary,err,back)}
    }
    probe:=&f.Blocks[good.Cases[0].Probe];oldT:=probe.Term
    targets:=append([]IRBlockID(nil),oldT.Targets...)
    refuse("branch-polarity",func(){probe.Term.Targets=[]IRBlockID{targets[1],targets[0]}},func(){probe.Term=oldT})
    eq:=good.Cases[0].Equal;var literal *IRInstr
    for k:=range probe.Instrs{op:=&probe.Instrs[k];if len(op.Results)==1&&op.Results[0]==eq{
        for j:=range probe.Instrs{r:=&probe.Instrs[j];if len(r.Results)==1&&r.Results[0]==op.Inputs[1]&&r.Op==IRConst{literal=r}}
    }}
    if literal==nil{t.Fatal("missing actual case literal")}
    oldConst:=literal.Constant
    refuse("case-constant",func(){literal.Constant=constant.MakeInt64(3)},func(){literal.Constant=oldConst})
    first,second:=good.Cuts[0],good.Cuts[1]
    a:=&f.Blocks[first.Block].Instrs[first.Instruction];z:=&f.Blocks[second.Block].Instrs[second.Instruction]
    if a.Symbol==z.Symbol||a.Instance==z.Instance||a.Type!=z.Type{t.Fatal("missing distinct same signature physical direct cuts")}
    saved:=*a
    refuse("cut-target",func(){a.Symbol=z.Symbol;a.Instance=z.Instance},func(){*a=saved})
    var indexAdd *IRInstr
    for k:=range f.Blocks[second.Block].Instrs{
        op:=&f.Blocks[second.Block].Instrs[k];if op.Op==IRBinary&&op.Token==token.ADD{if indexAdd!=nil{t.Fatal("duplicate actual argument addition")};indexAdd=op}
    }
    if indexAdd==nil{t.Fatal("missing actual source cut argument addition")}
    refuse("cut-argument",func(){indexAdd.Token=token.SUB},func(){indexAdd.Token=token.ADD})
    // Same-object alternate storage is not the canonical formal sample.
    var tagPlace *IRPlace
    for j:=1;j<len(f.Places);j++{if f.Places[j].Kind==IRPlaceSymbol&&f.Places[j].Symbol==f.Params[3]{tagPlace=&f.Places[j];break}}
    if tagPlace==nil{t.Fatal("missing exact saved tag storage")}
    oldSymbol:=tagPlace.Symbol;oldSymbols:=p.Symbols;oldGlobals:=p.Packages[f.Package].Globals;alt:=p.Symbols[oldSymbol]
    alt.ID=IRSymbolID(len(p.Symbols));alt.Global=true
    refuse("tag-canonical-formal",func(){p.Symbols=append(p.Symbols,alt);p.Packages[f.Package].Globals=append(p.Packages[f.Package].Globals,alt.ID);tagPlace.Symbol=alt.ID},
        func(){tagPlace.Symbol=oldSymbol;p.Symbols=oldSymbols;p.Packages[f.Package].Globals=oldGlobals})
}

func TestTypedIRFocusedScalarSwitchSourceRefusesAdjacent(t *testing.T){
    for _,change:=range []struct{from,to string}{{"case 2:","case at:"},{"case 2:return seed","case 2:seed++;return seed"},
        {"case 5:return (seed & 0xff00)|uint64(data[at])","case 5:return (seed & 0xff00)|uint64(data[at])<<at"},
        {"switch mode {","switch mode+1 {"}}{
        src:=strings.Replace(typedIRScalarSwitchNeutral,"package middle","package main",1)
        src=strings.Replace(src,change.from,change.to,1)+"\nfunc main(){_=Probe(0,[]byte{1,2,3},0,9)}"
        p:=diagnosticCheckedCommand(t,src)
        b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
        if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
        if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
        for _,f:=range p.Functions{if p.Symbols[f.Symbol].Name=="Probe"{
            info:=p.SourcePackage(f.Package).Info;fn:=info.Defs[f.Decl.Name].(*types.Func)
            if typedIRFocusedScalarSwitchAST(info,fn.Type().(*types.Signature),f.Body)!=nil{t.Fatal("unproved adjacent switch admitted",change)}
        }}
    }
}

// This is the executable acceptance, not a source-only gate: use the
// existing receiverless root-observation connector, exact typed cut
// ABI and ordinary renderer, then native once and Go-free Rust D/R.
func TestTypedIRFocusedScalarSwitchFreshNative(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRScalarSwitchBase,middle:typedIRScalarSwitchNeutral,
        main:`package main
import "example.test/middle"
func main(){_ = middle.Probe(0,[]byte{1,2,3},0,9)}
`})
    root:="go.func/v1:example.test/middle#Probe"
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
    args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
        "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
        "--archive-admission-focus",root,"--archive-admission-focus-root-observation","--archive-admission-focus-cut-fragment"}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
    log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
    raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private scalar switch source stop",got,string(raw))}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private switch fragment emitted application")}
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    a:=report.ArchiveAdmission
    if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusRootObservation||!a.DiagnosticFocusCutFragment||
        a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different private switch source scope")}
    ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootObservation
    if ir==nil||ir.Root!=root||ir.Status!="local_ir_observed"||ir.ReadOnlyScalarSwitch==nil||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Receipt==nil{t.Fatal("actual neutral checked scalar switch did not emit",ir)}
    r:=ir.Fragment.Receipt
    if r.ReadOnlyScalarSwitch==nil||len(r.ReadOnlyScalarSwitch.Cases)!=4||len(r.ReadOnlyScalarSwitch.Cuts)!=3||
        len(r.ReadOnlyScalarSwitch.Reads)!=1||len(r.Cuts)!=2||len(r.Params)!=4||r.Params[0].RustType!="u64"||
        r.Params[1].RustType!="crate::go_memory::Slice<u8>"||r.Params[2].RustType!="i64"||r.Params[3].RustType!="i64"||
        len(r.Results)!=1||r.Results[0].RustType!="u64"||len(r.Records)!=0||r.TypesRust!=""||r.MutableFormalIndex!=-1||
        r.CallerErrorParameter!=""||r.CallerErrorLoads!=0||r.RustSHA256!=externalSHA([]byte(r.Rust))||
        r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust))||r.StartupAuthority||r.ApplicationAuthority||
        r.ProviderAuthority||r.CutImplementationAuthority||r.ExecutionAuthority{t.Fatal("different exact scalar switch fragment receipt",r)}
    replacements:=[]string{"@ROOT@",r.RustSymbol};seen:=map[string]bool{}
    markers:=map[string]struct{marker string;calls int}{"go.func/v1:example.test/middle#first":{"@A@",1},"go.func/v1:example.test/middle#second":{"@B@",2}}
    for _,cut:=range r.Cuts{
        row:=markers[cut.Key];if row.marker==""||seen[row.marker]||cut.Calls!=row.calls||!cut.NeedsIndependentImplementation||
            len(cut.Params)!=2||cut.Params[0].RustType!="crate::go_memory::Slice<u8>"||cut.Params[1].RustType!="i64"||len(cut.Results)!=1||cut.Results[0].RustType!="u16"{t.Fatal("different exact switch cut",cut)}
        seen[row.marker]=true;replacements=append(replacements,row.marker,cut.RustName)
    }
    files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_root_observation_abi.rs":[]byte(r.CutTraitRust)}
    rt:="";for _,item:=range r.RuntimeSources{
        if files[item.Path]!=nil||item.SHA256!=externalSHA([]byte(item.Source)){t.Fatal("different exact switch runtime source",item.Path)}
        switch item.Path{case "go_memory.rs":rt+="mod go_memory; ";case "typed_ir_runtime.rs":rt+="mod typed_ir_runtime; ";default:t.Fatal("unexpected switch runtime source",item.Path)}
        files[item.Path]=[]byte(item.Source)
    }
    if files["go_memory.rs"]==nil{t.Fatal("missing actual ordinary memory runtime")}
    replacements=append(replacements,"@RUNTIME@",rt)
    driver:=strings.NewReplacer(replacements...).Replace(typedIRScalarSwitchRust)
    if strings.Contains(driver,"@"){t.Fatal("unresolved actual switch ABI")}
    files["main.rs"]=[]byte(driver)
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-scalar-switch-runtime");if q==nil{return}
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRScalarSwitchBase),
        "middle/middle.go":[]byte(typedIRScalarSwitchNeutral),"cmd/neutral/main.go":[]byte(typedIRScalarSwitchNative)},nil,[]string{"switch"},map[string]string{"switch":typedIRScalarSwitchExpected})
    q.runFragment(t,"switch",files)
}
