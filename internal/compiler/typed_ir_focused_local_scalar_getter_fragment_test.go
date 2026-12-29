package compiler

import (
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveFocusedScalarGetterFragment(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    const source=`package base
type Sample struct{LeftValue,RightValue int; Mark bool; Payload []byte}
func(s *Sample) Left()int{return s.LeftValue}
func(s *Sample) Right()int{return s.RightValue}
func(s *Sample) Flag()bool{return s.Mark}
func(s *Sample) Changed()int{s.LeftValue++;return s.LeftValue}
func(s *Sample) Sum()int{return s.LeftValue+s.RightValue}
func(s Sample) Value()int{return s.LeftValue}
func(s *Sample) WithArg(x int)int{return s.LeftValue}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseMembers:[]archiveTestMember{{"scalar_getter.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(method string)*typedIRArchiveDiagnosticLocalBodyReport{
        t.Helper()
        out,diagnostics:=filepath.Join(work,method),filepath.Join(work,method+".json")
        root:="go.method/v1:example.test/base#Sample."+method
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-local-body","--archive-admission-local-fragment"}
        log,e:=os.Create(filepath.Join(work,method+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,method+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source-only stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private scalar getter emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
            !admission.DiagnosticLocalBody||!admission.DiagnosticLocalFragment||report.NormalFailure!=reject||
            report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
            t.Fatal("source-only getter route acquired ordinary graph authority")}
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{t.Fatal("missing actual checked getter source")}
        return checked.FocusedSourceCalls.LocalBody
    }
    for _,row:=range []struct{method,field,typ,rust,other string;ordinal int}{{"Left","LeftValue","int","i64","RightValue",0},{"Right","RightValue","int","i64","LeftValue",1},{"Flag","Mark","bool","bool","",2}}{
        local:=run(row.method)
        if local==nil||local.Status!="local_ir_checked"||local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||
            local.Fragment==nil||local.Fragment.Status!="fragment_rendered"||local.Fragment.ScalarGetterReceipt==nil{
            t.Fatalf("different actual scalar getter source fragment %s: %+v",row.method,local)}
        frag:=local.Fragment.ScalarGetterReceipt
        r,p:=frag.Render,frag.Proof
        if len(r.Params)!=0||len(r.Results)!=1||r.Results[0].RustType!=row.rust||p.FieldOrdinal!=row.ordinal||p.FieldName!=row.field||p.FieldType!=row.typ||
            p.ReceiverSymbol!=local.Receiver.Symbol||p.FieldValue==0||p.ReturnValue!=p.FieldValue||!p.FieldSource.Known||
            frag.StartupAuthority||frag.ApplicationAuthority||frag.PanicIdentityAuthority||frag.GoLayoutAuthority||
            r.RustSHA256!=externalSHA([]byte(r.Rust))||len(r.RuntimeAssets)!=1||r.RuntimeAssets[0].Path!="go_memory.rs"||
            r.RuntimeAssets[0].SHA256!=externalSHA([]byte(genericMemoryRuntime)){
            t.Fatalf("different exact actual getter receipt %s",row.method)}
        if row.other!=""{typedIRNeutralScalarGetterRuntime(t,work,source,row.method,row.field,row.other,&r)}
    }
    for _,method:=range []string{"Changed","Sum","Value","WithArg"}{
        local:=run(method)
        if local!=nil&&local.Fragment!=nil&&local.Fragment.ScalarGetterReceipt!=nil{t.Fatal("unproved adjacent scalar getter admitted",method)}
    }
}

func typedIRNeutralScalarGetterRuntime(t *testing.T,work,module,method,selected,other string,r *typedIRFocusedMethodFragmentRenderData){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"scalar-getter-"+method)
    if q==nil{return}
    var record *typedIRFocusedMethodFragmentRecord
    for i:=range r.Records{item:=&r.Records[i];if item.GoType=="example.test/base.Sample"{if record!=nil{t.Fatal("duplicate exact receiver record")};record=item}}
    if record==nil||len(record.Fields)!=4||r.Receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+record.RustName+">"{t.Fatal("different exact getter record ABI")}
    fields:=map[string]string{}
    for _,field:=range record.Fields{fields[field.GoName]=field.RustName}
    const native=`package main
import("fmt";"example.test/base")
func main(){
 a:=&base.Sample{LeftValue:7,RightValue:13,Mark:true,Payload:[]byte{2,3}}
 b:=&base.Sample{LeftValue:11,RightValue:17,Payload:[]byte{4}}
 alias:=a
 fmt.Printf("initial|%d|%d\n",a.@METHOD@(),b.@METHOD@())
 a.@OTHER@=31
 fmt.Printf("other|%d\n",a.@METHOD@())
 a.@SELECTED@=29
 fmt.Printf("selected|%d|%d|%d\n",a.@METHOD@(),alias.@METHOD@(),b.@METHOD@())
 fmt.Printf("state|%t|%d|%d|%t|%d|%d\n",a==alias&&a!=b,a.LeftValue,a.RightValue,a.Mark,a.Payload[0],a.Payload[1])
 caught:=func()(caught bool){ defer func(){caught=recover()!=nil}(); var absent *base.Sample; _=absent.@METHOD@();return false}()
 fmt.Printf("nil-caught|%t\n",caught)
}`
    a,b,left,right:="7","11","29","31"
    if method=="Right"{a,b,left,right="13","17","31","29"}
    expected:="initial|"+a+"|"+b+"\nother|"+a+"\nselected|29|29|"+b+"\nstate|true|"+left+"|"+right+"|true|2|3\nnil-caught|true\n"
    label:="getter-"+method
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"sample.go":[]byte(module),
        "cmd/neutral/main.go":[]byte(strings.NewReplacer("@METHOD@",method,"@SELECTED@",selected,"@OTHER@",other).Replace(native))},nil,[]string{label},map[string]string{label:expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod getter;
use go_memory::{Ptr,Slice};
use go_memory_types::@RECORD@;
fn main(){
 let a=Ptr::new(@RECORD@{@LEFT@:7,@RIGHT@:13,@FLAG@:true,@PAYLOAD@:Slice::literal(vec![2u8,3])});
 let b=Ptr::new(@RECORD@{@LEFT@:11,@RIGHT@:17,@FLAG@:false,@PAYLOAD@:Slice::literal(vec![4u8])});
 let alias=a.clone();
 println!("initial|{}|{}",getter::@SYMBOL@(a.clone()),getter::@SYMBOL@(b.clone()));
 let mut state=a.deref_place().load();state.@OTHER@=31;a.deref_place().store(state);
 println!("other|{}",getter::@SYMBOL@(a.clone()));
 let mut state=a.deref_place().load();state.@SELECTED@=29;a.deref_place().store(state);
 println!("selected|{}|{}|{}",getter::@SYMBOL@(a.clone()),getter::@SYMBOL@(alias.clone()),getter::@SYMBOL@(b.clone()));
 let state=a.deref_place().load();let payload=state.@PAYLOAD@.to_vec();
 println!("state|{}|{}|{}|{}|{}|{}",a.same(&alias)&&!a.same(&b),state.@LEFT@,state.@RIGHT@,state.@FLAG@,payload[0],payload[1]);
 std::panic::set_hook(Box::new(|_| {}));
 let caught=std::panic::catch_unwind(||getter::@SYMBOL@(Ptr::default())).is_err();
 println!("nil-caught|{}",caught);
}`
    files:=map[string][]byte{"getter.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_memory.rs":[]byte(genericMemoryRuntime),
        "main.rs":[]byte(strings.NewReplacer("@RECORD@",record.RustName,"@SYMBOL@",r.RustSymbol,"@LEFT@",fields["LeftValue"],"@RIGHT@",fields["RightValue"],
        "@FLAG@",fields["Mark"],"@PAYLOAD@",fields["Payload"],"@OTHER@",fields[other],"@SELECTED@",fields[selected]).Replace(driver))}
    q.runFragment(t,label,files)
}

func TestTypedIRFocusedScalarGetterPhysicalIdentity(t *testing.T){
    const source=`package main
type Sample struct{LeftValue,RightValue int}
func(s *Sample) Left()int{return s.LeftValue}
func main(){println((&Sample{7,13}).Left())}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Left"{if f!=nil{t.Fatal("duplicate getter")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked getter")}
    info:=p.SourcePackage(f.Package).Info
    sig:=info.Defs[f.Decl.Name].(*types.Func).Type().(*types.Signature)
    owner:=sig.Recv().Type().(*types.Pointer).Elem().(*types.Named)
    plan:=typedIRFocusedScalarGetterAST(info,sig,owner,f.Body)
    if plan==nil{t.Fatal("actual checked getter source refused")}
    prove:=func()(*typedIRFocusedScalarGetterProof,error){return typedIRFocusedScalarGetterPhysical(p,b,f,info,plan)}
    proof,e:=prove();if e!=nil||proof==nil{t.Fatalf("actual scalar getter physical proof: %+v %v",proof,e)}
    reject:=func(label string,mutate,restore func()){
        t.Helper();mutate();verr:=verifyTypedIR(p);copied,err:=prove();restore()
        good,restoreErr:=prove()
        if verr!=nil||copied!=nil||err==nil||good==nil||restoreErr!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid getter copy not refused/restored",label,verr)}
    }
    field:=&f.Places[proof.FieldPlace];originalField:=field.Field
    reject("same type adjacent field",func(){field.Field=[]int{1}},func(){field.Field=originalField})
    slot:=&f.Places[proof.ReceiverPlace];oldSym:=slot.Symbol
    symbols:=p.Symbols;globals:=p.Packages[f.Package].Globals
    alternate:=p.Symbols[oldSym];alternate.ID=IRSymbolID(len(symbols));alternate.Global=true
    reject("same checked receiver object alternate global",func(){p.Symbols=append(symbols,alternate);p.Packages[f.Package].Globals=append(globals,alternate.ID);slot.Symbol=alternate.ID},
        func(){slot.Symbol=oldSym;p.Packages[f.Package].Globals=globals;p.Symbols=symbols})
    emitter:=irRustEmitter{p:p}
    raw,e:=emitter.function(f);if e!=nil{t.Fatal(e)}
    if e=typedIRFocusedScalarGetterRendered(p,f,raw,externalSHA([]byte(raw)));e!=nil{t.Fatal(e)}
    changed:=strings.Replace(raw,"return t_", "return 0; // t_",1)
    if changed==raw||typedIRFocusedScalarGetterRendered(p,f,changed,externalSHA([]byte(changed)))==nil{t.Fatal("copied getter return accepted")}
}
