package compiler

import (
    "encoding/json"
    "go/ast"
    "os"
    "path/filepath"
    "runtime"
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
        {"Named","",false},{"Unnamed","",false},{"Named","",true},
        {"BadWrite","bounded guard and returned direct tuple",false},
        {"BadOrder","direct ordered tuple call arguments",false},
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
                if ir.Fragment==nil||ir.Fragment.Status!="refused"||ir.Fragment.Receipt!=nil||ir.Fragment.Failure!="read-only slice tuple observation is source and physical IR only"{t.Fatal("new source-only tuple profile obtained renderer authority")}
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
