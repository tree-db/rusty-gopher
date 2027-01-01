package compiler

import (
    "encoding/json"
    "go/ast"
    "go/constant"
    "go/types"
    "go/token"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveRootCutGuardedBoolReturn(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    const source=`package base
type Kind uint16
const Good Kind=4
const OtherGood Kind=7
const Mask uint16=64
const OtherMask uint16=2
var Calls int
type Sample struct{Kind,Other Kind; FlagsValue uint16}
func(s *Sample) Flags()uint16{Calls++;return s.FlagsValue}
func(s *Sample) Check()bool{if s.Kind!=Good{return false};return s.Flags()&Mask!=0}
func(s *Sample) CheckOther()bool{if s.Other!=OtherGood{return false};return s.Flags()&OtherMask!=0}
func(s *Sample) CheckParen()bool{if s.Kind!=Good{return false};return (s.Flags)()&Mask!=0}
func(s *Sample) Wrong()bool{if s.Kind==Good{return false};return s.Flags()&Mask!=0}
func(s *Sample) Extra()bool{if s.Kind!=Good{return false};return s.Flags()&s.Flags()!=0}
func New()*Sample{return &Sample{Kind:Good,Other:OtherGood,FlagsValue:Mask}}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){_=base.New().Check()}\n",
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
    for _,row:=range []struct{method,field,compared,mask string;ordinal int}{{"Check","Kind","4","64",0},{"CheckOther","Other","7","2",1},{"CheckParen","Kind","4","64",0}}{
        ir:=run(row.method)
        if ir==nil||ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||len(ir.Calls)!=1||
            ir.Blocks!=4||ir.Instructions!=12||ir.Values!=12||ir.Places!=4||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.GuardedBoolResult==nil{
            t.Fatalf("different actual guarded Boolean cut fragment %s: %+v",row.method,ir)}
        frag:=ir.Fragment;proof:=frag.GuardedBoolResult
        if proof.FieldName!=row.field||proof.FieldOrdinal!=row.ordinal||proof.ComparedConstant!=row.compared||proof.MaskConstant!=row.mask||
            proof.CutResult!=ir.Calls[0].Results[0]||proof.CutSymbol!=ir.Calls[0].Symbol||proof.CutInstance!=ir.Calls[0].Instance||
            proof.MethodValue!=ir.Calls[0].MethodValue||proof.MethodReceiver!=ir.Calls[0].ReceiverValue||
            !frag.FullRootControl||frag.FullGoLayout||frag.CutImplementationAuthority||frag.ApplicationAuthority||frag.ErrorNilnessOnly||
            len(frag.Cuts)!=1||frag.Cuts[0].Receiver==nil||!frag.Cuts[0].NeedsIndependentImplementation||frag.Cuts[0].Calls!=1||
            len(frag.Writes)!=0||len(frag.Results)!=1||frag.Results[0].RustType!="bool"||len(frag.Params)!=0||
            frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.TypesRustSHA256!=externalSHA([]byte(frag.TypesRust))||
            frag.CutTraitSHA256!=externalSHA([]byte(frag.CutTraitRust)){t.Fatal("different exact guarded Boolean result source receipt")}
        typedIRNeutralRootCutGuardedRuntime(t,work,source,row.method,row.field,row.compared,row.mask,frag)
    }
    for _,method:=range []string{"Wrong","Extra"}{
        ir:=run(method)
        if ir!=nil&&ir.Fragment!=nil&&ir.Fragment.GuardedBoolResult!=nil{t.Fatal("unproved adjacent guarded cut accepted",method)}
    }
}

func typedIRNeutralRootCutGuardedRuntime(t *testing.T,work,module,method,field,compared,mask string,frag *typedIRFocusedRootCutFragmentReceipt){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"root-guarded-"+method)
    if q==nil{return}
    var record *typedIRFocusedRootCutRecord
    for i:=range frag.Records{row:=&frag.Records[i];if row.GoType=="example.test/base.Sample"{if record!=nil{t.Fatal("duplicate receiver record")};record=row}}
    if record==nil||len(record.Fields)!=3||frag.Receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+record.RustName+">"{t.Fatal("different complete checked neutral receiver record")}
    fields:=map[string]string{}
    for _,row:=range record.Fields{if row.RustName==""||row.RustType==""{t.Fatal("omitted complete neutral receiver field")};fields[row.GoName]=row.RustName}
    cut:=frag.Cuts[0]
    if cut.Receiver==nil||cut.Receiver.RustType!=frag.Receiver.RustType||len(cut.Params)!=0||len(cut.Results)!=1||cut.Results[0].RustType!="u16"{t.Fatal("different exact guarded cut ABI")}
    const native=`package main
import("fmt";"example.test/base")
func main(){
 a:=&base.Sample{Kind:4,Other:7,FlagsValue:@MASK@}
 b:=&base.Sample{Kind:0,Other:0,FlagsValue:@MASK@}
 alias:=a
 fmt.Printf("%t|%d\n",a.@METHOD@(),base.Calls)
 fmt.Printf("%t|%d\n",b.@METHOD@(),base.Calls)
 a.FlagsValue=0
 fmt.Printf("%t|%d\n",alias.@METHOD@(),base.Calls)
 a.FlagsValue=128
 fmt.Printf("%t|%d\n",alias.@METHOD@(),base.Calls)
 b.@FIELD@=@COMPARED@
 fmt.Printf("%t|%d\n",b.@METHOD@(),base.Calls)
 a.@FIELD@=0
 fmt.Printf("%t|%d|%t\n",alias.@METHOD@(),base.Calls,a==alias&&a!=b)
}
`
    expected:="true|1\nfalse|1\nfalse|2\nfalse|3\ntrue|4\nfalse|4|true\n"
    label:="guarded-"+method
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"sample.go":[]byte(module),
        "cmd/neutral/main.go":[]byte(strings.NewReplacer("@METHOD@",method,"@FIELD@",field,"@COMPARED@",compared,"@MASK@",mask).Replace(native))},nil,[]string{label},map[string]string{label:expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_root_cut_abi;
mod go_callable;
mod root;
use go_memory::Ptr;
use go_memory_types::@RECORD@;
use std::sync::atomic::{AtomicUsize,Ordering};
static CALLS:AtomicUsize=AtomicUsize::new(0);
fn calls()->usize{CALLS.load(Ordering::Relaxed)}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts {
 fn @CUT@(receiver:Ptr<@RECORD@>)->u16{CALLS.fetch_add(1,Ordering::Relaxed);receiver.deref_place().load().@FLAGS@}
}
fn main(){
 let a=Ptr::new(@RECORD@{@KIND@:4,@OTHER@:7,@FLAGS@:@MASK@});
 let b=Ptr::new(@RECORD@{@KIND@:0,@OTHER@:0,@FLAGS@:@MASK@});
 let alias=a.clone();
 println!("{}|{}",root::@SYMBOL@::<Cuts>(a.clone()),calls());
 println!("{}|{}",root::@SYMBOL@::<Cuts>(b.clone()),calls());
 let mut p=a.deref_place().load();p.@FLAGS@=0;a.deref_place().store(p);
 println!("{}|{}",root::@SYMBOL@::<Cuts>(alias.clone()),calls());
 let mut p=a.deref_place().load();p.@FLAGS@=128;a.deref_place().store(p);
 println!("{}|{}",root::@SYMBOL@::<Cuts>(alias.clone()),calls());
 let mut p=b.deref_place().load();p.@FIELD@=@COMPARED@;b.deref_place().store(p);
 println!("{}|{}",root::@SYMBOL@::<Cuts>(b.clone()),calls());
 let mut p=a.deref_place().load();p.@FIELD@=0;a.deref_place().store(p);
 println!("{}|{}|{}",root::@SYMBOL@::<Cuts>(alias.clone()),calls(),a.same(&alias)&&!a.same(&b));
}
`
    files:=map[string][]byte{"root.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust),"go_root_cut_abi.rs":[]byte(frag.CutTraitRust)}
    expectedAssets:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime()}
    if len(frag.RuntimeAssets)!=len(expectedAssets){t.Fatal("different exact guarded root runtime roster")}
    for _,row:=range frag.RuntimeAssets{raw,ok:=expectedAssets[row.Path];if !ok||files[row.Path]!=nil||externalSHA(raw)!=row.SHA256{t.Fatal("different exact guarded root runtime asset")};files[row.Path]=raw}
    files["main.rs"]=[]byte(strings.NewReplacer("@RECORD@",record.RustName,"@SYMBOL@",frag.RustSymbol,"@CUT@",cut.RustName,"@KIND@",fields["Kind"],"@OTHER@",fields["Other"],"@FLAGS@",fields["FlagsValue"],"@FIELD@",fields[field],"@COMPARED@",compared,"@MASK@",mask).Replace(driver))
    q.runFragment(t,label,files)
}

func TestTypedIRFocusedRootCutGuardedPhysicalIdentity(t *testing.T){
    const source=`package main
type Kind uint16
const good Kind=4
const mask uint16=64
type Sample struct{Kind,Other Kind;FlagsValue uint16}
func(s *Sample) Flags()uint16{return s.FlagsValue}
func(s *Sample) Probe()bool{if s.Kind!=good{return false};return s.Flags()&mask!=0}
func main(){println((&Sample{good,0,mask}).Probe())}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Probe"{if f!=nil{t.Fatal("duplicate actual root")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked guarded root")}
    info:=p.SourcePackage(f.Package).Info;sig:=info.Defs[f.Decl.Name].(*types.Func).Type().(*types.Signature)
    plan:=typedIRFocusedRootCutGuardedAST(info,sig,f.Body);if plan==nil{t.Fatal("actual source guarded cut refused")}
    prove:=func()(*typedIRFocusedRootCutGuardedResult,error){return typedIRFocusedRootCutGuardedPhysical(p,b,f,info,plan)}
    proof,e:=prove();if e!=nil||proof==nil{t.Fatalf("actual guarded cut physical proof: %+v %v",proof,e)}
    reject:=func(label string,mutate,restore func()){
        t.Helper();mutate();verr:=verifyTypedIR(p);copied,err:=prove();restore()
        good,restoreErr:=prove()
        if verr!=nil||copied!=nil||err==nil||good==nil||restoreErr!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid guarded cut copy not refused/restored",label,verr)}
    }
    field:=&f.Places[proof.FieldPlace];originalField:=field.Field
    reject("same type adjacent guarded field",func(){field.Field=[]int{1}},func(){field.Field=originalField})
    entry:=&f.Blocks[proof.Entry];guard:=&entry.Instrs[2];originalConstant:=guard.Constant
    reject("same type guard constant",func(){guard.Constant=constant.MakeUint64(5)},func(){guard.Constant=originalConstant})
    targets:=entry.Term.Targets
    reject("swapped true and false branch",func(){entry.Term.Targets=[]IRBlockID{targets[1],targets[0]}},func(){entry.Term.Targets=targets})
    early:=&f.Blocks[proof.TrueReturn].Instrs[0];savedEarly:=early.Constant
    reject("same type early true",func(){early.Constant=constant.MakeBool(true)},func(){early.Constant=savedEarly})
    body:=&f.Blocks[proof.BodyReturn];maskOp:=&body.Instrs[3];savedMask:=maskOp.Constant
    reject("same type mask",func(){maskOp.Constant=constant.MakeUint64(128)},func(){maskOp.Constant=savedMask})
    and:=&body.Instrs[4];savedAnd:=and.Token
    reject("same type bitwise OR",func(){and.Token=token.OR},func(){and.Token=savedAnd})
    neq:=&body.Instrs[6];savedNeq:=neq.Token
    reject("same type final equality",func(){neq.Token=token.EQL},func(){neq.Token=savedNeq})
}

func TestTypedIRFocusedRootCutGuardedParenthesizedCalleeSourceGeometry(t *testing.T){
    // The checked ordinary lowering is the authority for the full
    // sampled callee geometry, independent of the identifier Place.
    const template=`package main
type Kind uint16
const good Kind=4
const mask uint16=64
type Sample struct{Kind,Other Kind;FlagsValue uint16}
func(s *Sample) Flags()uint16{return s.FlagsValue}
func(s *Sample) Probe()bool{if s.Kind!=good{return false};return @CALLEE@()&mask!=0}
func main(){println((&Sample{good,0,mask}).Probe())}
`
    for _,row:=range []struct{label,callee string;parenthesized bool}{{"ordinary","s.Flags",false},{"parenthesized","(s.Flags)",true}}{
        t.Run(row.label,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,strings.ReplaceAll(template,"@CALLEE@",row.callee))
            b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            var f *IRFunction
            for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Probe"{if f!=nil{t.Fatal("duplicate actual root")};f=candidate}}
            if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked guarded root")}
            info:=p.SourcePackage(f.Package).Info;sig:=info.Defs[f.Decl.Name].(*types.Func).Type().(*types.Signature)
            plan:=typedIRFocusedRootCutGuardedAST(info,sig,f.Body);if plan==nil{t.Fatal("actual guarded source matcher refused before geometry")}
            _,paren:=plan.call.Fun.(*ast.ParenExpr)
            if paren!=row.parenthesized||ast.Unparen(plan.call.Fun)!=plan.method{t.Fatal("different exact checked callee source expression")}
            full,selector,ident:=p.SpanNode(plan.call.Fun),p.SpanNode(plan.method),p.SpanNode(plan.methodRecv)
            if full.File!=selector.File||selector.File!=ident.File||ident.Start!=selector.Start||ident.End>=selector.End||
                (row.parenthesized&&(full.Start+1!=selector.Start||full.End!=selector.End+1))||(!row.parenthesized&&full!=selector){t.Fatal("different exact source callee/selector/identifier geometry")}
            var method,receiver *IRInstr
            for i:=1;i<len(f.Blocks);i++{for j:=range f.Blocks[i].Instrs{
                op:=&f.Blocks[i].Instrs[j]
                if op.Op==IRMethodRef{if method!=nil{t.Fatal("duplicate actual sampled method")};method=op}
            }}
            if method==nil||len(method.Inputs)!=1||len(method.Results)!=1||method.Span!=full||
                f.Values[method.Results[0]].Span!=full{t.Fatal("different actual bound method full callee sample")}
            sampled:=method.Inputs[0]
            for i:=1;i<len(f.Blocks);i++{for j:=range f.Blocks[i].Instrs{
                op:=&f.Blocks[i].Instrs[j]
                if len(op.Results)==1&&op.Results[0]==sampled{if receiver!=nil{t.Fatal("duplicate actual method receiver producer")};receiver=op}
            }}
            if receiver==nil||receiver.Op!=IRLoad||receiver.Span!=full||f.Values[sampled].Span!=full||len(receiver.Places)!=1{t.Fatal("different actual full callee receiver sample")}
            place:=f.Places[receiver.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol!=f.Receiver||place.Span!=ident||b.locals[f.Instance][sig.Recv()]!=place.Symbol{t.Fatal("different exact checked receiver identifier place")}
            proof,err:=typedIRFocusedRootCutGuardedPhysical(p,b,f,info,plan)
            if proof==nil||err!=nil{t.Fatalf("actual complete guarded physical control refused: %+v %v",proof,err)}
            if row.parenthesized{
                // The ordinary verifier permits same-typed span metadata
                // copies. The former inner-only sample must still refuse.
                oldMethod,oldReceiver:=method.Span,receiver.Span
                methodValue,receiverValue:=method.Results[0],receiver.Results[0]
                oldMethodValue,oldReceiverValue:=f.Values[methodValue].Span,f.Values[receiverValue].Span
                method.Span=selector;receiver.Span=selector
                f.Values[methodValue].Span=selector;f.Values[receiverValue].Span=selector
                verr:=verifyTypedIR(p);bad,proofErr:=typedIRFocusedRootCutGuardedPhysical(p,b,f,info,plan)
                method.Span=oldMethod;receiver.Span=oldReceiver
                f.Values[methodValue].Span=oldMethodValue;f.Values[receiverValue].Span=oldReceiverValue
                restored,restoreErr:=typedIRFocusedRootCutGuardedPhysical(p,b,f,info,plan)
                if verr!=nil||bad!=nil||proofErr==nil||restored==nil||restoreErr!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid copied inner-only callee samples not refused and restored",verr)}
            }
        })
    }
}
