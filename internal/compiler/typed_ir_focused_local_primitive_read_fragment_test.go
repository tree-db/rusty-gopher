package compiler

import (
    "encoding/json"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Actual selected private receiverless roots. The old local-body
// report stays unchanged without explicit primitive source rendering.
func TestTypedIRArchiveFocusedPrimitiveReadFragment(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    const source=`package base
import "unsafe"
func PrimitiveReadUnenteredUnsafe(p *byte) unsafe.Pointer{return unsafe.Pointer(p)}
func ReadWord(b []byte,off int) uint16 { _=b[off+1]; return uint16(b[off]) | uint16(b[off+1])<<8 }
func ReadMask(x []uint16,pos int) uint32 { _=x[pos+2]; return uint32(x[pos]) ^ (uint32(x[pos+2])<<16) }
func ReadMasked(b []byte,off int) byte { _=b[off+1]; return b[off&7] }
func ReadFolded(b []byte,off int) byte { _=b[off+1]; return b[off] | (1 << 4) }
func Dynamic(b []byte,off,shift int) uint16 { _=b[off+1]; return uint16(b[off])<<shift }
func Store(b []byte,off int) uint16 { _=b[off+1]; b[off]=1; return uint16(b[off]) }
func Local(b []byte,off int) uint16 { _=b[off+1]; x:=b[off]; return uint16(x) }
func NoDiscard(b []byte,off int) uint16 { return uint16(b[off]) }
func Address(b []byte,off int) uint16 { _=b[off+1]; return uint16(*(&b[off])) }
func primitiveReadPrivateNeutralHelper(b []byte,off int) uint16 { return uint16(b[off]) }
func Call(b []byte,off int) uint16 { _=b[off+1]; return primitiveReadPrivateNeutralHelper(b,off) }
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseMembers:[]archiveTestMember{{"primitive_read.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(name,method string,fragment bool)*typedIRArchiveDiagnosticLocalBodyReport{
        t.Helper()
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        root:="go.func/v1:example.test/base#"+method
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
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source-only stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private primitive read emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
            !admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment!=fragment||
            report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
            t.Fatal("source-only route acquired ordinary graph authority")}
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{t.Fatal("missing actual selected checked source")}
        focus:=checked.FocusedSourceCalls
        if focus.Root!=root||!focus.LocalBodyRequested{t.Fatal("different actual focused body")};return focus.LocalBody
    }
    for _,method:=range []string{"ReadWord","ReadMask"}{
        local:=run(method,method,true)
        if local==nil||local.Status!="local_ir_checked"||local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||
            local.Fragment==nil||local.Fragment.Status!="fragment_rendered"||local.Fragment.PrimitiveReadReceipt==nil||
            local.Fragment.Receipt!=nil||local.Fragment.MethodReceipt!=nil||local.Fragment.SearchMethodReceipt!=nil{
            t.Fatalf("different actual primitive read source fragment %s: %+v",method,local)}
        frag:=local.Fragment.PrimitiveReadReceipt
        if len(frag.Params)!=2||len(frag.Results)!=1||frag.Proof.DiscardedReadCount!=1||len(frag.Proof.Rows)!=3||
            !frag.Proof.Rows[0].Discarded||frag.Proof.Rows[1].Discarded||frag.Proof.Rows[2].Discarded||
            frag.Proof.ReturnValue==0||frag.StartupAuthority||frag.ApplicationAuthority||frag.PanicIdentityAuthority||
            frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.RuntimeMemorySHA256!=externalSHA([]byte(genericMemoryRuntime))||
            !strings.HasPrefix(frag.Rust,"pub fn "+frag.RustSymbol+"("){
            t.Fatal("different exact actual retained primitive source ABI/read coverage")}
        binary,constants:=0,0
        for _,op:=range local.InstructionRows{
            if op.Op=="binary"{if op.Token==""{t.Fatal("missing actual scoped binary token")};binary++}
            if op.Op=="const"{if op.ScalarConstant==""{t.Fatal("missing actual scoped integer constant")};constants++}
        }
        if binary==0||constants==0{t.Fatal("missing actual scoped scalar receipt")}
    }
    for _,method:=range []string{"ReadMasked","ReadFolded"}{
        local:=run(method,method,true)
        if local==nil||local.Status!="local_ir_checked"||local.Fragment==nil||local.Fragment.Status!="fragment_rendered"||
            local.Fragment.PrimitiveReadReceipt==nil||local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0{t.Fatal("different actual neighboring checked primitive source fragment",method)}
        frag:=local.Fragment.PrimitiveReadReceipt
        if len(frag.Proof.Rows)!=2||frag.Proof.DiscardedReadCount!=1||!frag.Proof.Rows[0].Discarded||frag.Proof.Rows[1].Discarded||
            frag.ApplicationAuthority||frag.StartupAuthority||frag.PanicIdentityAuthority||frag.RustSHA256!=externalSHA([]byte(frag.Rust))||
            frag.RuntimeMemorySHA256!=externalSHA([]byte(genericMemoryRuntime)){t.Fatal("different exact neighboring primitive receipt")}
        typedIRNeutralPrimitiveNeighborRuntime(t,work,source,method,frag)
    }
    plain:=run("plain","ReadWord",false)
    if plain==nil||plain.Status!="local_ir_checked"||plain.Fragment!=nil{t.Fatal("changed default source-only route")}
    for _,op:=range plain.InstructionRows{if op.Token!=""||op.ScalarConstant!=""{t.Fatal("unexpected new default receiverless scalar metadata")}}
    for _,method:=range []string{"Dynamic","Store","Local","NoDiscard","Address","Call"}{
        local:=run("bad-"+method,method,true)
        if local!=nil&&local.Fragment!=nil&&local.Fragment.PrimitiveReadReceipt!=nil{t.Fatal("unproved adjacent primitive read fragment admitted",method)}
    }
}

// Actual ordinary typed IR is used only to exercise the independent
// source/physical credential (no generated code is compiled or run).
func TestTypedIRFocusedPrimitiveReadPhysicalIdentity(t *testing.T){
    const source=`package main
func read(b []byte,off int) uint16{_=b[off+1];return uint16(b[off])|uint16(b[off+1])<<8}
func main(){println(read([]byte{1,2},0))}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="read"{if f!=nil{t.Fatal("duplicate actual read")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked read root")}
    info:=p.SourcePackage(f.Package).Info;fn,ok:=info.Defs[f.Decl.Name].(*types.Func)
    if !ok{t.Fatal("missing checked actual read signature")}
    plan:=typedIRFocusedPrimitiveReadAST(info,fn.Type().(*types.Signature),f.Body)
    if plan==nil{t.Fatal("actual checked primitive read source refused")}
    prove:=func()(*typedIRFocusedPrimitiveReadProof,error){return typedIRFocusedPrimitiveReadPhysical(p,b,f,info,plan)}
    positive,e:=prove();if e!=nil||positive==nil||len(positive.Rows)!=3||!positive.Rows[0].Discarded{t.Fatalf("actual physical primitive reads refused: %+v %v",positive,e)}
    var or,discardAdd *IRInstr
    block:=&f.Blocks[1]
    for j:=range block.Instrs{
        op:=&block.Instrs[j]
        if op.Op==IRBinary&&op.Token==token.OR{if or!=nil{t.Fatal("duplicate actual typed OR")};or=op}
        if j<positive.Rows[0].Instruction&&op.Op==IRBinary&&op.Token==token.ADD{if discardAdd!=nil{t.Fatal("duplicate actual discarded index add")};discardAdd=op}
    }
    if or==nil||discardAdd==nil||len(or.Inputs)!=2||!types.Identical(p.Types[f.Values[or.Inputs[0]].Type].Go,p.Types[f.Values[or.Inputs[1]].Type].Go){t.Fatal("missing actual same-type bit/discard controls")}
    mutate:=func(op *IRInstr,change func(*IRInstr)){
        old:=*op;old.Inputs=append([]IRValueID(nil),op.Inputs...)
        change(op);verifyErr:=verifyTypedIR(p);proof,err:=prove()
        *op=old;restored,restoreErr:=prove()
        if verifyErr!=nil||err==nil||proof!=nil||restoreErr!=nil||restored==nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid altered primitive source operand not refused/restored",verifyErr)}
    }
    mutate(or,func(op *IRInstr){op.Token=token.XOR})
    mutate(or,func(op *IRInstr){op.Inputs=append([]IRValueID(nil),op.Inputs[1],op.Inputs[0])})
    mutate(discardAdd,func(op *IRInstr){op.Token=token.SUB})
    // The ordinary verifier permits global places without ownership by
    // this frame. A copied symbol with the same checked Object must
    // still not replace the exact checked formal sampled by this read.
    var sampled *IRPlace
    for j:=1;j<len(f.Places);j++{
        if f.Places[j].Kind==IRPlaceSymbol&&f.Places[j].Symbol==f.Params[1]{sampled=&f.Places[j];break}
    }
    if sampled==nil{t.Fatal("missing actual sampled formal slot")}
    oldSymbol:=sampled.Symbol
    oldSymbols:=p.Symbols
    oldGlobals:=p.Packages[f.Package].Globals
    alternate:=p.Symbols[oldSymbol]
    alternate.ID=IRSymbolID(len(p.Symbols));alternate.Global=true
    p.Symbols=append(p.Symbols,alternate)
    p.Packages[f.Package].Globals=append(p.Packages[f.Package].Globals,alternate.ID)
    sampled.Symbol=alternate.ID
    verifyErr:=verifyTypedIR(p);proof,err:=prove()
    sampled.Symbol=oldSymbol
    p.Symbols=oldSymbols
    p.Packages[f.Package].Globals=oldGlobals
    restored,restoreErr:=prove()
    if verifyErr!=nil||err==nil||proof!=nil||restoreErr!=nil||restored==nil||verifyTypedIR(p)!=nil{
        t.Fatal("verifier-valid alternate same-object global formal sample not refused/restored",verifyErr)
    }
}

func TestTypedIRFocusedPrimitiveReadNeighboringSourceGeometry(t *testing.T){
    const template=`package main
func read(b []byte,off int) byte{_=b[off+1];return @EXPR@}
func main(){println(read([]byte{1,2,3,4,5,6,7,8},0))}
`
    for _,row:=range []struct{label,expr,refusal string}{
        {"ordinary","b[off]",""},
        {"masked_index","b[off&7]","different checked source root-cut argument producer or order"},
        {"folded_shift","b[off] | (1 << 4)","different checked primitive read sampled source operand/order"},
    }{
        t.Run(row.label,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,strings.ReplaceAll(template,"@EXPR@",row.expr))
            b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            var f *IRFunction
            for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="read"{if f!=nil{t.Fatal("duplicate actual read")};f=candidate}}
            if f==nil||f.Decl==nil||f.Body==nil||len(f.Blocks)!=2{t.Fatal("missing actual checked straight-line read")}
            info:=p.SourcePackage(f.Package).Info;fn:=info.Defs[f.Decl.Name].(*types.Func)
            plan:=typedIRFocusedPrimitiveReadAST(info,fn.Type().(*types.Signature),f.Body)
            if plan==nil||len(plan.discarded)!=1{t.Fatal("different actual selected primitive source grammar")}
            points:=map[IRValueID]typedIRArchiveRootCutProducer{}
            for j,op:=range f.Blocks[1].Instrs{for _,id:=range op.Results{if id==0||points[id].block!=0{t.Fatal("different actual sole result producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:1,index:j}}}
            ret:=f.Blocks[1].Term
            if ret.Kind!=IRReturn||len(ret.Inputs)!=1{t.Fatal("different actual direct return")}
            switch row.label{
            case "masked_index":
                x,ok:=ast.Unparen(plan.returned.Results[0]).(*ast.IndexExpr);if !ok{t.Fatal("missing checked index")}
                masked,ok:=ast.Unparen(x.Index).(*ast.BinaryExpr);if !ok||masked.Op!=token.AND{t.Fatal("missing checked mask")}
                load:=points[ret.Inputs[0]]
                if load.op.Op!=IRLoad||len(load.op.Places)!=1{t.Fatal("different actual indexed load")}
                place:=f.Places[load.op.Places[0]]
                index:=points[place.Index]
                if place.Kind!=IRPlaceIndex||place.Parent!=0||place.Symbol!=0||place.Span!=p.SpanNode(x)||index.op.Op!=IRBinary||
                    index.op.Token!=token.AND||index.op.Span!=p.SpanNode(masked)||f.Values[place.Index].Span!=index.op.Span||
                    len(index.op.Inputs)!=2||index.index>=load.index||!types.Identical(p.Types[f.Values[place.Index].Type].Go,info.TypeOf(masked)){
                    t.Fatal("different actual masked index source/physical producer")}
                if err:=typedIRArchiveRootCutReadIndexPhysical(p,f,info,x,place,load.op,1,load.index,points,nil);err==nil||
                    !strings.Contains(err.Error(),row.refusal){t.Fatalf("different shared index argument boundary: %v",err)}
            case "folded_shift":
                x,ok:=ast.Unparen(plan.returned.Results[0]).(*ast.BinaryExpr);if !ok||x.Op!=token.OR{t.Fatal("missing checked OR")}
                folded,ok:=ast.Unparen(x.Y).(*ast.BinaryExpr);if !ok||folded.Op!=token.SHL{t.Fatal("missing checked folded source shift")}
                tv:=info.Types[folded]
                if tv.Value==nil||tv.Value.ExactString()!="16"{t.Fatal("different actual checker constant")}
                or:=points[ret.Inputs[0]]
                if or.op.Op!=IRBinary||or.op.Token!=token.OR||len(or.op.Inputs)!=2{t.Fatal("different actual returned OR")}
                id:=or.op.Inputs[1];constant:=points[id]
                if constant.op.Op!=IRConst||constant.op.Constant==nil||constant.op.Constant.ExactString()!="16"||
                    constant.op.Span!=p.SpanNode(folded)||f.Values[id].Span!=constant.op.Span||constant.index>=or.index||
                    !types.Identical(p.Types[f.Values[id].Type].Go,tv.Type){t.Fatal("different actual folded shift physical constant")}
            }
            proof,err:=typedIRFocusedPrimitiveReadPhysical(p,b,f,info,plan)
            if err!=nil||proof==nil||len(proof.Rows)!=2||proof.DiscardedReadCount!=1{t.Fatalf("checked neighboring physical control refused: %+v %v",proof,err)}
            if row.label!="ordinary"{
                var altered *IRInstr
                for j:=range f.Blocks[1].Instrs{
                    op:=&f.Blocks[1].Instrs[j]
                    if (row.label=="masked_index"&&op.Op==IRBinary&&op.Token==token.AND)||(row.label=="folded_shift"&&op.Op==IRConst&&op.Constant!=nil&&op.Constant.ExactString()=="16"){
                        if altered!=nil{t.Fatal("duplicate actual neighboring producer")};altered=op
                    }
                }
                if altered==nil{t.Fatal("missing exact actual neighboring producer")}
                original:=*altered
                if row.label=="masked_index"{altered.Token=token.OR}else{altered.Constant=constant.MakeInt64(32)}
                verr:=verifyTypedIR(p);bad,proofErr:=typedIRFocusedPrimitiveReadPhysical(p,b,f,info,plan)
                *altered=original
                restored,restoreErr:=typedIRFocusedPrimitiveReadPhysical(p,b,f,info,plan)
                if verr!=nil||bad!=nil||proofErr==nil||restored==nil||restoreErr!=nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid copied neighboring producer not refused and restored",verr)}
            }
        })
    }
}

func typedIRNeutralPrimitiveNeighborRuntime(t *testing.T,work,module,method string,frag *typedIRFocusedLocalPrimitiveReadReceipt){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"primitive-neighbor-"+method)
    if q==nil{return}
    if len(frag.Params)!=2||frag.Params[0].RustType!="crate::go_memory::Slice<u8>"||frag.Params[1].RustType!="i64"||
        len(frag.Results)!=1||frag.Results[0].RustType!="u8"{t.Fatal("different actual neutral primitive ABI")}
    const native=`package main
import("fmt";"example.test/base")
func caught(f func())(yes bool){defer func(){yes=recover()!=nil}();f();return false}
func main(){
 b:=[]byte{1,2,4,8,16,32,64,128,3,6}
 v:=b[1:9:10]
 fmt.Printf("%d|%d|%d|%d|%d\n",base.@METHOD@(b,0),base.@METHOD@(b,3),base.@METHOD@(b,8),base.@METHOD@(v,1),base.@METHOD@(v,5))
 if "@METHOD@"=="ReadMasked"{
  // Isolate each checked index access: only the discarded read fails
  // at off=0, only the masked read fails at off=-1.
  fmt.Printf("bounds|%t|%t\n",caught(func(){_=base.@METHOD@([]byte{1},0)}),caught(func(){_=base.@METHOD@([]byte{1},-1)}))
 }
}
`
    expected:="1|8|1|4|64\nbounds|true|true\n"
    if method=="ReadFolded"{expected="17|24|19|20|80\n"}
    label:="primitive-"+method
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"sample.go":[]byte(module),
        "cmd/neutral/main.go":[]byte(strings.ReplaceAll(native,"@METHOD@",method))},nil,[]string{label},map[string]string{label:expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod root;
fn main(){
 let b=go_memory::Slice::literal(vec![1u8,2,4,8,16,32,64,128,3,6]);
 let v=b.view(Some(1),Some(9),Some(10));
 println!("{}|{}|{}|{}|{}",root::@SYMBOL@(b.clone(),0),root::@SYMBOL@(b.clone(),3),root::@SYMBOL@(b.clone(),8),root::@SYMBOL@(v.clone(),1),root::@SYMBOL@(v.clone(),5));
 assert_eq!(b.to_vec(),vec![1u8,2,4,8,16,32,64,128,3,6]);
 if @MASKED@ {
  std::panic::set_hook(Box::new(|_|{}));
  let one=go_memory::Slice::literal(vec![1u8]);
  let discarded=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||root::@SYMBOL@(one.clone(),0))).is_err();
  let masked=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||root::@SYMBOL@(one.clone(),-1))).is_err();
  println!("bounds|{}|{}",discarded,masked);
  assert_eq!(one.to_vec(),vec![1u8]);
 }
}
`
    masked:="false";if method=="ReadMasked"{masked="true"}
    q.runFragment(t,label,map[string][]byte{"root.rs":[]byte(frag.Rust),"go_memory.rs":[]byte(genericMemoryRuntime),
        "main.rs":[]byte(strings.NewReplacer("@SYMBOL@",frag.RustSymbol,"@MASKED@",masked).Replace(driver))})
}
