package compiler

import (
    "encoding/json"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveRootCutScalarReturn(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    const source=`package base
type Sample struct{Left,Right []byte; Marker int}
func readAt(p []byte,off int)int{return int(p[off])+len(p)+cap(p)}
func(s *Sample) LeftRead()int{return readAt(s.Left,0)}
func(s *Sample) RightRead()int{return readAt(s.Right,2)}
func(s *Sample) Dynamic(off int)int{return readAt(s.Left,off)}
func(s *Sample) Computed()int{return readAt(s.Left,1+1)}
func(s *Sample) Added()int{return readAt(s.Left,0)+1}
func(s *Sample) Saved()int{v:=readAt(s.Left,0);return v}
func New()*Sample{return &Sample{Left:[]byte{1},Right:[]byte{2,3,4}}}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){_=base.New().LeftRead()}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(method string)*typedIRArchiveRootCutIRReport{
        t.Helper()
        root:="go.method/v1:example.test/base#Sample."+method
        out,diagnostic:=filepath.Join(work,method+"-out"),filepath.Join(work,method+".json")
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostic,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
        log,e:=os.Create(filepath.Join(work,method+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,method+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{
            t.Fatalf("different actual source-only stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private scalar cut emitted ordinary project")}
        raw,e=os.ReadFile(diagnostic);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
            !admission.DiagnosticFocusCutLocalIR||!admission.DiagnosticFocusCutFragment||!admission.DiagnosticFocusCutsOnlyStop||
            admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||report.NormalFailure!=reject||report.Stage!="source"||
            report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("root cut acquired ordinary graph/emission authority")}
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{t.Fatal("missing actual checked scalar cut source")}
        return checked.FocusedSourceCalls.RootCutLocalIR
    }
    for _,row:=range []struct{method,field,offset string;ordinal int}{{"LeftRead","Left","0",0},{"RightRead","Right","2",1}}{
        ir:=run(row.method)
        if ir==nil||ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||len(ir.Calls)!=1||
            ir.Blocks!=1||ir.Instructions!=4||ir.Values!=4||ir.Places!=3||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.ScalarCutResult==nil{
            t.Fatalf("different actual direct scalar cut fragment %s: %+v",row.method,ir)}
        frag:=ir.Fragment;proof:=frag.ScalarCutResult
        if proof.FieldName!=row.field||proof.FieldOrdinal!=row.ordinal||proof.OffsetConstant!=row.offset||proof.ReturnValue!=ir.Returns[0].Inputs[0]||
            proof.ReturnValue!=ir.Calls[0].Results[0]||proof.CutSymbol!=ir.Calls[0].Symbol||proof.CutInstance!=ir.Calls[0].Instance||
            !frag.FullRootControl||frag.FullGoLayout||frag.CutImplementationAuthority||frag.ApplicationAuthority||frag.ErrorNilnessOnly||
            len(frag.Cuts)!=1||frag.Cuts[0].Receiver!=nil||!frag.Cuts[0].NeedsIndependentImplementation||frag.Cuts[0].Calls!=1||
            len(frag.Writes)!=0||len(frag.Results)!=1||frag.Results[0].RustType!="i64"||len(frag.Params)!=0||
            frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.TypesRustSHA256!=externalSHA([]byte(frag.TypesRust))||
            frag.CutTraitSHA256!=externalSHA([]byte(frag.CutTraitRust)){t.Fatal("different exact direct scalar result source receipt")}
        typedIRNeutralRootCutScalarRuntime(t,work,source,row.method,frag)
    }
    for _,method:=range []string{"Dynamic","Computed","Added","Saved"}{
        ir:=run(method)
        if ir!=nil&&ir.Fragment!=nil&&ir.Fragment.ScalarCutResult!=nil{t.Fatal("unproved adjacent scalar direct cut accepted",method)}
    }
}

func typedIRNeutralRootCutScalarRuntime(t *testing.T,work,module,method string,frag *typedIRFocusedRootCutFragmentReceipt){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"root-scalar-"+method)
    if q==nil{return}
    var record *typedIRFocusedRootCutRecord
    for i:=range frag.Records{row:=&frag.Records[i];if row.GoType=="example.test/base.Sample"{if record!=nil{t.Fatal("duplicate receiver record")};record=row}}
    if record==nil||len(record.Fields)!=3||frag.Receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+record.RustName+">"{t.Fatal("different complete checked neutral receiver record")}
    fields:=map[string]string{}
    for _,field:=range record.Fields{if field.RustName==""||field.RustType==""{t.Fatal("omitted complete neutral receiver field")};fields[field.GoName]=field.RustName}
    cut:=frag.Cuts[0]
    if len(cut.Params)!=2||cut.Params[0].RustType!="crate::go_memory::Slice<u8>"||cut.Params[1].RustType!="i64"||
        len(cut.Results)!=1||cut.Results[0].RustType!="i64"{t.Fatal("different exact neutral explicit cut ABI")}
    const native=`package main
import("fmt";"example.test/base")
func main(){
 backing:=[]byte{7,8,9,10}
 a:=&base.Sample{Left:backing[1:3],Right:[]byte{21,22,23,24},Marker:5}
 b:=&base.Sample{Left:[]byte{4},Right:[]byte{31,32,33},Marker:6}
 alias:=a
 fmt.Printf("initial|%d|%d\n",a.@METHOD@(),b.@METHOD@())
 a.Left[0]=19;a.Right[2]=42;a.Marker=33
 fmt.Printf("changed|%d|%d|%d\n",a.@METHOD@(),alias.@METHOD@(),b.@METHOD@())
 fmt.Printf("state|%t|%d|%d|%d|%d|%d|%d|%d\n",a==alias&&a!=b,len(a.Left),cap(a.Left),len(a.Right),cap(a.Right),backing[1],a.Right[2],a.Marker)
}
`
    expected:="initial|13|6\nchanged|24|24|6\nstate|true|2|3|4|4|19|42|33\n"
    if method=="RightRead"{expected="initial|31|39\nchanged|50|50|39\nstate|true|2|3|4|4|19|42|33\n"}
    label:="root-"+method
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"sample.go":[]byte(module),
        "cmd/neutral/main.go":[]byte(strings.ReplaceAll(native,"@METHOD@",method))},nil,[]string{label},map[string]string{label:expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
@EXTRA@
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@RECORD@;
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts {
 fn @CUT@(data:Slice<u8>,off:i64)->i64{data.to_vec()[off as usize] as i64+data.len()+data.cap()}
}
fn main(){
 let backing=Slice::literal(vec![7u8,8,9,10]);
 let a=Ptr::new(@RECORD@{@LEFT@:backing.view(Some(1),Some(3),None),@RIGHT@:Slice::literal(vec![21u8,22,23,24]),@MARKER@:5});
 let b=Ptr::new(@RECORD@{@LEFT@:Slice::literal(vec![4u8]),@RIGHT@:Slice::literal(vec![31u8,32,33]),@MARKER@:6});
 let alias=a.clone();
 println!("initial|{}|{}",root::@SYMBOL@::<Cuts>(a.clone()),root::@SYMBOL@::<Cuts>(b.clone()));
 let mut p=a.deref_place().load();p.@LEFT@.set(0,19);p.@RIGHT@.set(2,42);p.@MARKER@=33;a.deref_place().store(p);
 println!("changed|{}|{}|{}",root::@SYMBOL@::<Cuts>(a.clone()),root::@SYMBOL@::<Cuts>(alias.clone()),root::@SYMBOL@::<Cuts>(b.clone()));
 let p=a.deref_place().load();
 println!("state|{}|{}|{}|{}|{}|{}|{}|{}",a.same(&alias)&&!a.same(&b),p.@LEFT@.len(),p.@LEFT@.cap(),p.@RIGHT@.len(),p.@RIGHT@.cap(),backing.to_vec()[1],p.@RIGHT@.to_vec()[2],p.@MARKER@);
}
`
    files:=map[string][]byte{"root.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust),"go_root_cut_abi.rs":[]byte(frag.CutTraitRust)}
    extra:=""
    expectedAssets:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime)}
    if strings.Contains(frag.Rust,"crate::go_callable::"){expectedAssets["go_callable.rs"]=typedIRCallableRuntime();extra+="mod go_callable;\n"}
    if len(frag.RuntimeAssets)!=len(expectedAssets){t.Fatal("different exact scalar root runtime roster")}
    for _,row:=range frag.RuntimeAssets{raw,ok:=expectedAssets[row.Path];if !ok||files[row.Path]!=nil||externalSHA(raw)!=row.SHA256{t.Fatal("different exact scalar root runtime asset")};files[row.Path]=raw}
    files["main.rs"]=[]byte(strings.NewReplacer("@RECORD@",record.RustName,"@SYMBOL@",frag.RustSymbol,"@CUT@",cut.RustName,"@LEFT@",fields["Left"],"@RIGHT@",fields["Right"],"@MARKER@",fields["Marker"],"@EXTRA@",extra).Replace(driver))
    q.runFragment(t,label,files)
}

