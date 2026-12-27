package compiler

import (
    "encoding/json"
    "go/ast"
    "os"
    "path/filepath"
    "runtime"
    "reflect"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRArchiveReadOnlySliceTupleObservation(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
import "errors"
var Rejected=errors.New("rejected")
func Cut(data []byte, mode byte) ([]byte, []byte, error) {return data,data,nil}
func Named(data []byte,n int,mode byte)(left,right []byte,err error){
 if n<0||n>len(data){return nil,nil,Rejected}
 return Cut(data[n:],mode)
}
func Unnamed(data []byte,n int,mode byte)([]byte,[]byte,error){
 if (n < 0)||(n > len(data)){return nil,nil,Rejected}
 return Cut(data[n:],mode)
}
func BadWrite(data []byte,n int,mode byte)([]byte,[]byte,error){
 if n<0||n>len(data){return nil,nil,Rejected}
 data[0]=mode
 return Cut(data[n:],mode)
}
func BadOrder(data []byte,n int,mode byte)([]byte,[]byte,error){
 if n<0||n>len(data){return nil,nil,Rejected}
 return Cut(data[n:],mode+1)
}
func BadGuard(data []byte,n int,mode byte)([]byte,[]byte,error){
 if n<=0||n>len(data){return nil,nil,Rejected}
 return Cut(data[n:],mode)
}
func BadSwap(data []byte,n int,mode byte)([]byte,[]byte,error){
 if n<0||n>len(data){return nil,nil,Rejected}
 p,q,e:=Cut(data[n:],mode)
 return q,p,e
}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:source,
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() {_,_,_=base.Named(nil,0,0)}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
    })
    for _,probe:=range []struct{name,reason string;fragment bool}{
        {"Named","",false},{"Unnamed","",false},{"Named","",true},{"Unnamed","",true},
        {"BadWrite","bounded guard and returned direct tuple",false},
        {"BadOrder","direct ordered tuple call arguments",false},{"BadOrder","direct ordered tuple call arguments",true},
        {"BadGuard","checked lower bound comparison",false},
        {"BadSwap","bounded guard and returned direct tuple",false},
    }{
        label:=probe.name;if probe.fragment{label+="-fragment"}
        t.Run(label,func(t *testing.T){
            root:="go.func/v1:example.test/base#"+probe.name
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only","--archive-admission-focus",root,
                "--archive-admission-focus-root-observation"}
            if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("read-only tuple observation emitted project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            a:=report.ArchiveAdmission
            if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||a.DiagnosticFocus!=root||
                !a.DiagnosticFocusRootObservation||a.DiagnosticFocusCutsOnly||a.DiagnosticFocusCutLocalIR||
                a.DiagnosticFocusCutFragment!=probe.fragment||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticLocalBody||a.DiagnosticLocalFragment||
                report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.Emission!=nil{
                t.Fatal("read-only tuple obtained ordinary graph/emission authority")
            }
            checked:=a.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{t.Fatal("missing independently checked root focus")}
            focus:=checked.FocusedSourceCalls
            ir:=focus.RootObservation
            if !focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||len(focus.Bodies)!=1||len(focus.Sites)!=2||len(focus.CutDeclarations)!=1||
                !focus.RootObservationRequested||focus.RootObservationFragmentRequested!=probe.fragment||focus.LocalBody!=nil||focus.RootCutLocalIR!=nil||
                ir==nil||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||ir.CutImplementationAuthority||ir.ExecutionAuthority{t.Fatalf("different exact read-only tuple focus: %+v",focus)}
            if probe.reason!=""{
                if ir.Status!="refused"||ir.ReadOnlyTuple!=nil||ir.Fragment!=nil||!strings.Contains(ir.Failure,probe.reason){t.Fatalf("different adjacent typed tuple refusal: %+v",ir)}
                return
            }
            if ir.Status!="local_ir_observed"||ir.ReadOnlyTuple==nil||ir.MutableFormal!=0||len(ir.FormalRows)!=3||len(ir.Calls)!=1||
                ir.Calls[0].Cut==nil||ir.Calls[0].Cut.ID!="go.func/v1:example.test/base#Cut"||ir.Calls[0].ReceiverValue!=0||
                len(ir.Calls[0].Inputs)!=2||len(ir.Calls[0].Results)!=3||len(ir.Globals)!=1||ir.Globals[0].Kind!="caller_owned_error_source_cut"||
                ir.Operations["len"]!=1||ir.Operations["slice_view"]!=1||ir.Operations["call"]!=1||
                len(ir.InstructionRows)!=ir.Instructions||len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places||len(ir.Terminators)!=ir.Blocks{
                t.Fatalf("different actual checked ordinary read-only tuple IR: %+v",ir)
            }
            proof:=ir.ReadOnlyTuple
            if proof.NamedResults!=(probe.name=="Named")||proof.LowerBranch!=ir.Entry||proof.UpperBlock==proof.ShortCircuitBlock||proof.JoinBranch==ir.Entry||
                proof.InvalidReturn==proof.ValidReturn||proof.ValidReturn!=ir.Calls[0].Block||proof.ViewValue!=ir.Calls[0].Inputs[0]||
                proof.FlagValue!=ir.Calls[0].Inputs[1]||len(proof.ReturnedValues)!=3||len(proof.InvalidValues)!=3||len(proof.ResultSlots)!=3||
                !slices.Equal(proof.ReturnedValues,ir.Calls[0].Results){
                t.Fatalf("different actual typed short-circuit and direct tuple receipt: %+v",proof)
            }
            if probe.fragment{
                verifyTypedIRReadOnlyTupleNeutralFragment(t,ir)
            }else if ir.Fragment!=nil{t.Fatal("observation-only obtained renderer receipt")}
        })
    }
}

