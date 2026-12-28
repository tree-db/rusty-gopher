package compiler

import(
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)
func TestTypedIRArchiveRootCutUnnamedErrorFragment(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
import "errors"
var ErrLocal=errors.New("bad")
type Cursor struct { value int; hidden *Cursor }
func(c *Cursor) touch(y int){}
func(c *Cursor) Probe(x int)error{
    if x<0{return ErrLocal}
    c.value=x
    c.touch(x+1)
    return nil
}
`
    for _,row:=range []struct{name,source string;pass bool}{
        {"unnamed",source,true},
        {"parenthesized-nil",strings.Replace(source,"return nil","return (nil)",1),true},
        {"named-refused",strings.Replace(source,"Probe(x int)error","Probe(x int)(out error)",1),false},
    }{t.Run(row.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{
            base:row.source,
            middle:"package middle\nimport \"example.test/base\"\nfunc Value(){var c base.Cursor;_=c.Probe(0)}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
        })
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        const root="go.method/v1:example.test/base#Cursor.Probe"
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different source-only private root stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private source-only root emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
            !admission.DiagnosticFocusCutLocalIR||!admission.DiagnosticFocusCutFragment||report.Stage!="source"||
            report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
            t.Fatal("source-only unnamed result acquired ordinary graph or startup")
        }
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||checked.FocusedSourceCalls==nil||!checked.FocusedSourceCalls.CompleteRootCutCensus{t.Fatal("missing checked private root")}
        ir:=checked.FocusedSourceCalls.RootCutLocalIR
        if ir==nil||ir.Status!="local_ir_checked"||len(ir.Calls)!=1||len(ir.ErrorReads)!=1||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||ir.Fragment==nil{
            t.Fatalf("different actual verified private canonical error source: %+v",ir)
        }
        frag:=ir.Fragment
        if !row.pass{
            if frag.Status!="refused"||frag.UnnamedErrorResult!=nil||frag.Rust!=""{t.Fatal("unnamed result scope admitted named result")}
            return
        }
        proof:=frag.UnnamedErrorResult
        if frag.Status!="fragment_rendered"||proof==nil||len(proof.Returns)!=2||frag.NamedErrorResult!=nil||
            len(frag.Results)!=1||frag.Results[0].GoType!="error"||frag.Results[0].RustType!="crate::go_root_cut_abi::RootCutError"||
            !frag.ErrorNilnessOnly||!frag.FullRootControl||frag.CutImplementationAuthority||frag.FullGoLayout||frag.ApplicationAuthority||
            len(frag.Cuts)!=1||len(frag.ErrorReadCuts)!=1||frag.ErrorReadCuts[0].Calls!=1||len(frag.Writes)!=1{
            t.Fatalf("different actual unnamed error fragment: %+v",frag)
        }
        if row.name=="parenthesized-nil"{
            found:=false;for _,ret:=range proof.Returns{if ret.Kind=="canonical_nil"{found=true;if row.source[ret.ErrorSource.Start:ret.ErrorSource.End]!="(nil)"{t.Fatal("different original full parenthesized nil source extent")}}}
            if !found{t.Fatal("missing actual parenthesized nil source return")}
        }
        if ir.DispatchControl==nil||ir.DispatchControl.Entry!=proof.Entry||len(ir.DispatchControl.Terms)!=ir.Blocks{t.Fatal("missing exact checked dispatch control")}
        actual,outside,e:=typedIRFocusedRootCutDispatchLines(frag.Rust,ir.Blocks,proof.Entry);if e!=nil{t.Fatal(e)}
        expected:=map[IRBlockID][]string{};var expectedOutside []string
        for block,lines:=range actual{for _,line:=range lines{expected[block]=append(expected[block],line.raw)}}
        for _,line:=range outside{expectedOutside=append(expectedOutside,line.raw)}
        verify:=func(body string)bool{return typedIRFocusedRootCutRenderedUnnamedErrorReturns(body,externalSHA([]byte(body)),proof,ir.Blocks)==nil&&typedIRFocusedRootCutVerifyWholeDispatch(body,externalSHA([]byte(body)),proof.Entry,expected,expectedOutside)==nil}
        if !verify(frag.Rust){t.Fatal("actual emitted unnamed error return proof refused")}
        rejectCopy:=func(from,to string){
            t.Helper()
            if strings.Count(frag.Rust,from)!=1||from==to{t.Fatal("missing unique actual copied control")}
            copied:=strings.Replace(frag.Rust,from,to,1)
            if verify(copied)||!verify(frag.Rust){t.Fatal("different copied unnamed error return source retained authority")}
        }
        for _,r:=range proof.Returns{
            if r.Kind=="independent_error_read"{
                cut:=fmt.Sprintf("t_%d = Cut::read_error_%d();",r.Value,r.ErrorReadSymbol)
                rejectCopy(cut,fmt.Sprintf("t_%d = crate::go_root_cut_abi::RootCutError::Nil;",r.Value))
                rejectCopy(cut,cut+fmt.Sprintf("\nlet _ = Cut::read_error_%d();",r.ErrorReadSymbol))
                ret:=fmt.Sprintf("return t_%d.clone();",r.Value)
                rejectCopy(ret,"return crate::go_root_cut_abi::RootCutError::Nil;")
                rejectCopy(ret,"/*\n"+ret+"\n*/")
            }
        }
        exercisedBranch:=false
        for _,term:=range ir.DispatchControl.Terms{
            if term.Kind=="branch"&&len(term.Inputs)==1&&len(term.Targets)==2&&!exercisedBranch{
                a,b:=term.Targets[0],term.Targets[1]
                rejectCopy(fmt.Sprintf("pc = if t_%d { %d } else { %d };",term.Inputs[0],a,b),fmt.Sprintf("pc = if t_%d { %d } else { %d };",term.Inputs[0],b,a))
                exercisedBranch=true
            }
        }
        if !exercisedBranch{t.Fatal("missing actual copied branch control")}
        var fieldStore,methodCapture,methodCall string
        for _,line:=range strings.Split(frag.Rust,"\n"){
            if strings.Contains(line,".store(")&&strings.Contains(line,".field("){if fieldStore!=""{t.Fatal("different unique actual field store")};fieldStore=line}
            if strings.Contains(line,"Cut::cut_"){if methodCapture!=""{t.Fatal("different unique actual method capture")};methodCapture=line}
            if strings.Contains(line,".call_or("){if methodCall!=""{t.Fatal("different unique actual indirect invocation")};methodCall=line}
        }
        if fieldStore==""||methodCapture==""||methodCall==""{t.Fatal("missing actual store/cut copied controls")}
        rejectCopy(fieldStore,"if false {\n"+fieldStore+"\n}")
        rejectCopy(methodCapture,methodCapture+"\n"+methodCapture)
        call:=ir.Calls[0];write:=frag.Writes[0]
        if len(call.Inputs)!=1||call.Inputs[0]==write.Value{t.Fatal("missing distinct sampled same-type cut argument control")}
        arg:=fmt.Sprintf("t_%d.clone()",call.Inputs[0]);other:=fmt.Sprintf("t_%d.clone()",write.Value)
        if strings.Count(methodCall,arg)!=1{t.Fatal("different actual ordered indirect operand")}
        rejectCopy(methodCall,strings.Replace(methodCall,arg,other,1))
        wrong:=proof.Entry+1;if int(wrong)>ir.Blocks{wrong=1}
        rejectCopy(fmt.Sprintf("let mut pc: u32 = %d;",proof.Entry),fmt.Sprintf("let mut pc: u32 = %d;",wrong))
    })}
}
