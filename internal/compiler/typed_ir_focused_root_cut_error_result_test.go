package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Real selected checked neutral receiver method, exact named error
// return slots, direct source index and an explicit typed imported
// error-read cut. This gate observes generated source only; the
// refusal cut and generated library are never compiled/executed here.
func TestTypedIRFocusedRootCutNamedErrorResultSource(t *testing.T){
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
func(c *Cursor) Probe(i int)(v byte,err error){
    data:=c.data
    if i<0{return 0,base.ErrBroken}
    v=data[c.offset+i]
    c.update(c.offset+i,true)
    return v,nil
}
func Value(){var c Cursor; _,_=c.Probe(0)}
`
    for _,row:=range []struct{name,middle string;emit bool}{
        {"named-error",middle,true},
        {"bare-return",strings.Replace(middle,"return v,nil","return",1),false},
        {"extra-named-error-store",strings.Replace(middle,"return v,nil","err=nil;return v,nil",1),false},
        {"unnamed-result",strings.Replace(strings.Replace(middle,"(v byte,err error)","(byte,error)",1),"v=data[c.offset+i]","v:=data[c.offset+i]",1),false},
        {"error-not-last",strings.Replace(strings.Replace(strings.Replace(middle,"(v byte,err error)","(err error,v byte)",1),"return 0,base.ErrBroken","return base.ErrBroken,0",1),"return v,nil","return nil,v",1),false},
    }{
        t.Run(row.name,func(t *testing.T){
            app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:row.middle,
                main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            const root="go.method/v1:example.test/middle#Cursor.Probe"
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
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source-only root stop %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private root emitted ordinary project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                !admission.DiagnosticFocusCutLocalIR||!admission.DiagnosticFocusCutFragment||admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||
                report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
                t.Fatal("source-only root acquired ordinary graph authority")}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing actual selected checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
                len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.CutDeclarations)!=1{t.Fatal("different exact checked root cuts")}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||
                len(ir.ReadIndexes)!=1||len(ir.ErrorReads)!=1||len(ir.Calls)!=1||ir.Fragment==nil{
                t.Fatalf("different actual verified root read IR: %+v",ir)}
            frag:=ir.Fragment
            if (frag.Status=="fragment_rendered")!=row.emit{t.Fatalf("different actual source named error result render admission: %s %s",frag.Status,frag.Failure)}
            if !row.emit{
                if frag.Status!="refused"||frag.Failure==""||frag.Rust!=""||frag.NamedErrorResult!=nil||len(frag.ErrorReadCuts)!=0{
                    t.Fatal("refused emitter acquired source/typed result authority")}
                return
            }
            result:=frag.NamedErrorResult
            if result==nil||result.ResultIndex!=1||result.Symbol==0||result.Type==0||result.InitialBlock==0||
                len(result.Returns)!=2||len(frag.ErrorReadCuts)!=1||len(frag.Cuts)!=1||len(frag.Results)!=2||
                frag.Results[0].GoType!="byte"||frag.Results[1].GoType!="error"||frag.Results[1].RustType!="crate::go_root_cut_abi::RootCutError"{
                t.Fatal("different exact actual private named error result ABI")}
            kinds:=map[string]int{}
            for _,ret:=range result.Returns{
                kinds[ret.Kind]++
                if ret.ResultSymbol!=result.Symbol||ret.Place==0||ret.Value==0||!ret.Source.Known||!ret.ErrorSource.Known{
                    t.Fatal("different actual physical named result store receipt")}
                if ret.Kind=="canonical_nil"&&ret.ErrorReadSymbol!=0||ret.Kind=="independent_error_read"&&ret.ErrorReadSymbol!=ir.ErrorReads[0].Symbol{
                    t.Fatal("different actual error source return origin")}
            }
            cut:=frag.ErrorReadCuts[0]
            if kinds["canonical_nil"]!=1||kinds["independent_error_read"]!=1||cut.Calls!=1||cut.Symbol!=ir.ErrorReads[0].Symbol||
                cut.Declaration!=ir.ErrorReads[0].Declaration||cut.Result!=frag.Results[1]||!cut.NeedsIndependentImplementation||
                strings.Count(frag.Rust,"Cut::"+cut.RustName+"()")!=1||
                !strings.Contains(frag.CutTraitRust,"fn "+cut.RustName+"() -> crate::go_root_cut_abi::RootCutError;")||
                !strings.Contains(frag.Rust,"crate::go_root_cut_abi::RootCutError::Nil")||!frag.ErrorNilnessOnly||!frag.FullRootControl||
                frag.CutImplementationAuthority||frag.ApplicationAuthority||frag.FullGoLayout||
                frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.CutTraitSHA256!=externalSHA([]byte(frag.CutTraitRust)){
                t.Fatal("different actual explicit typed error-read cut or named nil result source scope")}
        })
    }
}