// Ordinary verification accepts swapped same-typed result operands; the
// source/physical ordered-return receipt must independently reject them.
func TestTypedIRReadOnlyTupleReturnCustodyRejectsSwappedSameTypeValues(t *testing.T){
    const src=`package main
func named(a,b []byte,cond bool)(x,y []byte,err error){if cond||len(a)==0{return a,b,nil};return a,b,nil}
func unnamed(a,b []byte,cond bool)([]byte,[]byte,error){if cond||len(a)==0{return a,b,nil};return a,b,nil}
func main(){_,_,_=named(nil,nil,true);_,_,_=unnamed(nil,nil,false)}
`
    p:=diagnosticCheckedCommand(t,src)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    for _,label:=range []string{"named","unnamed"}{t.Run(label,func(t *testing.T){
        var f *IRFunction
        for _,frame:=range p.Functions{if frame.Decl!=nil&&frame.Decl.Name.Name==label{f=frame}}
        if f==nil||!typedIRDiagnosticPristine(f){t.Fatal("missing actual checked tuple frame")}
        if e:=lowerIRFunction(p,b,f);e!=nil{t.Fatal(e)}
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
        root:=f.Body.List[0].(*ast.IfStmt)
        stmt:=root.Body.List[0].(*ast.ReturnStmt)
        sourceSpan:=p.SpanNode(stmt)
        var block IRBlockID
        for _,row:=range f.Blocks[1:]{if row.Term.Kind==IRReturn&&row.Term.Span==sourceSpan{if block!=0{t.Fatal("duplicate return source")};block=row.ID}}
        if block==0||block==f.Entry{t.Fatal("missing actual non-entry return block")}
        row:=f.Blocks[block]
        expected:=make([]IRValueID,3)
        for i,expr:=range stmt.Results{for _,op:=range row.Instrs{if op.Span==p.SpanNode(expr)&&len(op.Results)==1{
            if expected[i]!=0{t.Fatal("duplicate actual return value producer")};expected[i]=op.Results[0]
        }};if expected[i]==0{t.Fatal("missing checked return source producer")}}
        named:=label=="named"
        logical:=p.SpanNode(root.Cond);declaration:=p.SpanNode(f.Decl)
        var temp IRSymbolID;declareIndex,zeroIndex:=-1,-1
        for j,op:=range f.Blocks[f.Entry].Instrs{
            if op.Op==IRDeclare&&op.Span==logical{if temp!=0{t.Fatal("duplicate actual logical declaration")};temp=op.Symbol;declareIndex=j}
            if op.Op==IRZero&&op.Span==logical{if zeroIndex>=0{t.Fatal("duplicate actual logical zero")};zeroIndex=j}
        }
        if temp==0||declareIndex<0||zeroIndex<0||!typedIRReadOnlyTupleDeclarationCensus(p,f,temp,logical,declaration,named){t.Fatal("different actual read-only declaration/zero census")}
        // Actual copied physical storage-target controls. These are not
        // a claim that the ordinary verifier admits the malformed metadata.
        for _,kind:=range []string{"declare","zero"}{
            changed:=*f;changed.Blocks=append([]IRBlock(nil),f.Blocks...)
            entry:=&changed.Blocks[f.Entry];entry.Instrs=append([]IRInstr(nil),entry.Instrs...)
            if kind=="declare"{entry.Instrs[declareIndex].Symbol=f.Params[2]}else{entry.Instrs[zeroIndex].Symbol=temp}
            if typedIRReadOnlyTupleDeclarationCensus(p,&changed,temp,logical,declaration,named){t.Fatal("retargeted storage acquired read-only declaration/zero receipt")}
            t.Logf("copied %s storage metadata ordinary verifier accepted=%t",kind,verifyTypedIRFunction(p,&changed)==nil)
        }
        if !typedIRReadOnlyTupleReturnValues(f,block,sourceSpan,expected,named){t.Fatal("actual ordered typed return receipt refused")}
        copied:=*f;copied.Blocks=append([]IRBlock(nil),f.Blocks...)
        if named{
            target:=&copied.Blocks[block];target.Instrs=append([]IRInstr(nil),target.Instrs...)
            stores:=[]int{}
            for j,op:=range target.Instrs{if op.Op==IRStore{stores=append(stores,j)}}
            if len(stores)!=3{t.Fatal("missing actual named return slot writes")}
            left,right:=&target.Instrs[stores[0]],&target.Instrs[stores[1]]
            left.Inputs,right.Inputs=append([]IRValueID(nil),right.Inputs...),append([]IRValueID(nil),left.Inputs...)
        }else{
            term:=&copied.Blocks[block].Term;term.Inputs=append([]IRValueID(nil),term.Inputs...)
            term.Inputs[0],term.Inputs[1]=term.Inputs[1],term.Inputs[0]
        }
        if e:=verifyTypedIRFunction(p,&copied);e!=nil{t.Fatalf("copied same-typed return swap is not ordinary verifier-valid: %v",e)}
        if typedIRReadOnlyTupleReturnValues(&copied,block,sourceSpan,expected,named){t.Fatal("same-typed swapped result obtained ordered return receipt")}
    })}
}

