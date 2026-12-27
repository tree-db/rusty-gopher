package compiler

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveDiagnosticFocusedSourceCalls(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    source:=`package base
import (
    "encoding/binary"
    "slices"
    "unsafe"
)
func FocusLeaf() int { return len([]byte{1}) }
func FocusNested() int { return 7 }
func FocusAsync() {}
func FocusDeferred() {}
func FocusUnsafe(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }
func FocusLocalBody(v uint64) int { var buf [binary.MaxVarintLen64]byte; return binary.PutUvarint(buf[:],v) }
var FocusGlobalValue int
func FocusGlobalBody() int { return FocusGlobalValue }
func FocusLocalConstBody() int { const n=10; return n }
func FocusLocalNilBody() []byte { return nil }
const FocusPackageConst=7
func FocusPackageConstBody() int { return FocusPackageConst }
type FocusReceiver struct{}
func (FocusReceiver) Read() int { return 1 }
type FocusLocalReceiver struct{ marker int; data []uint32 }
func (h *FocusLocalReceiver) Has(ids map[uint32]struct{}) bool {
    if h==nil || len(h.data)==0 || ids==nil || len(ids)==0 { return false }
    for _,id:=range h.data { if _,ok:=ids[id];ok { return true } }
    return false
}
func (h *FocusLocalReceiver) Search(target uint32) bool {
    if h==nil || len(h.data)==0 { return false }
    _,found:=slices.BinarySearch(h.data,target)
    return found
}
func (h *FocusLocalReceiver) Write() bool { h.data=nil; return true }
func (h *FocusLocalReceiver) Escape() *FocusLocalReceiver { return h }
type FocusRangeRef struct{ ptr *int }
type FocusRangeNestedRef struct{ inner [1]FocusRangeRef }
type FocusRangeValue struct{ a [2]uint32; b bool }
type FocusLocalRangeReceiver struct{ direct []*int; nested []FocusRangeNestedRef; values []FocusRangeValue }
func (h *FocusLocalRangeReceiver) DirectAlias() *int {
    for _,p:=range h.direct { return p }
    return nil
}
func (h *FocusLocalRangeReceiver) NestedAlias(fallback FocusRangeNestedRef) FocusRangeNestedRef {
    for _,v:=range h.nested { return v }
    return fallback
}
func (h *FocusLocalRangeReceiver) IndexOnly() int {
    for i:=range h.direct { return i }
    return -1
}
func (h *FocusLocalRangeReceiver) BlankValue() int {
    for i,_:=range h.nested { return i }
    return -1
}
func (h *FocusLocalRangeReceiver) ValueOnly(fallback FocusRangeValue) FocusRangeValue {
    for _,v:=range h.values { return v }
    return fallback
}
type FocusIndexedRecord struct{ tag uint8; data []uint16 }
type FocusIndexedOwner struct{ pad bool; records []FocusIndexedRecord }
var FocusGlobalIndex int
func (h *FocusIndexedOwner) Lookup(needle uint8) []uint16 {
    if h==nil || len(h.records)==0 { return nil }
    lo,hi:=0,len(h.records)
    for lo<hi {
        mid:=int(uint(lo+hi)>>1)
        if h.records[mid].tag<needle { lo=mid+1 } else { hi=mid }
    }
    if lo<len(h.records) && h.records[lo].tag==needle { return h.records[lo].data }
    return nil
}
func (h *FocusIndexedOwner) Mutate(i int) { h.records[i].tag=1 }
func (h *FocusIndexedOwner) Address(i int) *uint8 { return &h.records[i].tag }
func (h *FocusIndexedOwner) Whole(i int) FocusIndexedRecord { return h.records[i] }
func (h *FocusIndexedOwner) AliasTemp(i int) []uint16 { v:=h.records[i].data; return v }
func (h *FocusIndexedOwner) GlobalIndex() []uint16 { return h.records[FocusGlobalIndex].data }
func FocusRoot(f func() int) int {
    var buf [binary.MaxVarintLen64]byte
    a:=binary.PutUvarint(buf[:],300)
    b:=FocusLeaf()
    c:=f()
    d:=func() int { return FocusNested() }()
    go FocusAsync()
    defer FocusDeferred()
    return a+b+c+d
}
`
    // A separate legal ordinary direct chain crosses exactly the
    // focused body budget, without any runtime or unsafe execution.
    for i:=0;i<=typedIRArchiveFocusMaxBodies;i++{
        if i==typedIRArchiveFocusMaxBodies{source+=fmt.Sprintf("func FocusWide%d() int { return 1 }\n",i)
        }else{source+=fmt.Sprintf("func FocusWide%d() int { return FocusWide%d() }\n",i,i+1)}
    }
    source+="func FocusLargeReceiver() int { x:=struct { FocusReceiver; "
    for i:=0;i<400;i++{source+=fmt.Sprintf("F%d int; ",i)}
    source+="}{}; return x.Read() }\n"
    // A legal but unvisited sibling signature exceeds the small focus
    // display cap. Its actual compact declaration remains checked and
    // must not spend the requested root's receipt budget merely to index.
    source+="func FocusUnusedWideSignature(x struct { "
    for i:=0;i<120;i++{source+=fmt.Sprintf("F%d int; ",i)}
    source+="}) int { return 0 }\n"
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"focus_extra.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const prefix="go.func/v1:example.test/base#"
    run:=func(name,root string,compact,local bool)(Reject,*typedIRArchiveDiagnosticFocusedCalls){
        t.Helper()
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-focus",root}
        if compact{args=append(args,"--archive-admission-census-only")}
        if local{args=append(args,"--archive-admission-local-body")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual focus source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused source-only report emitted a project")}
        if !compact{
            if !strings.Contains(reject.Detail,"requires census-only reporting"){t.Fatalf("unscoped focus not refused: %+v",reject)}
            if _,e=os.Lstat(diagnostics);!os.IsNotExist(e){t.Fatal("invalid focus created a report")}
            return reject,nil
        }
        reportRaw,e:=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(reportRaw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||admission.DiagnosticLocalBody!=local||
            admission.ArchiveModuleLimit!=24||report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||
            len(report.Functions)!=0||len(report.OverrideCandidates)!=0||!strings.Contains(reject.Detail,"focus_extra.go"){
            t.Fatal("focused source report acquired other graph/source authority")
        }
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||!checked.CensusOnly||checked.TypecheckedPackages!=3||
            checked.SourceCalls!=nil||checked.SourceReferences!=nil||checked.StartupRoots!=nil||checked.FocusedSourceCalls==nil{
            t.Fatal("focused reporting changed actual compact checker completeness or optional graphs")
        }
        focus:=checked.FocusedSourceCalls
        if focus.Schema!="go2rust-archive-diagnostic-focused-source-calls/v1"||focus.Root!=root||focus.LocalBodyRequested!=local{
            t.Fatal("different actual focused declaration identity")
        }
        baseWork:=checked.FocusedBaseWork
        if baseWork==nil||baseWork.FileBytes<=0||baseWork.FileBytes>typedIRArchiveFocusedBaseFileMax||
            baseWork.HashBytes<baseWork.FileBytes||baseWork.HashBytes>3*baseWork.FileBytes||
            baseWork.TypeBudgetBytes<=0||baseWork.TypeBudgetBytes>typedIRArchiveFocusedBaseTypeMax||
            baseWork.ReceiptBudgetBytes<=0||baseWork.ReceiptBudgetBytes>typedIRArchiveFocusedBaseReceiptMax{
            t.Fatal("focused complete compact census lacks bounded base work")
        }
        if focus.Complete&&focus.IndexedOwners==1{
            sum:=0
            for _,owner:=range checked.Packages{if owner.Package=="example.test/base"{for _,file:=range owner.Sources{sum+=file.Bytes}}}
            if sum<=0||focus.HashBytes<=0||focus.HashBytes>3*sum||focus.TypeDisplayBudgetBytes<=0||focus.TypeDisplayBudgetBytes>typedIRArchiveFocusTypeBudgetMax||
                focus.ReceiptBudgetBytes<=0||focus.ReceiptBudgetBytes>typedIRArchiveFocusReceiptMax{
                t.Fatal("focused source work lost once-per-file and bounded visited receipt accounting")
            }
        }
        if !local&&focus.LocalBody!=nil{t.Fatal("ordinary focused receipt acquired unrequested local IR")}
        return reject,focus
    }
    run("invalid",prefix+"FocusRoot",false,false)
    first,focus:=run("focused",prefix+"FocusRoot",true,false)
    if !focus.Complete||focus.Status!="complete_static_census"||focus.Failure!=""||focus.IndexedOwners!=1||
        len(focus.Bodies)!=2||focus.Bodies[0].ID!=prefix+"FocusRoot"||focus.Bodies[1].ID!=prefix+"FocusLeaf"||len(focus.Sites)!=8{
        t.Fatalf("different exact bounded focused bodies and sites: %+v",focus)
    }
    observed:=map[string]bool{}
    for _,edge:=range focus.Sites{
        site:=edge.Site
        if site.GoFile!="@modules/example.test/base@v1.0.0/focus_extra.go"||site.Start<0||site.End<=site.Start||site.End>len(source)||
            site.GoSHA256!=externalSHA([]byte(source))||site.SHA256!=externalSHA([]byte(source[site.Start:site.End])){
            t.Fatal("focused call not bound to exact source bytes")
        }
        switch source[site.Start:site.End]{
        case "binary.PutUvarint(buf[:],300)":
            observed["opaque"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="opaque_callable"&&site.Package=="encoding/binary"&&site.Name=="PutUvarint"&&edge.Boundary=="opaque_package"&&site.Target==""
        case "FocusLeaf()":
            observed["direct"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="direct_function"&&site.Target==prefix+"FocusLeaf"&&edge.Boundary==""
        case "f()":
            observed["indirect"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="indirect"&&edge.Boundary=="indirect"&&site.Target==""
        case "func() int { return FocusNested() }()":
            observed["closure"]=site.Owner==prefix+"FocusRoot"&&site.Kind=="closure"&&edge.Boundary=="closure"
        case "FocusNested()":
            observed["nested"]=site.Owner==prefix+"FocusRoot"&&site.ClosureDepth==1&&site.Target==prefix+"FocusNested"&&edge.Boundary=="nested_closure"
        case "FocusAsync()":
            observed["go"]=site.Owner==prefix+"FocusRoot"&&site.Invocation=="go"&&site.Target==prefix+"FocusAsync"&&edge.Boundary=="go_invocation"
        case "FocusDeferred()":
            observed["defer"]=site.Owner==prefix+"FocusRoot"&&site.Invocation=="defer"&&site.Target==prefix+"FocusDeferred"&&edge.Boundary=="defer_invocation"
        case "len([]byte{1})":
            observed["builtin"]=site.Owner==prefix+"FocusLeaf"&&site.Kind=="builtin"&&edge.Boundary==""
        default:t.Fatalf("unexpected focused call bytes %q",source[site.Start:site.End])
        }
    }
    if len(observed)!=8{t.Fatal("incomplete exact focused edge roster")}
    for name,ok:=range observed{if !ok{t.Fatalf("different exact focused edge %s",name)}}
    missing,unavailable:=run("unavailable",prefix+"MissingFocusRoot",true,false)
    if first!=missing||unavailable.Complete||unavailable.Status!="root_unavailable"||unavailable.Failure==""||
        len(unavailable.Bodies)!=0||len(unavailable.Sites)!=0{t.Fatal("unavailable focus claimed body or edge evidence")}
    limited,wide:=run("bounded",prefix+"FocusWide0",true,false)
    if first!=limited||wide.Complete||wide.Status!="incomplete"||!strings.Contains(wide.Failure,"body budget exceeded")||
        len(wide.Bodies)!=0||len(wide.Sites)!=0{t.Fatal("bounded focus reported a partial graph as complete")}
    large,largeFocus:=run("large-receiver",prefix+"FocusLargeReceiver",true,false)
    if first!=large||largeFocus.Complete||largeFocus.Status!="incomplete"||!strings.Contains(largeFocus.Failure,"type display exceeds bound")||
        len(largeFocus.Bodies)!=0||len(largeFocus.Sites)!=0{t.Fatal("large receiver was rendered beyond focus budget")}
    same,localFocus:=run("local-body",prefix+"FocusLocalBody",true,true)
    body:=localFocus.LocalBody
    if first!=same||!localFocus.Complete||len(localFocus.Bodies)!=1||body==nil||body.Status!="local_ir_checked"||
        body.Schema!="go2rust-archive-diagnostic-focused-local-ir/v1"||body.Root!=prefix+"FocusLocalBody"||
        body.Declaration==nil||*body.Declaration!=localFocus.Bodies[0]||body.StartupExpanded||body.EmissionAuthority||
        body.Blocks<1||body.Instructions<5||body.Values<2||body.Places<1||body.Operations["declare"]<1||
        body.Operations["zero"]<1||body.Operations["store"]!=1||body.Operations["slice_view"]<1||body.Operations["call"]!=1||len(body.Calls)!=1{
        t.Fatalf("different actual locally lowered and verified body: %+v",body)
    }
    call:=body.Calls[0]
    if call.Site.Owner!=prefix+"FocusLocalBody"||call.Site.Package!="encoding/binary"||call.Site.Name!="PutUvarint"||
        source[call.Site.Start:call.Site.End]!="binary.PutUvarint(buf[:],v)"||call.Signature==""||
        len(call.Inputs)!=2||(call.Inputs[0]!="[]byte"&&call.Inputs[0]!="[]uint8")||call.Inputs[1]!="uint64"||
        len(call.Results)!=1||call.Results[0]!="int"{
        t.Fatalf("different exact verified local stock call ABI: %+v",call)
    }
    // Exact verified local SSA/Place linkage, not merely operation names.
    if len(body.FormalRows)!=1||body.FormalRows[0].Index!=0||body.FormalRows[0].Name!="v"||body.FormalRows[0].Type!="uint64"||
        body.FormalRows[0].Symbol==0||!body.FormalRows[0].Span.Known||
        source[body.FormalRows[0].Span.Start:body.FormalRows[0].Span.End]!="v"{
        t.Fatal("actual checked formal-to-local-symbol identity differs")
    }
    formalSymbol:=body.FormalRows[0].Symbol
    places:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
    var arraySymbol IRSymbolID
    for _,place:=range body.PlaceRows{
        places[place.ID]=place
        if place.Kind=="symbol"&&place.Name=="buf"&&place.ArrayLength!=nil&&*place.ArrayLength==10{
            if arraySymbol!=0&&arraySymbol!=place.Symbol{t.Fatal("different actual array storage symbols")}
            arraySymbol=place.Symbol
        }
    }
    if arraySymbol==0{t.Fatal("actual fixed array local IR storage missing")}
    var zero,view,formalValue,callResult IRValueID
    declared,stored:=false,false
    for _,op:=range body.InstructionRows{
        switch op.Op{
        case "declare":
            if op.Symbol==arraySymbol{declared=true}
        case "zero":
            if (op.Type=="[10]byte"||op.Type=="[10]uint8")&&len(op.Results)==1{zero=op.Results[0]}
        case "store":
            if len(op.Places)==1&&len(op.Inputs)==1&&places[op.Places[0]].Symbol==arraySymbol&&zero!=0&&op.Inputs[0]==zero{stored=true}
        case "slice_view":
            if stored&&len(op.Places)==1&&places[op.Places[0]].Symbol==arraySymbol&&op.BoundMask==0&&len(op.Results)==1&&
                op.Span.Known&&source[op.Span.Start:op.Span.End]=="buf[:]"{view=op.Results[0]}
        case "load":
            if len(op.Places)==1&&places[op.Places[0]].Symbol==formalSymbol&&len(op.Results)==1&&op.Span.Known&&
                source[op.Span.Start:op.Span.End]=="v"{formalValue=op.Results[0]}
        case "call":
            if len(op.Inputs)==2&&view!=0&&formalValue!=0&&op.Inputs[0]==view&&op.Inputs[1]==formalValue&&len(op.Results)==1&&op.Span.Known&&
                op.Span.Start==call.Site.Start&&op.Span.End==call.Site.End{callResult=op.Results[0]}
        }
    }
    if !declared||!stored||view==0||formalValue==0||callResult==0||len(body.Returns)!=1||body.Returns[0].UseResultSlots||
        len(body.Returns[0].Inputs)!=1||body.Returns[0].Inputs[0]!=callResult{
        t.Fatal("verified local array initialization/view/stock call/return linkage differs")
    }
    again,globalFocus:=run("local-global-refusal",prefix+"FocusGlobalBody",true,true)
    if first!=again||!globalFocus.Complete||globalFocus.LocalBody==nil||globalFocus.LocalBody.Status!="refused"||
        !strings.Contains(globalFocus.LocalBody.Failure,"non-private variable")||globalFocus.LocalBody.Blocks!=0||len(globalFocus.LocalBody.Calls)!=0{
        t.Fatal("local body diagnostic accepted unproved global storage")
    }
    same,constFocus:=run("local-const",prefix+"FocusLocalConstBody",true,true)
    if first!=same||constFocus.LocalBody==nil||constFocus.LocalBody.Status!="local_ir_checked"||
        constFocus.LocalBody.Operations["const"]!=1||len(constFocus.LocalBody.Calls)!=0||constFocus.LocalBody.EmissionAuthority{
        t.Fatal("exact local checked constant body not independently verified")
    }
    same,nilFocus:=run("local-nil",prefix+"FocusLocalNilBody",true,true)
    if first!=same||nilFocus.LocalBody==nil||nilFocus.LocalBody.Status!="local_ir_checked"||len(nilFocus.LocalBody.Calls)!=0||
        nilFocus.LocalBody.EmissionAuthority||len(nilFocus.LocalBody.Returns)!=1||len(nilFocus.LocalBody.Returns[0].Inputs)!=1{
        t.Fatal("canonical checked nil body not independently verified")
    }
    nilValue:=nilFocus.LocalBody.Returns[0].Inputs[0]
    foundNilType:=false
    for _,row:=range nilFocus.LocalBody.ValueRows{if row.ID==nilValue&&(row.Type=="[]byte"||row.Type=="[]uint8"){foundNilType=true}}
    if !foundNilType{t.Fatal("canonical nil result lost exact checked contextual byte slice type")}
    same,packageConst:=run("package-const-refused",prefix+"FocusPackageConstBody",true,true)
    if first!=same||packageConst.LocalBody==nil||packageConst.LocalBody.Status!="refused"||
        !strings.Contains(packageConst.LocalBody.Failure,"non-stock package constant"){
        t.Fatal("local body accepted unproved package-scope constant")
    }
    const methodPrefix="go.method/v1:example.test/base#FocusLocalReceiver."
    same,method:=run("focused-local-method",methodPrefix+"Has",true,true)
    mb:=method.LocalBody
    if first!=same||mb==nil||mb.Status!="local_ir_checked"||mb.Root!=methodPrefix+"Has"||
        mb.StartupExpanded||mb.EmissionAuthority||mb.Receiver==nil||mb.Receiver.Symbol==0||mb.Receiver.Type==""||mb.Receiver.Name!="h"||mb.Receiver.Index!=-1||!mb.Receiver.Span.Known||source[mb.Receiver.Span.Start:mb.Receiver.Span.End]!="h"||
        mb.Operations["is_nil"]!=2||mb.Operations["map_lookup"]!=1||mb.Operations["range_init"]!=1||
        mb.Operations["range_next"]<1||len(mb.Branches)==0||len(mb.Calls)!=0{
        t.Fatalf("different exact private focused receiver method: %+v",mb)
    }
    fields:=0
    for _,place:=range mb.PlaceRows{
        if place.Kind=="field"{
            if len(place.Field)!=1||place.Field[0]!=1||!place.Span.Known||
                source[place.Span.Start:place.Span.End]!="h.data"{t.Fatal("different verified receiver field source path")}
            fields++
        }
    }
    if fields!=2{t.Fatal("different actual checked method field place census",fields)}
    rangeState:=false
    for _,row:=range mb.ValueRows{if row.Type=="range_state<[]uint32,int,uint32>"{rangeState=true}}
    if !rangeState{t.Fatal("verified method slice range state lost exact source/key/value types")}
    // The actual lookup's checked presence bit must reach a branch,
    // directly or through its verified private local ok slot.
    checkReadPath:=func(body *typedIRArchiveDiagnosticLocalBodyReport,sourceValue IRValueID,slot string,uses [][]IRValueID)bool{
        places:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
        for _,p:=range body.PlaceRows{places[p.ID]=p}
        values:=map[IRValueID]bool{sourceValue:true}
        var symbol IRSymbolID
        for _,op:=range body.InstructionRows{
            if op.Op=="store"&&len(op.Inputs)==1&&op.Inputs[0]==sourceValue&&len(op.Places)==1{
                p:=places[op.Places[0]]
                if p.Name==slot&&p.Symbol!=0{symbol=p.Symbol}
            }
            if op.Op=="load"&&symbol!=0&&len(op.Places)==1&&places[op.Places[0]].Symbol==symbol&&len(op.Results)==1{
                values[op.Results[0]]=true
            }
        }
        for _,ids:=range uses{if len(ids)==1&&values[ids[0]]{return true}}
        return false
    }
    if len(mb.FormalRows)!=1||mb.FormalRows[0].Name!="ids"||mb.FormalRows[0].Symbol==0{t.Fatal("actual checked map formal identity missing")}
    methodPlaces:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
    producers:=map[IRValueID]typedIRArchiveLocalIRInstruction{}
    for _,p:=range mb.PlaceRows{methodPlaces[p.ID]=p}
    for _,op:=range mb.InstructionRows{for _,id:=range op.Results{producers[id]=op}}
    var rangeStateID,rangePresent,rangeElement,present IRValueID
    var lookup typedIRArchiveLocalIRPlace
    for _,op:=range mb.InstructionRows{
        switch op.Op{
        case "range_init":
            if rangeStateID!=0||len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("different method slice range init")}
            load:=producers[op.Inputs[0]]
            if load.Op!="load"||len(load.Places)!=1||methodPlaces[load.Places[0]].Kind!="field"{t.Fatal("range source not actual receiver field load")}
            rangeStateID=op.Results[0]
        case "range_next":
            if rangeStateID==0||len(op.Inputs)!=1||op.Inputs[0]!=rangeStateID||len(op.Results)!=3{t.Fatal("different method slice range next")}
            rangePresent=op.Results[0];rangeElement=op.Results[2]
        case "map_lookup":
            if present!=0||len(op.Results)!=2||len(op.Places)!=1{t.Fatal("checked comma-ok map lookup lost results")}
            lookup=methodPlaces[op.Places[0]];present=op.Results[1]
        }
    }
    var idSymbol IRSymbolID
    for _,op:=range mb.InstructionRows{
        if op.Op=="store"&&len(op.Inputs)==1&&op.Inputs[0]==rangeElement&&len(op.Places)==1{
            place:=methodPlaces[op.Places[0]]
            if place.Name=="id"&&place.Symbol!=0{idSymbol=place.Symbol}
        }
    }
    loadedSymbol:=func(id IRValueID)IRSymbolID{
        op:=producers[id]
        if op.Op!="load"||len(op.Places)!=1{return 0}
        return methodPlaces[op.Places[0]].Symbol
    }
    if rangeStateID==0||rangePresent==0||rangeElement==0||present==0||lookup.Kind!="index"||
        idSymbol==0||loadedSymbol(lookup.Base)!=mb.FormalRows[0].Symbol||loadedSymbol(lookup.Index)!=idSymbol{
        t.Fatal("actual method receiver range/map lookup source dataflow differs")
    }
    branches:=[][]IRValueID{}
    for _,br:=range mb.Branches{branches=append(branches,br.Inputs)}
    if !checkReadPath(mb,rangePresent,"",branches)||!checkReadPath(mb,present,"ok",branches){t.Fatal("actual range/map presence results lost checked branch linkage")}
    same,search:=run("focused-local-method-generic-opaque",methodPrefix+"Search",true,true)
    sb:=search.LocalBody
    if first!=same||sb==nil||sb.Status!="local_ir_checked"||sb.Root!=methodPrefix+"Search"||
        sb.StartupExpanded||sb.EmissionAuthority||sb.Receiver==nil||sb.Receiver.Symbol==0||sb.Receiver.Name!="h"||len(sb.Calls)!=1{
        t.Fatalf("different exact private method opaque generic instance: %+v",sb)
    }
    actual:=sb.Calls[0]
    if !actual.Site.Generic||actual.Site.Package!="slices"||actual.Site.Name!="BinarySearch"||
        source[actual.Site.Start:actual.Site.End]!="slices.BinarySearch(h.data,target)"||
        actual.Instance==0||len(actual.TypeArgs)!=2||actual.TypeArgs[0]!="[]uint32"||actual.TypeArgs[1]!="uint32"||
        len(actual.Inputs)!=2||actual.Inputs[0]!="[]uint32"||actual.Inputs[1]!="uint32"||
        len(actual.Results)!=2||actual.Results[0]!="int"||actual.Results[1]!="bool"{
        t.Fatalf("different actual verified canonical opaque generic call: %+v",actual)
    }
    var found IRValueID
    for _,op:=range sb.InstructionRows{if op.Op=="call"&&op.Instance==actual.Instance&&len(op.Results)==2{found=op.Results[1]}}
    returns:=[][]IRValueID{}
    for _,ret:=range sb.Returns{returns=append(returns,ret.Inputs)}
    if found==0||!checkReadPath(sb,found,"found",returns){t.Fatal("actual opaque generic found result lost checked return linkage")}
    const rangePrefix="go.method/v1:example.test/base#FocusLocalRangeReceiver."
    for _,name:=range []string{"DirectAlias","NestedAlias"}{
        same,refused:=run("focused-local-method-range-alias-refused-"+name,rangePrefix+name,true,true)
        r:=refused.LocalBody
        if first!=same||r==nil||r.Status!="refused"||
            !strings.Contains(r.Failure,"unproved direct receiver field selection")||r.Blocks!=0||r.Values!=0||r.EmissionAuthority{
            t.Fatalf("receiver-derived range element alias accepted %s: %+v",name,r)
        }
    }
    for _,name:=range []string{"IndexOnly","BlankValue"}{
        same,checked:=run("focused-local-method-range-index-only-"+name,rangePrefix+name,true,true)
        r:=checked.LocalBody
        if first!=same||r==nil||r.Status!="local_ir_checked"||r.Receiver==nil||r.EmissionAuthority||
            r.Operations["len"]!=1||r.Operations["range_init"]!=0||r.Operations["range_next"]!=0{
            t.Fatalf("actual index-only receiver range lost counted length proof %s: %+v",name,r)
        }
    }
    same,copyOnly:=run("focused-local-method-range-value-only",rangePrefix+"ValueOnly",true,true)
    if r:=copyOnly.LocalBody;first!=same||r==nil||r.Status!="local_ir_checked"||r.Receiver==nil||r.EmissionAuthority||
        r.Operations["range_init"]!=1||r.Operations["range_next"]!=1{
        t.Fatalf("actual transitively reference-free receiver range value refused: %+v",r)
    }
    const indexedPrefix="go.method/v1:example.test/base#FocusIndexedOwner."
    same,indexed:=run("focused-local-method-indexed-descriptor",indexedPrefix+"Lookup",true,true)
    ib:=indexed.LocalBody
    if first!=same||ib==nil||ib.Status!="local_ir_checked"||ib.EmissionAuthority||ib.StartupExpanded||ib.Receiver==nil||
        len(ib.Calls)!=0||len(ib.Returns)!=3||len(ib.Jumps)==0||len(ib.Branches)==0{
        t.Fatalf("different actual checked indexed receiver method: %+v",ib)
    }
    ip:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
    iv:=map[IRValueID]typedIRArchiveLocalIRInstruction{}
    it:=map[IRValueID]string{}
    for _,p:=range ib.PlaceRows{ip[p.ID]=p}
    for _,v:=range ib.ValueRows{it[v.ID]=v.Type}
    for _,op:=range ib.InstructionRows{for _,id:=range op.Results{iv[id]=op}}
    textOf:=func(span typedIRArchiveLocalIRSpan)string{if !span.Known{return ""};return source[span.Start:span.End]}
    loadName:=func(id IRValueID)string{
        op:=iv[id]
        if op.Op!="load"||len(op.Places)!=1{return ""}
        return ip[op.Places[0]].Name
    }
    indexedFields:=map[string]typedIRArchiveLocalIRPlace{}
    directFields:=0
    for _,p:=range ib.PlaceRows{
        if p.Kind!="field"{continue}
        text:=textOf(p.Span)
        if text=="h.records"{
            if len(p.Field)!=1||p.Field[0]!=1{t.Fatal("actual receiver field ordinal differs")}
            directFields++
        }else{
            if indexedFields[text].ID!=0{t.Fatal("duplicate actual nested field")}
            indexedFields[text]=p
        }
    }
    if directFields!=6||len(indexedFields)!=3{t.Fatal("actual nested receiver source field census differs")}
    for _,row:=range []struct{selector,index string;ordinal int}{
        {"h.records[mid].tag","mid",0},{"h.records[lo].tag","lo",0},{"h.records[lo].data","lo",1},
    }{
        field:=indexedFields[row.selector];place:=ip[field.Parent];baseLoad:=iv[place.Base]
        if field.ID==0||len(field.Field)!=1||field.Field[0]!=row.ordinal||place.Kind!="index"||
            textOf(place.Span)!="h.records["+row.index+"]"||loadName(place.Index)!=row.index||
            baseLoad.Op!="load"||len(baseLoad.Places)!=1||textOf(ip[baseLoad.Places[0]].Span)!="h.records"{
            t.Fatal("actual indexed field lacks checked receiver descriptor/index provenance",row.selector)
        }
    }
    opAt:=func(text,kind string)typedIRArchiveLocalIRInstruction{
        var found typedIRArchiveLocalIRInstruction
        for _,op:=range ib.InstructionRows{if op.Op==kind&&textOf(op.Span)==text{
            if found.Op!=""{t.Fatal("duplicate actual source operation",text,kind)}
            found=op
        }}
        if found.Op==""{t.Fatal("missing actual source operation",text,kind)}
        return found
    }
    plus:=opAt("lo+hi","binary");unsigned:=opAt("uint(lo+hi)","convert");shift:=opAt("uint(lo+hi)>>1","binary");mid:=opAt("int(uint(lo+hi)>>1)","convert")
    if plus.Token!="+"||len(plus.Inputs)!=2||loadName(plus.Inputs[0])!="lo"||loadName(plus.Inputs[1])!="hi"||
        len(unsigned.Inputs)!=1||unsigned.Inputs[0]!=plus.Results[0]||it[unsigned.Results[0]]!="uint"||
        shift.Token!=">>"||len(shift.Inputs)!=2||shift.Inputs[0]!=unsigned.Results[0]||iv[shift.Inputs[1]].ScalarConstant!="1"||
        len(mid.Inputs)!=1||mid.Inputs[0]!=shift.Results[0]||it[mid.Results[0]]!="int"{
        t.Fatal("actual lower-bound midpoint operation chain differs")
    }
    indexedStored:=func(value IRValueID,name string)bool{
        for _,op:=range ib.InstructionRows{if op.Op=="store"&&len(op.Inputs)==1&&op.Inputs[0]==value&&len(op.Places)==1&&ip[op.Places[0]].Name==name{return true}}
        return false
    }
    loNext:=opAt("mid+1","binary")
    if !indexedStored(mid.Results[0],"mid")||loNext.Token!="+"||len(loNext.Inputs)!=2||loadName(loNext.Inputs[0])!="mid"||
        iv[loNext.Inputs[1]].ScalarConstant!="1"||!indexedStored(loNext.Results[0],"lo"){t.Fatal("actual midpoint/lo update slot provenance differs")}
    hiStored:=false
    for _,op:=range ib.InstructionRows{if op.Op=="store"&&len(op.Inputs)==1&&len(op.Places)==1&&ip[op.Places[0]].Name=="hi"&&loadName(op.Inputs[0])=="mid"{hiStored=true}}
    if !hiStored{t.Fatal("actual midpoint hi update slot provenance differs")}
    loop:=opAt("lo<hi","binary");backedge:=false
    for _,edge:=range ib.Jumps{if edge.Target==loop.Block&&edge.Block>loop.Block{backedge=true}}
    if !backedge{t.Fatal("actual lower-bound loop backedge missing")}
    finalGuard:=opAt("lo<len(h.records)","binary")
    var tagLoad,descriptorLoad typedIRArchiveLocalIRInstruction
    for _,op:=range ib.InstructionRows{if op.Op=="load"&&len(op.Places)==1{
        if op.Places[0]==indexedFields["h.records[lo].tag"].ID{tagLoad=op}
        if op.Places[0]==indexedFields["h.records[lo].data"].ID{descriptorLoad=op}
    }}
    guarded:=false
    for _,edge:=range ib.Branches{if len(edge.Inputs)==1&&edge.Inputs[0]==finalGuard.Results[0]&&len(edge.Targets)==2&&edge.Targets[0]==tagLoad.Block{guarded=true}}
    if !guarded||len(descriptorLoad.Results)!=1{t.Fatal("actual final short-circuit/returned descriptor path missing")}
    returned:=false
    for _,ret:=range ib.Returns{if !ret.UseResultSlots&&len(ret.Inputs)==1&&ret.Inputs[0]==descriptorLoad.Results[0]{returned=true}}
    if !returned||len(ib.ReturnedReceiverDescriptors)!=1{t.Fatal("actual returned descriptor is not exact field load")}
    alias:=ib.ReturnedReceiverDescriptors[0]
    returnField:=indexedFields["h.records[lo].data"]
    rootLoad:=iv[ip[returnField.Parent].Base]
    if alias.Field!=returnField.ID||alias.Index!=returnField.Parent||alias.RootField!=rootLoad.Places[0]||
        alias.Descriptor!=descriptorLoad.Results[0]||textOf(alias.Source)!="h.records[lo].data"{
        t.Fatal("actual returned receiver descriptor alias receipt lost exact source ancestry")
    }
    for _,name:=range []string{"Mutate","Address","Whole","AliasTemp","GlobalIndex"}{
        same,refused:=run("focused-local-method-indexed-refuse-"+name,indexedPrefix+name,true,true)
        r:=refused.LocalBody
        if first!=same||r==nil||r.Status!="refused"||r.EmissionAuthority||r.Blocks!=0{
            t.Fatalf("unproved indexed receiver alias path accepted %s: %+v",name,r)
        }
    }
    for _,name:=range []string{"Write","Escape"}{
        same,refused:=run("focused-local-method-refuse-"+name,methodPrefix+name,true,true)
        if first!=same||refused.LocalBody==nil||refused.LocalBody.Status!="refused"||
            refused.LocalBody.Blocks!=0||len(refused.LocalBody.Calls)!=0||refused.LocalBody.EmissionAuthority{
            t.Fatalf("unproved receiver mutation or escape accepted %s: %+v",name,refused.LocalBody)
        }
    }
}

func TestTypedIRArchiveFocusWorkBudget(t *testing.T){
    b:=&typedIRArchiveFocusBudget{}
    if e:=b.spendHash(typedIRArchiveFocusHashMax-1);e!=nil{t.Fatal(e)}
    if e:=b.spendHash(1);e!=nil{t.Fatal(e)}
    if e:=b.spendHash(1);e==nil||b.hashBytes!=typedIRArchiveFocusHashMax{t.Fatal("focus hash cap was not charged before work")}
    if e:=b.spendReceipt(0,"known");e!=nil{t.Fatal(e)}
    spent:=b.receiptBytes
    if e:=b.spendReceipt(typedIRArchiveFocusReceiptMax,"known");e==nil||b.receiptBytes!=spent{t.Fatal("focus receipt bound did not refuse excess")}
    base:=&typedIRArchiveFocusedBaseBudget{}
    if e:=base.spendFile(typedIRArchiveFocusedBaseFileMax);e!=nil{t.Fatal(e)}
    if e:=base.spendFile(1);e==nil||base.work.FileBytes!=typedIRArchiveFocusedBaseFileMax||base.work.HashBytes!=typedIRArchiveFocusedBaseFileMax{
        t.Fatal("focused base file hash was not charged once before work")
    }
    if e:=base.spendHash(2*typedIRArchiveFocusedBaseFileMax);e!=nil{t.Fatal(e)}
    if e:=base.spendHash(1);e==nil||base.work.HashBytes!=typedIRArchiveFocusedBaseHashMax{t.Fatal("focused base declaration/body hash cap failed")}
}
