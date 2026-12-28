package compiler

import("encoding/json";"os";"path/filepath";"runtime";"strings";"testing")
func TestTypedIRArchiveRootCutUnnamedTupleFragment(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
import "errors"
var ErrBroken=errors.New("bad")
type Cursor struct{}
func(c *Cursor) pair(a,b int)(int,int,error){return a,b,nil}
func(c *Cursor) check(n int)error{if n<0{return ErrBroken};return nil}
func(c *Cursor) Probe(n int)(int,int,error){
    if err:=c.check(n);err!=nil{return 0,0,err}
    if n<0{return 0,0,ErrBroken}
    if n==0{return 0,1,nil}
    lo:=0
    hi:=n
    for lo<hi{
        mid:=lo+1
        if mid<hi{lo=mid;continue}
        hi=mid
    }
    return c.pair(lo,hi)
}
`
    for _,row:=range []struct{name,source string;pass bool}{
        {"condition-only-tuple",source,true},
        {"wrong-guard",strings.Replace(source,"err!=nil","err==nil",1),false},
        {"wrong-return",strings.Replace(source,"0,0,err","0,0,nil",1),false},
        {"has-post",strings.Replace(source,"for lo<hi{","for ;lo<hi;lo++{",1),false},
        {"break",strings.Replace(source,"continue","break",1),false},
        {"labeled",strings.Replace(strings.Replace(source,"for lo<hi{","again: for lo<hi{",1),"continue","continue again",1),false},
        {"same-object",strings.Replace(source,"for lo<hi{","for lo<lo{",1),false},
        {"compound-update",strings.Replace(source,"lo=mid","lo+=mid",1),false},
    }{t.Run(row.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:row.source,
            middle:"package middle\nimport \"example.test/base\"\nfunc Value(){var c base.Cursor;_,_,_=c.Probe(4)}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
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
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different private source loop stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private loop emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
            report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("private loop acquired ordinary graph authority")}
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||checked.FocusedSourceCalls==nil||!checked.FocusedSourceCalls.CompleteRootCutCensus{t.Fatal("missing checked loop root")}
        ir:=checked.FocusedSourceCalls.RootCutLocalIR
        if ir==nil||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("private loop scope drift")}
        if !row.pass{
            if ir.Status=="local_ir_checked"{if ir.Fragment==nil||ir.Fragment.Status!="refused"{t.Fatal("unsupported tuple source acquired emitted authority")}}else if ir.Status!="refused"||ir.LoopControl!=nil||len(ir.TupleReturns)!=0||ir.Fragment!=nil{t.Fatal("unsupported source acquired physical loop receipt")}
            return
        }
        if ir.Status!="local_ir_checked"||ir.LoopControl==nil||len(ir.LoopControl.Stores)!=4||len(ir.LoopControl.ContinueRows)!=1||
            len(ir.TupleReturns)!=1||len(ir.TupleReturns[0].Results)!=3||len(ir.ErrorReads)!=1||len(ir.Calls)!=2||
            ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.UnnamedTupleResult==nil{
            reason:="";if ir.Fragment!=nil{reason=ir.Fragment.Failure};t.Fatalf("different actual unnamed tuple loop source/IR: %s %+v",reason,ir)
        }
        proof:=ir.Fragment.UnnamedTupleResult
        if len(proof.Types)!=3||len(proof.Returns)!=4||len(proof.ErrorLocals)!=1||len(ir.Fragment.ErrorReadCuts)!=1||
            ir.Fragment.FullGoLayout||!ir.Fragment.ErrorNilnessOnly||!ir.Fragment.FullRootControl{t.Fatal("different actual private tuple source receipt")}
        kinds:=map[string]int{}
        for _,row:=range proof.Returns{kinds[row.Kind]++}
        for _,kind:=range []string{"direct_cut_tuple","canonical_nil","independent_error_read","guarded_cut_local_error"}{if kinds[kind]!=1{t.Fatal("incomplete actual tuple return roster",kinds)}}

    })}
}
