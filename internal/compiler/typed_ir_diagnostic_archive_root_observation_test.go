package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveRootObservationLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
import ("encoding/binary"; "errors")
const stride=4
var Corrupt=errors.New("bad")
type Item struct{ Value uint32; Key uint16 }
type Summary struct{ K uint8; Values []Item; IDs []uint32 }
func (s *Summary) Reset(){s.K=0;s.Values=s.Values[:0];s.IDs=s.IDs[:0]}
func Check(data []byte) uint32 { return uint32(len(data)) }
func Decode(k uint8, plain []byte, dst *Summary) error {
    if dst==nil{return errors.New("nil")}
    if len(plain)<stride { return Corrupt }
    n:=int(binary.LittleEndian.Uint16(plain[:2]))
    if Check(plain)!=binary.LittleEndian.Uint32(plain[:stride]){return Corrupt}
    dst.Reset()
    dst.K=k
    if cap(dst.Values)<n {dst.Values=make([]Item,n)}else{dst.Values=dst.Values[:n]}
    if cap(dst.IDs)<n {dst.IDs=make([]uint32,n)}else{dst.IDs=dst.IDs[:n]}
    for i:=0;i<n;i++{
        if stride>len(plain){dst.Reset();return Corrupt}
        dst.IDs[i]=binary.LittleEndian.Uint32(plain[:stride])
        part:=dst.Values[i:i+1:i+1]
        part[0]=Item{Value:dst.IDs[i],Key:binary.LittleEndian.Uint16(plain[:2])}
    }
    return nil
}
func BadDynamic(dst *Summary, fn func()) {dst.Reset();fn()}
func BadAddress(dst *Summary) {dst.Reset();p:=&dst.K;*p=1}
func BadSDK(dst *Summary,b []byte){dst.Reset();binary.LittleEndian.PutUint32(b,0)}
func BadRoot(dst *Summary,other *Summary){dst.Reset();other.Reset()}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:source,
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() {var dst base.Summary; _=base.Decode(1,nil,&dst)}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
    })
    for _,probe:=range []struct{name,reason string}{{"Decode",""},{"BadDynamic",""},{"BadAddress","address"},{"BadSDK","opaque SDK"},{"BadRoot","one checked nominal pointer formal"}}{
        t.Run(probe.name,func(t *testing.T){
            root:="go.func/v1:example.test/base#"+probe.name
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only","--archive-admission-focus",root,
                "--archive-admission-focus-root-observation"}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("root observation emitted project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                !admission.DiagnosticFocusRootObservation||admission.DiagnosticFocusCutsOnly||admission.DiagnosticFocusCutLocalIR||admission.DiagnosticFocusCutFragment||!admission.DiagnosticFocusCutsOnlyStop||
                admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||report.NormalFailure!=reject||report.Stage!="source"||
                report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("observation obtained ordinary graph or emission authority")}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly||checked.SourceCalls!=nil||checked.SourceReferences!=nil||checked.StartupRoots!=nil{t.Fatal("observation omitted exact independent checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.RootCutsOnly||focus.Complete||!focus.RootObservationRequested||focus.RootCutLocalIRRequested||focus.RootCutFragmentRequested||
                focus.RootCutLocalIR!=nil||focus.LocalBody!=nil{t.Fatalf("different report-only root observation: %+v",focus)}
            ir:=focus.RootObservation
            if probe.name!="Decode"{
                if ir==nil||ir.Status!="refused"||ir.EmissionAuthority||ir.ExecutionAuthority||ir.StartupExpanded||
                    (probe.reason!=""&&!strings.Contains(ir.Failure,probe.reason)){t.Fatalf("different actual adjacent refusal: %+v focus=%+v",ir,focus)}
                return
            }
            if !focus.CompleteRootCutCensus||focus.Status!="complete_root_cut_census"||len(focus.Bodies)!=1||len(focus.CutDeclarations)!=2||
                ir==nil||ir.Status!="local_ir_observed"||ir.Root!=root||ir.Declaration==nil||*ir.Declaration!=focus.Bodies[0]||ir.StartupExpanded||
                ir.EmissionAuthority||ir.ProviderAuthority||ir.CutImplementationAuthority||ir.ExecutionAuthority||
                ir.MutableFormal==0||len(ir.FormalRows)!=3||ir.FormalRows[2].Symbol!=ir.MutableFormal||ir.FormalRows[2].Name!="dst"||
                ir.Entry==0||len(ir.InstructionRows)!=ir.Instructions||len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places||len(ir.Terminators)!=ir.Blocks{
                t.Fatalf("different actual bounded physical root observation: %+v focus=%+v",ir,focus)
            }
            var direct,opaque int
            for _,call:=range ir.Calls{
                if call.Instance==0||call.Symbol==0{t.Fatal("different actual observed call identifier")}
                if call.Cut==nil{opaque++;if call.Source.Kind!="opaque_callable"{t.Fatal("different opaque source observation")}}else{
                    direct++;if call.Source.Target!=call.Cut.ID||call.Source.Kind=="opaque_callable"{t.Fatal("different direct source cut")}
                }
            }
            if direct!=3||opaque!=5||len(ir.Globals)!=2||ir.Operations["method_ref"]<5||ir.Operations["store"]<7||ir.Operations["composite"]!=1{t.Fatalf("different actual operation and source cut census: %+v",ir)}
            if ir.Globals[0].Name!="Corrupt"||ir.Globals[0].Kind!="caller_owned_error_source_cut"||ir.Globals[1].Name!="stride"||ir.Globals[1].Kind!="checked_constant"{t.Fatal("different checked source globals")}
            var triple bool
            for _,op:=range ir.InstructionRows{if op.Op=="slice_view"&&op.BoundMask==7{triple=true}}
            if !triple{t.Fatal("missing observed exact three-index descriptor")}
        })
    }
}
