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

// Actual selected archived source and checked private IR with a direct
// primitive descriptor read, evaluated typed cut argument and imported
// singleton-error return observation. These rows remain structural only.
func TestTypedIRArchiveRootCutReadSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const base=`package base
import "errors"
var ErrBroken = errors.New("broken")
`
    const middle=`package middle
import "example.test/base"
type Cursor struct {data []byte; offset int}
func(c *Cursor) update(v int,ok bool){if ok{c.offset=v}}
func(c *Cursor) Probe(i int)(byte,error){
    data:=c.data
    if i<0{return 0,base.ErrBroken}
    v:=data[c.offset+i]
    c.update(c.offset+i,true)
    return v,nil
}
func Value(){var c Cursor; _,_=c.Probe(0)}
`
    for _,row:=range []struct{name,base,middle string;qualified,fragment bool}{
        {"source",base,middle,true,false},
        {"fragment-refused",base,middle,true,true},
        {"element-write",base,strings.Replace(middle,"v:=data[c.offset+i]","data[c.offset+i]=7;v:=data[c.offset+i]",1),false,false},
        {"error-assignment",base,strings.Replace(middle,"return 0,base.ErrBroken","e:=base.ErrBroken;return 0,e",1),false,false},
        {"unproved-error-initializer",strings.Replace(base,"var ErrBroken = errors.New(\"broken\")","func makeBroken() error{return errors.New(\"broken\")}\nvar ErrBroken=makeBroken()",1),middle,false,false},
        {"unproved-computed-cut",base,strings.Replace(middle,"c.update(c.offset+i,true)","c.update(c.offset/i,true)",1),false,false},
    }{
        t.Run(row.name,func(t *testing.T){
            app:=archiveTestMakeFixture(t,archiveTestVariation{base:row.base,middle:row.middle,
                main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            const root="go.method/v1:example.test/middle#Cursor.Probe"
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
                "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
            if row.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source-only root stop %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("actual source-only root emitted ordinary project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                !admission.DiagnosticFocusCutLocalIR||admission.DiagnosticFocusCutFragment!=row.fragment||admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||
                report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
                t.Fatal("source-only root acquired ordinary graph authority")}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing actual selected checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
                len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.CutDeclarations)!=1{t.Fatalf("different actual checked direct source cuts: %+v",focus)}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.Root!=root||ir.Declaration==nil||*ir.Declaration!=focus.Bodies[0]||
                ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||(ir.Status=="local_ir_checked")!=row.qualified{
                t.Fatalf("different actual read-only private root result: %+v",ir)}
            if !row.qualified{
                if ir.Failure==""||ir.Instructions!=0||len(ir.ReadIndexes)!=0||len(ir.ErrorReads)!=0||ir.Fragment!=nil{
                    t.Fatal("refused source acquired physical rows")}
                return
            }
            if len(ir.Calls)!=1||len(ir.ReadIndexes)!=1||len(ir.ErrorReads)!=1||ir.Operations["load"]==0||
                len(ir.InstructionRows)!=ir.Instructions||len(ir.PlaceRows)!=ir.Places||len(ir.ValueRows)!=ir.Values{
                t.Fatalf("different actual physical direct read roster: %+v",ir)}
            read,errRead:=ir.ReadIndexes[0],ir.ErrorReads[0]
            if read.Base==0||read.Index==0||read.Place==0||read.Value==0||errRead.Symbol==0||errRead.Place==0||errRead.Value==0||
                errRead.Declaration.Package!="example.test/base"||errRead.Declaration.Name!="ErrBroken"||errRead.Declaration.Type!="error"||
                errRead.Declaration.DeclarationSHA256==""{t.Fatal("different actual source-bound direct read receipts")}
            if row.fragment{
                if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"private structural IR only"){
                    t.Fatal("new structural source reads obtained emission authority")}
            }else if ir.Fragment!=nil{t.Fatal("local IR obtained generated fragment")}
        })
    }
}

