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
type FocusMutable struct{ n int }
func (m *FocusMutable) bump(v int){m.n+=v}
func (m *FocusMutable) Advance(v int){m.n++;m.bump(v);if m.n>2{m.bump(1)}}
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
    run:=func(name,root string,compact,local bool,rootCuts ...bool)(Reject,*typedIRArchiveDiagnosticFocusedCalls){
        t.Helper()
        cuts:=len(rootCuts)==1&&rootCuts[0]
        if len(rootCuts)>1{t.Fatal("invalid test root cuts option")}
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-focus",root}
        if compact{args=append(args,"--archive-admission-census-only")}
        if local{args=append(args,"--archive-admission-local-body")}
        if cuts{args=append(args,"--archive-admission-focus-cuts-only")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual focus source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused source-only report emitted a project")}
        if cuts&&local{
            if !strings.Contains(reject.Detail,"without local body diagnostics"){t.Fatal("root cuts accepted incompatible local IR")}
            if _,e=os.Lstat(diagnostics);!os.IsNotExist(e){t.Fatal("invalid root cuts emitted a report")}
            return reject,nil
        }
        if !compact{
            if !strings.Contains(reject.Detail,"requires census-only reporting"){t.Fatalf("unscoped focus not refused: %+v",reject)}
            if _,e=os.Lstat(diagnostics);!os.IsNotExist(e){t.Fatal("invalid focus created a report")}
            return reject,nil
        }
        reportRaw,e:=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(reportRaw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||admission.DiagnosticLocalBody!=local||admission.DiagnosticFocusCutsOnly!=cuts||admission.DiagnosticFocusCutsOnlyStop||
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
        if focus.Schema!="go2rust-archive-diagnostic-focused-source-calls/v1"||focus.Root!=root||focus.LocalBodyRequested!=local||focus.RootCutsOnly!=cuts||(!cuts&&(focus.CompleteRootCutCensus||len(focus.CutDeclarations)!=0)){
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
    // Same checked source and disabled startup, but explicit root cuts
    // retain one body and immediate checked callable declarations. This
    // is not a complete transitive source census or a local IR grant.
    run("invalid-cuts-local",prefix+"FocusRoot",true,true,true)
    run("invalid-cuts-compact",prefix+"FocusRoot",false,false,true)
    sameCuts,cut:=run("root-cuts",prefix+"FocusRoot",true,false,true)
    if first!=sameCuts||cut.Complete||!cut.CompleteRootCutCensus||cut.Status!="complete_root_cut_census"||cut.Failure!=""||
        len(cut.Bodies)!=1||cut.Bodies[0]!=focus.Bodies[0]||len(cut.Sites)!=7||len(cut.CutDeclarations)!=4||cut.LocalBody!=nil{t.Fatalf("different exact explicitly bounded root cuts %+v",cut)}
    byID:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
    for _,d:=range cut.CutDeclarations{if byID[d.ID].ID!=""||d.Signature==""||d.DeclarationSHA256==""||d.BodySHA256==""{t.Fatal("different actual checked root cut declaration")};byID[d.ID]=d}
    for _,edge:=range cut.Sites{
        expected:=false
        for _,prior:=range focus.Sites{if edge.Site.Owner==prefix+"FocusRoot"&&edge.Site.Start==prior.Site.Start&&edge.Site.End==prior.Site.End&&edge.Site.SHA256==prior.Site.SHA256{
            if edge.Site.Target==prefix+"FocusLeaf"{expected=prior.Boundary==""&&edge.Boundary=="explicit_root_cut"&&byID[edge.Site.Target]==focus.Bodies[1]}else{expected=edge.Boundary==prior.Boundary}
        }}
        if !expected||(edge.Site.Target!=""&&byID[edge.Site.Target].ID!=edge.Site.Target){t.Fatal("different actual immediate source boundary")}
    }
    sameCuts,wideCut:=run("wide-root-cut",prefix+"FocusWide0",true,false,true)
    if first!=sameCuts||wideCut.Complete||!wideCut.CompleteRootCutCensus||len(wideCut.Bodies)!=1||len(wideCut.Sites)!=1||len(wideCut.CutDeclarations)!=1||
        wideCut.Sites[0].Boundary!="explicit_root_cut"||wideCut.Sites[0].Site.Target!=prefix+"FocusWide1"||wideCut.CutDeclarations[0].ID!=prefix+"FocusWide1"{t.Fatal("root cut expanded the actual wide transitive chain")}
    mutableID:="go.method/v1:example.test/base#FocusMutable.Advance"
    bumpID:="go.method/v1:example.test/base#FocusMutable.bump"
    sameCuts,mutable:=run("mutable-root-cut",mutableID,true,false,true)
    if first!=sameCuts||mutable.Complete||!mutable.CompleteRootCutCensus||len(mutable.Bodies)!=1||mutable.Bodies[0].ID!=mutableID||mutable.Bodies[0].Role!="method"||
        len(mutable.Sites)!=2||len(mutable.CutDeclarations)!=1||mutable.CutDeclarations[0].ID!=bumpID||mutable.CutDeclarations[0].Signature==""||mutable.LocalBody!=nil{t.Fatal("actual mutable method root cut not retained")}
    calls:=map[string]bool{}
    for _,edge:=range mutable.Sites{
        site:=edge.Site
        if site.Owner!=mutableID||site.Target!=bumpID||site.Kind!="direct_method"||edge.Boundary!="explicit_root_cut"||site.Receiver==""||len(site.Selection)!=1||
            site.GoSHA256!=externalSHA([]byte(source))||site.SHA256!=externalSHA([]byte(source[site.Start:site.End])){t.Fatal("different actual checked mutable method call")}
        calls[source[site.Start:site.End]]=true
    }
    if len(calls)!=2||!calls["m.bump(v)"]||!calls["m.bump(1)"]{t.Fatal("different exact mutable root call source census")}
    _,missingCut:=run("missing-root-cut",prefix+"MissingFocusRoot",true,false,true)
    if missingCut.Complete||missingCut.CompleteRootCutCensus||missingCut.Status!="root_unavailable"||len(missingCut.Bodies)+len(missingCut.Sites)+len(missingCut.CutDeclarations)!=0{t.Fatal("unavailable root cut reported partial source")}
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

func TestTypedIRArchiveRootCutsOnlyCleanSourceStop(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    app:=archiveTestMakeFixture(t,archiveTestVariation{
        base:"package base\nfunc Leaf(v int) int{return v+1}\nfunc Root(v int) int{return Leaf(v)}\n",
        middle:"package middle\nimport \"example.test/base\"\nfunc Value() int{return base.Root(8)}\n",
        main:"package main\nimport \"example.test/middle\"\nfunc main(){println(middle.Value())}\n",
    })
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
    const root="go.func/v1:example.test/base#Root"
    const leaf="go.func/v1:example.test/base#Leaf"
    args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
        "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
        "--archive-admission-focus",root,"--archive-admission-focus-cuts-only"}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
    log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    oldStderr:=os.Stderr;got:=0
    func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
    if e=log.Close();e!=nil{t.Fatal(e)}
    raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
    var reject Reject
    if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("clean root cuts-only emitted a project")}
    raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
    var report typedIRDiagnosticReport
    if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
    admission:=report.ArchiveAdmission
    if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
       !admission.DiagnosticFocusCutsOnly||!admission.DiagnosticFocusCutsOnlyStop||admission.DiagnosticLocalBody||report.NormalFailure!=reject||
       report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("clean root cut obtained ordinary graph or emission authority")}
    for _,m:=range admission.Modules{if m.Status!="manifest_authenticated"{t.Fatal("clean fixture did not authenticate module",m.Status)}}
    for _,p:=range admission.Packages{if p.Status!="source_preflight_checked"{t.Fatal("clean fixture had an ordinary preflight refusal",p.Status)}}
    checked:=admission.DiagnosticCheckedSource
    if checked==nil||!checked.Complete||!checked.CensusOnly||checked.SourceCalls!=nil||checked.SourceReferences!=nil||checked.StartupRoots!=nil{t.Fatal("clean stop omitted exact independent checked source")}
    focus:=checked.FocusedSourceCalls
    if focus==nil||!focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||focus.Status!="complete_root_cut_census"||focus.Failure!=""||focus.LocalBody!=nil||
        len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.Sites)!=1||focus.Sites[0].Site.Owner!=root||focus.Sites[0].Site.Target!=leaf||focus.Sites[0].Boundary!="explicit_root_cut"||
        len(focus.CutDeclarations)!=1||focus.CutDeclarations[0].ID!=leaf||focus.CutDeclarations[0].Signature==""{t.Fatal("clean stop lacks exact checked root and callable cut")}
}
