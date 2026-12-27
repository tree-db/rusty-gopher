package compiler

import (
    "encoding/json"
    "go/ast"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

func TestTypedIRArchiveRootCutLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
type frame struct {Index int}
type state struct {n int}
func (s *state) adjust(index int){s.n=index}
type Cursor struct{stack []frame; active bool; state state}
func (c *Cursor) load(){c.active=false}
func (c *Cursor) Advance(){
    if !c.active{return}
    if len(c.stack)==0{return}
    top:=&c.stack[len(c.stack)-1]
    top.Index++
    c.state.adjust(top.Index)
    c.load()
}
func New() *Cursor {return &Cursor{}}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:source,
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() {base.New().Advance()}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
    })
    const root="go.method/v1:example.test/base#Cursor.Advance"
    const adjust="go.method/v1:example.test/base#state.adjust"
    const load="go.method/v1:example.test/base#Cursor.load"
    for _,probe:=range []struct{name,mode string; local bool}{{"cuts","--archive-admission-focus-cuts-only",false},{"ir","--archive-admission-focus-cut-local-ir",true}}{
        t.Run(probe.name,func(t *testing.T){
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
                "--archive-admission-focus",root,probe.mode}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("clean root cut emitted a project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                admission.DiagnosticFocusCutsOnly==probe.local||admission.DiagnosticFocusCutLocalIR!=probe.local||!admission.DiagnosticFocusCutsOnlyStop||
                admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||report.NormalFailure!=reject||report.Stage!="source"||
                report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("clean root cut obtained ordinary graph or emission authority")}
            for _,m:=range admission.Modules{if m.Status!="manifest_authenticated"{t.Fatal("clean fixture did not authenticate module",m.Status)}}
            for _,p:=range admission.Packages{if p.Status!="source_preflight_checked"{t.Fatal("clean fixture had an ordinary preflight refusal",p.Status)}}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly||checked.SourceCalls!=nil||checked.SourceReferences!=nil||checked.StartupRoots!=nil{t.Fatal("clean stop omitted exact independent checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||focus.Status!="complete_root_cut_census"||focus.Failure!=""||focus.LocalBody!=nil||
                focus.RootCutLocalIRRequested!=probe.local||len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.Sites)!=4||len(focus.CutDeclarations)!=2{t.Fatalf("different checked root cut census: %+v",focus)}
            byID:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
            for _,row:=range focus.CutDeclarations{byID[row.ID]=row}
            if byID[adjust].Signature!="func(index int)"||byID[load].Signature!="func()"{t.Fatalf("different actual checked cut signatures: %+v",byID)}
            if !probe.local{if focus.RootCutLocalIR!=nil{t.Fatal("cuts-only acquired private IR")};return}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=root||ir.Declaration==nil||*ir.Declaration!=focus.Bodies[0]||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||
                ir.Alias==nil||len(ir.Calls)!=2||ir.Operations["store"]<2||ir.Operations["method_ref"]!=2||len(ir.Fields)<5||len(ir.InstructionRows)!=ir.Instructions||
                len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places{t.Fatalf("different actual verified private root IR: %+v",ir)}
            for _,call:=range ir.Calls{if call.Declaration!=byID[call.Site.Target]||call.Instance==0||call.Symbol==0||call.MethodValue==0||call.ReceiverValue==0{t.Fatal("unproved checked cut physical ABI")}}
        })
    }
}

func TestTypedIRArchiveRootCutArgumentIdentity(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    dir:=t.TempDir()
    const source=`package main
func sink(a,b []byte){println(len(a),len(b))}
func probe(left,right []byte){sink(left,right)}
func main(){var left,right []byte;probe(left,right)}
`
    for name,data:=range map[string]string{"go.mod":"module example.test/rootcut-args\n\ngo 1.26\n","main.go":source}{
        if e:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil{t.Fatal("actual checked local source",e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if p.Symbols[candidate.Symbol].Name=="probe"{
            if f!=nil{t.Fatal("different actual root")};f=candidate
        }
    }
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual checked root")}
    info:=p.SourcePackage(f.Package).Info
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.CallExpr);ok{if call!=nil{t.Fatal("unexpected second call")};call=x}
        return true
    })
    if call==nil||len(call.Args)!=2{t.Fatal("different actual original cut call")}
    var cut *IRInstr;var block IRBlockID;at:=-1
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for j:=1;j<len(f.Blocks);j++{
        b:=&f.Blocks[j]
        for i:=range b.Instrs{
            op:=&b.Instrs[i]
            if op.Op==IRCall&&op.Span==p.SpanNode(call){
                if cut!=nil{t.Fatal("different actual cut instruction")};cut,block,at=op,b.ID,i
            }
            for _,v:=range op.Results{if _,found:=points[v];found{t.Fatal("repeated checked SSA result")};points[v]=typedIRArchiveRootCutProducer{op:*op,block:b.ID,index:i}}
        }
    }
    if cut==nil||len(cut.Inputs)!=2||cut.Inputs[0]==cut.Inputs[1]{t.Fatal("missing actual same-type cut operands")}
    prove:=func()bool{
        after:=-1
        for j,arg:=range call.Args{
            var e error
            after,e=typedIRArchiveRootCutArgument(p,f,info,arg,cut.Inputs[j],points,nil,block,after,at)
            if e!=nil{return false}
        }
        return true
    }
    if !prove(){t.Fatal("actual direct source arguments failed independent identity check")}
    saved:=cut.Inputs
    cut.Inputs=[]IRValueID{saved[1],saved[0]}
    verifyErr:=verifyTypedIR(p)
    accepted:=prove()
    cut.Inputs=saved
    if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid equal-type cut swap was not independently refused and restored",verifyErr)}
}