func verifyTypedIRReadOnlyTupleNeutralFragment(t *testing.T,ir *typedIRArchiveRootObservationIRReport){
    t.Helper()
    f:=ir.Fragment
    if f==nil||f.Status!="fragment_rendered"||f.Failure!=""||f.Receipt==nil{t.Fatalf("different actual read-only tuple fragment: %+v",f)}
    r:=f.Receipt
    const slice="crate::go_memory::Slice<u8>"
    const errType="crate::go_interface::InterfaceValue"
    const tuple="("+slice+", "+slice+", "+errType+")"
    if r.Schema!="go2rust-focused-root-observation-fragment/v1"||r.Declaration!=*ir.Declaration||r.StartupAuthority||r.ApplicationAuthority||
        r.ProviderAuthority||r.CutImplementationAuthority||r.ExecutionAuthority||r.MutableFormalIndex!=-1||!reflect.DeepEqual(r.ReadOnlyTuple,ir.ReadOnlyTuple)||
        len(r.Params)!=3||r.Params[0].RustType!=slice||r.Params[1].RustType!="i64"||r.Params[2].RustType!="u8"||
        len(r.Results)!=3||r.Results[0].RustType!=slice||r.Results[1].RustType!=slice||r.Results[2].RustType!=errType||r.Results[2].GoType!="error"||
        r.CallerError.RustType!=errType||r.CallerError.GoType!="error"||r.CallerErrorParameter!="_g_observed_caller_error"||
        r.CallerErrorSource!="Rejected"||r.CallerErrorLoads!=1||r.CallerErrorSDKSourceSHA256!="865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"||
        len(r.Cuts)!=1||len(r.EndianSites)!=0||len(r.Records)!=0||r.TypesRust!=""||len(r.StockSourceSHA256)!=0||
        len(r.StockSelectedGoFiles)!=0||len(r.StockCompiledGoFiles)!=0||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){
        t.Fatalf("different actual root tuple ABI/source/authority: %+v",r)
    }
    cut:=r.Cuts[0]
    if cut.Declaration==nil||cut.Key!="go.func/v1:example.test/base#Cut"||cut.Receiver!=nil||cut.Calls!=1||cut.Instance!=ir.Calls[0].Instance||
        cut.Symbol!=ir.Calls[0].Symbol||!cut.NeedsIndependentImplementation||len(cut.Params)!=2||cut.Params[0].RustType!=slice||
        cut.Params[1].RustType!="u8"||!reflect.DeepEqual(cut.Results,r.Results)||
        !strings.Contains(r.CutTraitRust,"fn "+cut.RustName+"(arg0: "+slice+", arg1: u8) -> "+tuple+";"){
        t.Fatal("different exact typed direct tuple cut")
    }
    code,e:=typedIRRustCodeOnly(r.Rust);if e!=nil{t.Fatal(e)}
    if !strings.HasPrefix(code,"pub fn "+r.RustSymbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||
        !strings.Contains(code,"_g_observed_caller_error: "+errType+") -> "+tuple+" {")||
        strings.Count(code,"Cut::"+cut.RustName+"(")!=1||strings.Count(code,"_g_observed_caller_error.clone()")!=1||
        strings.Contains(code,"crate::go_memory_types::")||strings.Contains(code,"crate::go_callable::"){
        t.Fatal("different actual generic read-only tuple source renderer")
    }
    if len(r.Metadata)!=1||len(r.Metadata[0].Counts)!=1||r.Metadata[0].Counts["len"]!=1||len(r.Metadata[0].Symbols)!=1{
        t.Fatal("different actual canonical len metadata-only receipt")
    }
    assets:=map[string]bool{}
    for _,asset:=range r.RuntimeSources{
        if assets[asset.Path]||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different exact tuple runtime source")}
        assets[asset.Path]=true
    }
    for _,name:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{
        if !assets[name]{t.Fatal("missing exact tuple runtime source",name)};delete(assets,name)
    }
    if strings.Contains(code,"crate::typed_ir_runtime::"){if !assets["typed_ir_runtime.rs"]{t.Fatal("missing exact primitive runtime")};delete(assets,"typed_ir_runtime.rs")}
    if len(assets)!=0{t.Fatal("unexpected exact tuple runtime source",assets)}
}