// Independently use actual verifier-valid ordinary IR. The same typed
// swapped arithmetic operands/token and bool constant cannot retain
// their original source credential for a direct index or cut input.
func TestTypedIRArchiveRootCutReadOperandIdentity(t *testing.T){
    const source=`package main
func sink(x int,ok bool){println(x,ok)}
func probe(data []byte,a,b int){v:=data[a+b];sink(a+b,true);println(v)}
func main(){probe([]byte{1,2},0,0)}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate actual root")};f=candidate}
    }
    if f==nil||f.Body==nil{t.Fatal("missing actual checked root")}
    info:=p.SourcePackage(f.Package).Info
    var expr *ast.IndexExpr;var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.IndexExpr:if expr!=nil{t.Fatal("duplicate actual index")};expr=x
        case *ast.CallExpr:if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&id.Name=="sink"{if call!=nil{t.Fatal("duplicate actual cut")};call=x}
        }
        return true
    })
    if expr==nil||call==nil||len(call.Args)!=2{t.Fatal("missing exact actual source operands")}
    var pl IRPlace
    for _,p0:=range f.Places[1:]{if p0.Kind==IRPlaceIndex&&p0.Span==p.SpanNode(expr){if pl.ID!=0{t.Fatal("duplicate actual index place")};pl=p0}}
    if pl.ID==0{t.Fatal("missing actual index place")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    ptrs:=map[IRValueID]*IRInstr{}
    var read,cut *IRInstr;var rb,cb IRBlockID;ri,ci:=-1,-1
    for j:=1;j<len(f.Blocks);j++{
        block:=&f.Blocks[j]
        for i:=range block.Instrs{
            op:=&block.Instrs[i]
            for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:*op,block:block.ID,index:i};ptrs[id]=op}
            if op.Op==IRLoad&&len(op.Places)==1&&op.Places[0]==pl.ID{read,rb,ri=op,block.ID,i}
            if op.Op==IRCall&&op.Span==p.SpanNode(call){cut,cb,ci=op,block.ID,i}
        }
    }
    if read==nil||cut==nil||len(cut.Inputs)!=2{t.Fatal("missing actual physical sampled operations")}
    target,_:=info.Uses[ast.Unparen(call.Fun).(*ast.Ident)].(*types.Func)
    if target==nil||cut.Symbol==0||p.Symbols[cut.Symbol].Object!=target{t.Fatal("different actual direct cut target")}
    proveIndex:=func()bool{return typedIRArchiveRootCutReadIndexPhysical(p,f,info,expr,pl,*read,rb,ri,points,nil)==nil}
    proveCut:=func()bool{
        after:=-1
        for i,arg:=range call.Args{var e error;after,e=typedIRArchiveRootCutArgument(p,f,info,arg,cut.Inputs[i],points,nil,cb,after,ci);if e!=nil{return false}}
        return true
    }
    if !proveIndex()||!proveCut(){t.Fatal("actual ordinary direct readonly index and computed cut proof refused")}
    mutate:=func(id IRValueID,modify func(*IRInstr),prove func()bool){
        op:=ptrs[id];if op==nil{t.Fatal("missing actual mutation producer")}
        old:=*op;old.Inputs=append([]IRValueID(nil),op.Inputs...);before:=points[id]
        modify(op);now:=before;now.op=*op;points[id]=now
        verifyErr:=verifyTypedIR(p);accepted:=prove()
        *op=old;points[id]=before
        if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid different checked source operand not refused/restored",verifyErr)}
    }
    for _,row:=range []struct{id IRValueID;prove func()bool}{{pl.Index,proveIndex},{cut.Inputs[0],proveCut}}{
        mutate(row.id,func(op *IRInstr){if op.Op!=IRBinary||op.Token!=token.ADD||len(op.Inputs)!=2{t.Fatal("different actual checked binary source")};op.Token=token.SUB},row.prove)
        mutate(row.id,func(op *IRInstr){if op.Op!=IRBinary||len(op.Inputs)!=2{t.Fatal("different actual checked binary operands")};op.Inputs=append([]IRValueID(nil),op.Inputs[1],op.Inputs[0])},row.prove)
    }
    boolID:=cut.Inputs[1]
    for ptrs[boolID]!=nil&&ptrs[boolID].Op==IRConvert{boolID=ptrs[boolID].Inputs[0]}
    mutate(boolID,func(op *IRInstr){if op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.Bool||!constant.BoolVal(op.Constant){t.Fatal("different actual canonical bool constant")};op.Constant=constant.MakeBool(false)},proveCut)
}
