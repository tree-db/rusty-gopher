package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "reflect"
    "strings"
    "testing"
)

// Actual selected checked source and explicit private fragment report-only; no execution.
// The only new lexical authority is an immutable same-file package
// array-length constant and the exact canonical stock method value.
func TestTypedIRFocusedEndianAppendLocalReportOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned archive source/profile")}
    archiveTestProfile(t)
    const positive=`func JoinBytes(a,b []byte) []byte {
    if len(b)==0{return a}
    a=append(a,b...)
    var fixed [Extent]byte
    binary.LittleEndian.PutUint32(fixed[:],uint32(len(b)))
    return append(a,fixed[:]...)
}
`
    renamed:=func(name string)string{return strings.Replace(positive,"JoinBytes(",name+"(",1)}
    other:=strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(renamed("Big16"),"[Extent]","[SmallExtent]"),"LittleEndian.PutUint32","BigEndian.PutUint16"),"uint32(len(b))","uint16(len(b))")
    paren:=renamed("Parenthesized")
    paren=strings.ReplaceAll(paren,"len(b)","len((b))")
    paren=strings.Replace(paren,"return a","return (a)",1)
    paren=strings.Replace(paren,"append(a,b...)","append((a),(b)...)",1)
    paren=strings.Replace(paren,"append(a,fixed[:]...)","append((a),fixed[:]...)",1)
    paren=strings.Replace(paren,"binary.LittleEndian.PutUint32","(binary.LittleEndian.PutUint32)",1)
    derived:=strings.Replace(renamed("Derived"),"uint32(len(b))","uint32(len(b)+1)",1)
    alias:=strings.Replace(renamed("AliasReceiver"),"binary.LittleEndian.PutUint32","OwnerAlias.PutUint32",1)
    literal:=strings.Replace(renamed("LiteralExtent"),"[Extent]","[4]",1)
    narrow:=strings.Replace(renamed("WrongWidth"),"[Extent]","[SmallExtent]",1)
    scalarAppend:=strings.Replace(renamed("NonSpread"),"append(a,b...)","append(a,b[0])",1)
    indirect:=strings.Replace(renamed("PointerReceiver"),"binary.LittleEndian.PutUint32","(&binary.LittleEndian).PutUint32",1)
    file:=`package base
import "encoding/binary"
const Extent = 4
const SmallExtent = 2
var OwnerAlias = binary.LittleEndian
//go:noinline
func UnenteredSourceOnlyBoundary() {}
`+positive+other+paren+derived+alias+literal+narrow+scalarAppend+indirect
    workspace,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    runtimeProof:=typedIRPrepareNeutralEndianRuntime(t,workspace,positive,other)
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    for _,tc:=range []struct{
        name,root string;accept,fragment bool;width int64;constant,owner,method,reason string
    }{
        {"valid","JoinBytes",true,false,4,"Extent","LittleEndian","PutUint32",""},
        {"big16","Big16",true,false,2,"SmallExtent","BigEndian","PutUint16",""},
        {"parenthesized","Parenthesized",true,false,4,"Extent","LittleEndian","PutUint32",""},
        {"no_emission","JoinBytes",true,true,4,"Extent","LittleEndian","PutUint32",""},
        {"heap_little32","JoinBytes",true,true,4,"Extent","LittleEndian","PutUint32",""},
        {"heap_clean","JoinBytes",true,true,4,"Extent","LittleEndian","PutUint32",""},
        {"heap_big16","Big16",true,true,2,"SmallExtent","BigEndian","PutUint16",""},
        {"heap_derived","Derived",false,true,0,"","","","stock scalar is not exact original trailer length conversion"},
        {"derived","Derived",false,false,0,"","","","stock scalar is not exact original trailer length conversion"},
        {"alias","AliasReceiver",false,false,0,"","","","stock value is not a canonical qualified owner"},
        {"literal","LiteralExtent",false,false,0,"","","","different checked package constant array length"},
        {"width","WrongWidth",false,false,0,"","","","different canonical fixed-width put signature"},
        {"nonspread","NonSpread",false,false,0,"","","","different exact first variadic byte append"},
        {"pointer","PointerReceiver",false,false,0,"","","","stock value is not a canonical qualified owner"},
    }{t.Run(tc.name,func(t *testing.T){
        clean:=tc.name=="heap_clean"
        fixture:=file
        if clean{fixture=strings.Replace(fixture,"//go:noinline\n","",1)}
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
            baseMembers:[]archiveTestMember{{"fragment_endian_append.go",fixture}}})
        out,diag:=filepath.Join(workspace,tc.name),filepath.Join(workspace,tc.name+".json")
        id:="go.func/v1:example.test/base#"+tc.root
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24",
            "--archive-admission-census-only","--archive-admission-focus",id,"--archive-admission-local-body"}
        if tc.fragment{os.Args=append(os.Args,"--archive-admission-local-fragment")}
        heap:=strings.HasPrefix(tc.name,"heap_")
        if heap{os.Args=append(os.Args,"--archive-admission-local-fragment-append-profile",heapMode)}
        log,e:=os.Create(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;code:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();code=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        reason:="unproved selected source directive"
        if clean{reason="explicit focused local fragment report-only observation; normal source preflight complete"}
        if code!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||
            !strings.Contains(reject.Detail,reason){
            t.Fatalf("different report-only source result: %d %s",code,raw)
        }
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused endian append emitted ordinary output")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.Emission!=nil||
            a==nil||!a.Complete||a.TypecheckStarted||a.DiagnosticFragmentOnlyStop!=clean||a.NormalFailure!=reject.Detail||a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete{
            t.Fatal("different report-only checked-source/ordinary graph distinction")
        }
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.Complete||focus.LocalBody==nil||len(focus.Bodies)!=1||focus.Bodies[0].ID!=id||len(focus.Sites)!=6{
            t.Fatalf("missing exact checked source focus: %+v",focus)
        }
        local:=focus.LocalBody
        proof:=local.EndianAppend
        if !tc.accept{
            if proof!=nil||local.Status!="refused"||!strings.Contains(local.Failure,tc.reason)||heap&&(local.Fragment==nil||local.Fragment.EndianAppendReceipt!=nil){
                t.Fatalf("adjacent checked source did not reach exact bounded refusal %q: %+v",tc.reason,local)
            };return
        }
        if local.Status!="local_ir_checked"||local.StartupExpanded||local.EmissionAuthority||local.Receiver!=nil||
            local.Declaration==nil||local.Declaration.ID!=id||len(local.Calls)!=1||proof==nil||proof.StartupAuthority||proof.EmissionAuthority||
            proof.ConstantName!=tc.constant||proof.ConstantValue!=tc.width||proof.Width!=tc.width||
            proof.StockOwner!=tc.owner||proof.StockMethod!=tc.method||len(proof.StockSelection)!=1||
            proof.ConstantDeclarationEnd<=proof.ConstantDeclarationStart||!proof.ConstantUse.Known||
            proof.ConstantDeclarationSHA256!=externalSHA([]byte(tc.constant+" = "+map[int64]string{2:"2",4:"4"}[tc.width]))||
            proof.BufferSymbol==0||proof.DestinationSymbol==0||proof.TrailerSymbol==0||proof.StockReceiverPlace==0||proof.StockReceiverValue==0||
            proof.StockCallableValue==0||proof.StockInstance==0||proof.PutView==0||proof.PutScalar==0||proof.FinalView==0||
            proof.PutView==proof.FinalView||proof.FirstAppendResult==0||proof.FinalAppendResult==0||
            proof.FirstAppendResult==proof.FinalAppendResult||proof.ReturnBlock==0||proof.EmptyReturnBlock==0||
            proof.ReturnBlock==proof.EmptyReturnBlock||local.Operations["append"]!=2||local.Operations["method_ref"]!=1||
            local.Operations["slice_view"]!=2||local.Operations["call"]!=1||len(local.Returns)!=2||len(local.Branches)!=1{
            t.Fatalf("different exact verified byte/endian local report: %+v proof=%+v",local,proof)
        }
        ownerPlaces,ownerLoads:=0,0
        for _,place:=range local.PlaceRows{
            if place.ID==proof.StockReceiverPlace&&place.Kind=="symbol"&&place.Symbol!=0&&place.Name==tc.owner&&place.Span.Known{
                ownerPlaces++
            }
        }
        for _,row:=range local.InstructionRows{
            if row.Op=="load"&&len(row.Places)==1&&row.Places[0]==proof.StockReceiverPlace&&
                len(row.Results)==1&&row.Results[0]==proof.StockReceiverValue{ownerLoads++}
        }
        if ownerPlaces!=1||ownerLoads!=1{t.Fatal("missing exact authenticated canonical stock place/load reporting")}
        call:=local.Calls[0]
        if call.Site.Package!="encoding/binary"||call.Site.Name!=tc.method||call.Site.Indirect||len(call.Site.Selection)!=1||
            call.Site.Selection[0]!=proof.StockSelection[0]||call.Instance!=proof.StockInstance||len(call.Inputs)!=2||
            call.Inputs[0]!="[]uint8"&&call.Inputs[0]!="[]byte"||len(call.Results)!=0{
            t.Fatalf("different checked stock method/receiver receipt: %+v",call)
        }
        if heap{
            if a.DiagnosticLocalFragmentAppendProfile!=heapMode||!a.DiagnosticLocalFragment||local.Fragment==nil||local.Fragment.Status!="fragment_rendered"||local.Fragment.Failure!=""||
                local.Fragment.Receipt!=nil||local.Fragment.MethodReceipt!=nil||local.Fragment.SearchMethodReceipt!=nil{t.Fatalf("different explicit private endian append observation: %+v",local.Fragment)}
            r:=local.Fragment.EndianAppendReceipt
            if r==nil||r.Declaration.ID!=id||r.StartupAuthority||r.ApplicationAuthority||r.HeapProfile!=heapMode||
                r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
                r.HeapReceiptSHA256!=externalSHA([]byte(r.HeapReceipt))||r.StockReceiverPackage!="encoding/binary"||
                r.StockReceiverName!=tc.owner||!r.StockReceiverGlobal||!r.StockReceiverExternal||r.StockReceiverSymbol==0||
                r.StockReceiverPlace!=proof.StockReceiverPlace||r.StockMethodInstance!=proof.StockInstance||r.StockMethodSymbol==0||
                r.StockLoadBlock!=r.StockMethodBlock||r.StockLoadIndex>=r.StockMethodIndex||r.StockReceiverRustRecord==""||
                !strings.Contains(r.TypesRust,"pub struct "+r.StockReceiverRustRecord+" {\n}")||
                strings.Count(r.Rust,".append_slice(")!=2||strings.Count(r.Rust,"crate::go_memory::qualified_heap_capacity")!=2||
                !strings.Contains(r.Rust,".to_"+map[string]string{"LittleEndian":"le","BigEndian":"be"}[tc.owner]+"_bytes()"){
                t.Fatalf("different exact private endian append emitted text/ABI: %+v",r)
            }
            var heapProof struct{Profile string `json:"profile"`; Flag string `json:"oracle_go_flag"`; Sources map[string]string `json:"go_source_sha256"`}
            if json.Unmarshal([]byte(r.HeapReceipt),&heapProof)!=nil||heapProof.Profile!=heapMode||heapProof.Flag!=heapBuildFlag||!reflect.DeepEqual(heapProof.Sources,heapSources){t.Fatal("different actual heap profile source receipt")}
            stock:=map[string]string{};for _,item:=range typedIREndianSourceFiles(){stock[item.file]=item.sum}
            if !reflect.DeepEqual(stock,r.StockSourceSHA256)||!typedIRStockInventorySameSet(r.StockSelectedGoFiles,[]string{"binary.go","native_endian_little.go","varint.go"})||
                !typedIRStockInventorySameSet(r.StockCompiledGoFiles,r.StockSelectedGoFiles){t.Fatal("different exact selected binary stock source receipt")}
            symbols:=0
            for _,p:=range local.PlaceRows{if p.ID==r.StockReceiverPlace&&p.Symbol==r.StockReceiverSymbol&&p.Kind=="symbol"{symbols++}}
            if symbols!=1||len(r.RuntimeAssets)<2||r.RuntimeAssets[0].SHA256!=externalSHA([]byte(genericMemoryRuntime))||r.RuntimeAssets[1].SHA256!=externalSHA(typedIRCallableRuntime()){t.Fatal("different actual stock symbol or runtime asset custody")}
            if runtimeProof!=nil{runtimeProof.runEndian(t,tc.name,r,tc.width,tc.owner)}
        }else if tc.fragment{
            if local.Fragment==nil||local.Fragment.Status!="refused"||local.Fragment.Receipt!=nil||local.Fragment.MethodReceipt!=nil||
                local.Fragment.SearchMethodReceipt!=nil||local.Fragment.EndianAppendReceipt!=nil||local.Fragment.Failure!="focused endian append is verified local IR only"{
                t.Fatal("local proof gave unrequested/unsupported fragment authority")
            }
        }else if local.Fragment!=nil{t.Fatal("unrequested fragment observation")}
    })}
}
