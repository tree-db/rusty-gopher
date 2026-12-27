package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Neutral actual checked source: exact generic direct numeric search,
// read-only slice range and concrete map membership. The ordinary
// command remains report-only; a separate isolated neutral harness
// compiles and exercises both positive actual private Rust receipts.
func TestTypedIRFocusedLocalSearchMethodFragmentReportOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned archive source/profile")}
    archiveTestProfile(t)
    const inferredCall="slices.BinarySearch(h.IDs,target)"
    const explicitCall="slices.BinarySearch[[]uint32](h.IDs,target)"
    const positive=`func (h *SearchTable) Contains(target uint32, keys map[uint32]struct{}) bool {
    if h==nil || len(h.IDs)==0 { return false }
    if keys==nil {
        if target==0{return true}
        _,found:=slices.BinarySearch(h.IDs,target)
        return found
    }
    if len(keys)==0{return false}
    for _,id:=range h.IDs{if _,found:=keys[id];found{return true}}
    return false
}
`
    renamed:=func(name string)string{return strings.Replace(positive," Contains("," "+name+"(",1)}
    explicit:=strings.Replace(renamed("Explicit"),inferredCall,explicitCall,1)
    derived:=strings.Replace(renamed("DerivedTarget"),inferredCall,"slices.BinarySearch(h.IDs,target+1)",1)
    duplicate:=strings.Replace(renamed("DuplicateSearch"),"return found",
        "_,other:=slices.BinarySearch(h.IDs,target); return found||other",1)
    // One exact runtime index as before; the range now writes a zero
    // private struct through the map place rather than reading comma-ok.
    // No composite producer or second index masks the projected store.
    write:=strings.Replace(renamed("MapWrite"),
        "for _,id:=range h.IDs{if _,found:=keys[id];found{return true}}",
        "var empty struct{}; for _,id:=range h.IDs{keys[id]=empty; return true}",1)
    rebound:=strings.Replace(renamed("ReplacedRangeKey"),
        "for _,id:=range h.IDs{if _,found:=keys[id];found{return true}}",
        "for _,id:=range h.IDs{id=target; if _,found:=keys[id];found{return true}}",1)
    wide:=strings.ReplaceAll(strings.ReplaceAll(renamed("WideSearch"),"SearchTable","WideTable"),"uint32","uint64")
    method:=`package base
import (
    "slices"
    "example.test/base/record"
)
type SearchTable struct{ Flag bool; IDs []uint32; Other []record.Item }
type WideTable struct{ Flag bool; IDs []uint64; Other []record.Item }
`+positive+explicit+derived+duplicate+write+rebound+wide
    value:=`package record
type Item struct{ Key uint32; Weight uint16 }
`
    workspace,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    runtimeProof:=typedIRPrepareNeutralSearchRuntime(t,workspace,method,value)
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    for _,tc:=range []struct{name,root string;accept bool;call,reason string}{
        {"valid","SearchTable.Contains",true,inferredCall,""},
        {"explicit","SearchTable.Explicit",true,explicitCall,""},
        {"derived","SearchTable.DerivedTarget",false,"","second operand is not exact checked scalar formal"},
        {"duplicate","SearchTable.DuplicateSearch",false,"","different exact private bool method and checked one opaque call"},
        {"write","SearchTable.MapWrite",false,"","method acquired nonlocal or projected mutation"},
        {"rebound","SearchTable.ReplacedRangeKey",false,"","different actual range key slot write"},
        {"wide","WideTable.WideSearch",false,"","exact checked uint32/map[uint32]struct{} to bool method ABI"},
    }{t.Run(tc.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
            baseMembers:[]archiveTestMember{{"fragment_search_method.go",method},{"record/value.go",value}}})
        out,diag:=filepath.Join(workspace,tc.name),filepath.Join(workspace,tc.name+".json")
        id:="go.method/v1:example.test/base#"+tc.root
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24",
            "--archive-admission-census-only","--archive-admission-focus",id,"--archive-admission-local-body","--archive-admission-local-fragment"}
        log,e:=os.Create(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;code:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();code=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if code!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different method report-only result: %d %s",code,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("method fragment emitted ordinary output")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||a.NormalFailure!=reject.Detail||!a.DiagnosticLocalFragment||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete{t.Fatal("different report-only source distinction")}
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.Complete||!focus.LocalFragmentRequested||focus.LocalBody==nil{t.Fatal("missing exact focused method diagnostics")}
        local:=focus.LocalBody
        observation:=local.Fragment
        if observation==nil||observation.Receipt!=nil||observation.MethodReceipt!=nil{t.Fatal("search method was treated as unrelated fragment profile")}
        r:=observation.SearchMethodReceipt
        if !tc.accept{
            if r!=nil||observation.Status!="refused"||!strings.Contains(observation.Failure,tc.reason)||
                local.Status!="local_ir_checked"{t.Fatalf("adjacent checked method did not reach its exact private refusal %q: %+v local=%+v",tc.reason,observation,local)}
            return
        }
        if local.Status!="local_ir_checked"||local.StartupExpanded||local.EmissionAuthority||
            local.Receiver==nil||len(local.Calls)!=1||len(local.ReturnedReceiverDescriptors)!=0||
            observation.Status!="fragment_rendered"||observation.Failure!=""||r==nil||r.Declaration.ID!=id||
            local.Declaration==nil||r.Declaration!=*local.Declaration||r.StartupAuthority||r.ApplicationAuthority||
            r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust)){
            t.Fatalf("different exact private search method receipt: %+v",observation)
        }
        want:=[]string{"let _g_search_slice =", "let _g_search_target =", "while _g_search_lo < _g_search_hi", ".lookup("}
        for _,marker:=range want{if !strings.Contains(r.Rust,marker){t.Fatalf("missing actual generated search/map operation %q",marker)}}
        if strings.Contains(r.Rust,"fn main(")||r.Receiver.GoType!="*example.test/base.SearchTable"||
            len(r.Params)!=2||r.Params[0].GoType!="uint32"||r.Params[1].GoType!="map[uint32]struct{}"||
            len(r.Results)!=1||r.Results[0].GoType!="bool"{t.Fatal("different actual private search ABI")}
        for _,asset:=range []string{"go_memory.rs","go_map.rs"}{
            count:=0
            for _,row:=range r.RuntimeAssets{if row.Path==asset{count++}}
            if count!=1{t.Fatalf("different actual runtime asset roster %s",asset)}
        }
        stock:=r.StockSearch
        if stock.Function!="slices.BinarySearch"||stock.Instance!=local.Calls[0].Instance||
            len(stock.TypeArguments)!=2||stock.TypeArguments[0]!="[]uint32"||stock.TypeArguments[1]!="uint32"||
            stock.ReceiverField!="IDs"||stock.ScalarFormal!="target"||
            stock.SourceSHA256!=externalSHA([]byte(tc.call))||
            stock.GoVersion!="go1.26.3"||len(stock.SlicesSources)!=5||len(stock.CmpSources)!=1||
            stock.GoLicenseSHA256!=externalSHA(typedIRSlicesEqualLicense){
            t.Fatalf("different actual source/stock private search receipt: %+v",stock)
        }
        if len(r.MetadataOnlyTypes)!=1||len(r.MetadataOnlyTypes[0].CanonicalLenSymbols)!=1||
            r.MetadataOnlyTypes[0].CanonicalLenUses!=2||r.MetadataOnlyTypes[0].CanonicalMapLenUses!=1{
            t.Fatalf("different actual slice/map len metadata census: %+v",r.MetadataOnlyTypes)
        }
        if runtimeProof!=nil{runtimeProof.run(t,tc.name,r)}
    })}
}