func TestTypedIRFocusedRootCutScalarPhysicalIdentity(t *testing.T){
    const source=`package main
type Sample struct{Left,Right []byte}
func readAt(p []byte,off int)int{return int(p[off])}
func(s *Sample) Probe()int{return readAt(s.Left,0)}
func main(){println((&Sample{[]byte{1},[]byte{2}}).Probe())}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Probe"{if f!=nil{t.Fatal("duplicate actual root")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked scalar root")}
    info:=p.SourcePackage(f.Package).Info;sig:=info.Defs[f.Decl.Name].(*types.Func).Type().(*types.Signature)
    plan:=typedIRFocusedRootCutScalarAST(info,sig,f.Body);if plan==nil{t.Fatal("actual source scalar cut refused")}
    prove:=func()(*typedIRFocusedRootCutScalarResult,error){return typedIRFocusedRootCutScalarPhysical(p,b,f,info,plan)}
    proof,e:=prove();if e!=nil||proof==nil{t.Fatalf("actual direct scalar cut physical proof: %+v %v",proof,e)}
    reject:=func(label string,mutate,restore func()){
        t.Helper();mutate();verr:=verifyTypedIR(p);copied,err:=prove();restore()
        good,restoreErr:=prove()
        if verr!=nil||copied!=nil||err==nil||good==nil||restoreErr!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid scalar cut copy not refused/restored",label,verr)}
    }
    field:=&f.Places[proof.FieldPlace];originalField:=field.Field
    reject("same type adjacent byte field",func(){field.Field=[]int{1}},func(){field.Field=originalField})
    offset:=&f.Blocks[1].Instrs[2];originalConstant:=offset.Constant
    reject("same type literal offset",func(){offset.Constant=constant.MakeInt64(1)},func(){offset.Constant=originalConstant})
    term:=&f.Blocks[1].Term;saved:=term.Inputs
    reject("same type offset instead of cut result",func(){term.Inputs=[]IRValueID{proof.OffsetValue}},func(){term.Inputs=saved})
}
