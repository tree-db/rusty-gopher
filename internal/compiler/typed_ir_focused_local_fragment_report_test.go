package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Separate opt-in report-only route, including an otherwise clean
// archive source preflight. No ordinary crate or source program runs.
func TestTypedIRFocusedLocalFragmentReportOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned archive source/profile")}
    archiveTestProfile(t)
    base:=`package base
import "encoding/binary"
func FragmentWidth(v uint64) int { var buf [binary.MaxVarintLen64]byte; return binary.PutUvarint(buf[:],v) }
func FragmentShort(v uint64) int { var buf [9]byte; return binary.PutUvarint(buf[:],v) }
`
    variant:=func(blocked bool)string{
        if !blocked{return base}
        return strings.Replace(base,`import "encoding/binary"`,`import ("encoding/binary"; "unsafe")`,1)+
            "func UnsafeObservation(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }\n"
    }
    workspace,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const prefix="go.func/v1:example.test/base#"
    for _,tc:=range []struct{name,root string;blocked,local,fragment,accept bool}{
        {"clean-positive","FragmentWidth",false,true,true,true},
        {"clean-short","FragmentShort",false,true,true,false},
        {"blocked-positive","FragmentWidth",true,true,true,true},
        {"blocked-no-fragment","FragmentWidth",true,true,false,false},
        {"unscoped","FragmentWidth",true,false,true,false},
        {"wrong-append-profile-root","FragmentWidth",true,true,true,false},
        {"no-fragment-append-profile","FragmentWidth",true,true,false,false},
        {"bad-append-profile","FragmentWidth",true,true,true,false},
    }{t.Run(tc.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
            baseMembers:[]archiveTestMember{{"fragment.go",variant(tc.blocked)}}})
        out,diag:=filepath.Join(workspace,tc.name),filepath.Join(workspace,tc.name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24",
            "--archive-admission-census-only","--archive-admission-focus",prefix+tc.root}
        if tc.local{args=append(args,"--archive-admission-local-body")}
        if tc.fragment{args=append(args,"--archive-admission-local-fragment")}
        if tc.name=="wrong-append-profile-root"||tc.name=="no-fragment-append-profile"{args=append(args,"--archive-admission-local-fragment-append-profile",heapMode)}
        if tc.name=="bad-append-profile"{args=append(args,"--archive-admission-local-fragment-append-profile",heapPureGoMode)}
        os.Args=args
        log,e:=os.Create(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;code:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();code=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if code!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual report-only result: %d %s",code,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("fragment report emitted ordinary output")}
        if tc.name=="no-fragment-append-profile"||tc.name=="bad-append-profile"{
            if !strings.Contains(reject.Detail,"archive-admission-local-fragment-append-profile requires exact receiverless focused local fragment"){t.Fatal("different unscoped/invalid private append profile refusal",reject)}
            if _,e=os.Lstat(diag);!os.IsNotExist(e){t.Fatal("unscoped/invalid private append profile emitted diagnostic")};return
        }
        if !tc.local{
            if !strings.Contains(reject.Detail,"requires exact focused local body verification"){t.Fatal("different unscoped fragment rejection",reject)}
            if _,e=os.Lstat(diag);!os.IsNotExist(e){t.Fatal("unscoped report emitted diagnostic")}
            return
        }
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||a.NormalFailure!=reject.Detail||
            a.DiagnosticLocalFragment!=tc.fragment||a.DiagnosticFragmentOnlyStop==tc.blocked||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete{
            t.Fatalf("different actual preflight/report-only distinction: %+v",a)
        }
        if !tc.blocked&&!strings.Contains(reject.Detail,"report-only observation"){t.Fatal("clean source not explicitly report-only",reject)}
        if tc.blocked&&!strings.Contains(reject.Detail,"unproved selected source import"){t.Fatal("actual source preflight refusal replaced",reject)}
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.Complete||focus.LocalFragmentRequested!=tc.fragment||focus.LocalBody==nil||
            focus.LocalBody.Status!="local_ir_checked"||focus.LocalBody.StartupExpanded||focus.LocalBody.EmissionAuthority{
            t.Fatalf("actual verified local body evidence was replaced: %+v",focus)
        }
        local:=focus.LocalBody
        if !tc.fragment{if local.Fragment!=nil{t.Fatal("unrequested fragment receipt")};return}
        observation:=local.Fragment
        if observation==nil{t.Fatal("missing explicit fragment observation")}
        if tc.accept{
            r:=observation.Receipt
            if observation.Status!="fragment_rendered"||observation.Failure!=""||r==nil||r.Declaration.ID!=prefix+tc.root||
                r.StartupAuthority||r.ApplicationAuthority||r.RustSHA256!=externalSHA([]byte(r.Rust))||
                !strings.Contains(r.Rust,"Slice::from_array(&(")||!strings.Contains(r.Rust,"let mut __rg_put_x ="){
                t.Fatalf("different actual private fragment receipt: %+v",observation)
            }
        }else if tc.name=="wrong-append-profile-root"{
            if observation.Status!="refused"||observation.Receipt!=nil||observation.EndianAppendReceipt!=nil||
                observation.Failure!="explicit fragment append profile requires exact private endian append proof"||a.DiagnosticLocalFragmentAppendProfile!=heapMode{t.Fatal("append fragment profile acquired another private provider",observation)}
        }else if observation.Status!="refused"||observation.Receipt!=nil||!strings.Contains(observation.Failure,"proved sufficient byte slice view"){
            t.Fatalf("short view fragment refusal lost local IR: %+v",observation)
        }
    })}
}
