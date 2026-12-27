package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveFormalReceiverMutationPhysicalRejoin(t *testing.T){
    source:=`package main
type Owner struct{Index int; Low int; Key []byte; Good bool; OtherKey []byte}
func(h *Owner) Set(index,low int,key []byte){
    h.Index=index
    h.Low=low
    h.Key=key
    h.Good=true
}
func main(){var h *Owner;h.Set(1,2,nil)}
`
    actual:=diagnosticCheckedCommand(t,source)
    owner:=actual.SourcePackage(1)
    if owner==nil||len(owner.Files)!=1||len(actual.Files)!=2{t.Fatal("different actual checked source owner")}
    file:=owner.Files[0]
    var decl *ast.FuncDecl
    var origin *types.Func
    for _,node:=range file.Decls{
        if d,ok:=node.(*ast.FuncDecl);ok&&d.Name.Name=="Set"&&d.Recv!=nil{
            if decl!=nil{t.Fatal("duplicate actual source method")}
            fn,ok:=owner.Info.Defs[d.Name].(*types.Func)
            if !ok{t.Fatal("different actual checked source method")}
            decl,origin=d,fn
        }
    }
    if decl==nil||origin==nil{t.Fatal("missing checked Set")}
    raw:=typedIRArchiveDiagnosticPhysicalFile{actual.Files[1].Path,actual.Files[1].Source}
    row,e:=typedIRArchiveDiagnosticSourceDeclarationFor(&typedIRLoader{c:actual.Compiler},owner,file,raw,decl,owner.ImportPath)
    if e!=nil{t.Fatal(e)}
    root:=&typedIRArchiveFocusDecl{owner:owner,file:file,decl:decl,origin:origin,raw:raw,fileSHA:row.GoSHA256,row:row}
    calls:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.CallExpr);ok{calls++};return true})
    if calls!=0{t.Fatal("different actual direct checked source call census")}
    focus:=&typedIRArchiveDiagnosticFocusedCalls{Root:row.ID,Complete:true,Status:"complete_static_census",
        LocalBodyRequested:true,Bodies:[]typedIRArchiveDiagnosticSourceDeclaration{row},Sites:[]typedIRArchiveDiagnosticFocusedCall{}}
    mutation:=typedIRArchiveFocusFormalReceiverMutationSource(root,focus)
    if mutation==nil||len(mutation.writes)!=4{t.Fatal("missing exact neutral actual checked source mutation")}
    p:=&IRProgram{Compiler:actual.Compiler,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:actual.IntBits,GoSizes:actual.GoSizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{owner.Type:1},fileIDs:map[*ast.File]IRFileID{file:1},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    p.Packages[1]=IRPackage{ID:1,Path:owner.ImportPath,Name:owner.Name,Source:owner,Files:[]IRFileID{1},
        InitOrder:append([]*types.Initializer(nil),owner.Info.InitOrder...)}
    p.Files=append(p.Files,actual.Files[1])
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
    graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{owner},[]typedIRRoot{{Func:origin}},nil,nil,nil,nil,scope)
    if e!=nil||graph==nil{t.Fatal("actual private focused graph",e)}
    b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b,focusedExtent:scope}
    result,e:=scratch.probeFocusedMethod(scope)
    if e!=nil||result.failure!=nil||result.stage!="local_ir_checked"||result.function==nil||result.bindings!=b{
        t.Fatalf("actual private method did not lower and verify: %+v %v",result,e)
    }
    f:=result.function
    positive,e:=typedIRArchiveVerifyFormalReceiverMutation(p,f,mutation,&typedIRArchiveFocusBudget{})
    if e!=nil||positive==nil||len(positive.Writes)!=4{t.Fatalf("actual verified mutation refused: %+v %v",positive,e)}
    // The fragment entry point receives the retained positive report
    // reconstructed exclusively from the actual verified source/frame.
    // Both later mutations reuse this report and a fresh bounded budget.
    loader:=&typedIRLoader{c:actual.Compiler,sizes:actual.GoSizes}
    entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{owner.ImportPath:{Package:owner.ImportPath,Status:"source_typechecked"}}
    total:=0;for _,block:=range f.Blocks[1:]{total+=len(block.Instrs)}
    local:=&typedIRArchiveDiagnosticLocalBodyReport{Root:row.ID,Status:"local_ir_checked",Declaration:&row,
        Blocks:len(f.Blocks)-1,Instructions:total,Values:len(f.Values)-1,Places:len(f.Places)-1,
        Receiver:&typedIRArchiveLocalIRFormal{Symbol:f.Receiver},FormalReceiverMutation:positive}
    fragment:=func()*typedIRArchiveLocalFragmentObservation{
        return typedIRObserveFocusedLocalFormalMutationMethodFragment(loader,entries,p,b,f,root,scope,focus,local,&typedIRArchiveFocusBudget{})
    }
    first:=fragment()
    if first==nil||first.Status!="fragment_rendered"||first.FormalMutationMethodReceipt==nil||first.Failure!=""{
        t.Fatalf("actual unchanged fragment entry refused: %+v",first)
    }
    // Independent emitted body evidence must bind the actual source and
    // physical SSA, not a recomputed digest of arbitrary Rust text.
    rendered:=first.FormalMutationMethodReceipt
    verifyRendered:=func(raw string)error{return typedIRVerifyRenderedFormalMutationBody(p,f,positive,
        raw,externalSHA([]byte(raw)),rendered.RustSymbol,rendered.Receiver,rendered.Params,rendered.Results)}
    if e:=verifyRendered(rendered.Rust);e!=nil{t.Fatal("actual verified rendered body refused",e)}
    split:=strings.IndexByte(rendered.Rust,'\n')
    if split<0{t.Fatal("missing actual method signature")}
    noOp:=rendered.Rust[:split+1]+"}\n"
    if externalSHA([]byte(noOp))==rendered.RustSHA256||verifyRendered(noOp)==nil{
        t.Fatal("accepted same-signature no-op with independently recomputed hash")
    }
    left,right:=positive.Writes[0],positive.Writes[1]
    a,bvalue:=fmt.Sprintf(".store((t_%d).clone());",left.StoredValue),fmt.Sprintf(".store((t_%d).clone());",right.StoredValue)
    if left.StoredValue==right.StoredValue||!types.Identical(p.Types[f.Values[left.StoredValue].Type].Go,p.Types[f.Values[right.StoredValue].Type].Go)||
        strings.Count(rendered.Rust,a)!=1||strings.Count(rendered.Rust,bvalue)!=1{
        t.Fatal("missing actual independently sampled same-type emitted stores")
    }
    swapped:=strings.Replace(rendered.Rust,a,".store(__formal_swap_control__);",1)
    swapped=strings.Replace(swapped,bvalue,a,1)
    swapped=strings.Replace(swapped,".store(__formal_swap_control__);",bvalue,1)
    if swapped==rendered.Rust||verifyRendered(swapped)==nil{t.Fatal("accepted actual same-type emitted SSA store swap")}
    if e:=verifyRendered(rendered.Rust);e!=nil{t.Fatal("restored actual generated method did not verify",e)}
    refuseFragment:=func(label string){
        t.Helper()
        got:=fragment()
        if got==nil||got.Status!="refused"||got.Failure==""||got.FormalMutationMethodReceipt!=nil||got.MutationMethodReceipt!=nil||got.Receipt!=nil||
            got.MethodReceipt!=nil||got.SearchMethodReceipt!=nil{
            t.Fatalf("altered exact physical root retained fragment entry authority (%s): %+v",label,got)
        }
    }
    if !positive.NonNilReceiverRequired||positive.StartupAuthority||positive.OwnershipAuthority||positive.EmissionAuthority||
        positive.Writes[0].Field!="Index"||positive.Writes[0].FormalIndex==nil||*positive.Writes[0].FormalIndex!=0||
        positive.Writes[1].Field!="Low"||positive.Writes[1].FormalIndex==nil||*positive.Writes[1].FormalIndex!=1||
        positive.Writes[2].Field!="Key"||!positive.Writes[2].RetainsSampledSliceDescriptor||
        positive.Writes[3].Field!="Good"||positive.Writes[3].Boolean==nil||!*positive.Writes[3].Boolean{
        t.Fatal("different exact actual formal mutation credential",positive)
    }
    rowFor:=func(write typedIRArchiveLocalFormalReceiverWrite)int{
        t.Helper()
        if write.StoredValue==0||write.StoreBlock!=f.Entry||write.StoreIndex<0{return -1}
        return write.StoreIndex
    }
    mustReject:=func(label string,restore func()){
        t.Helper()
        if e:=verifyTypedIRFunction(p,f);e!=nil{restore();t.Fatalf("adverse actual frame did not structurally verify (%s): %v",label,e)}
        proof,e:=typedIRArchiveVerifyFormalReceiverMutation(p,f,mutation,&typedIRArchiveFocusBudget{})
        if e==nil||proof!=nil{restore();t.Fatalf("altered actual formal mutation retained source authority (%s)",label)}
        refuseFragment(label)
        restore()
        again,e:=typedIRArchiveVerifyFormalReceiverMutation(p,f,mutation,&typedIRArchiveFocusBudget{})
        if e!=nil||again==nil{t.Fatalf("restored original formal mutation did not verify (%s): %v",label,e)}
    }
    // Change only the actual sampled formal load slot to a distinct
    // checked same-type parameter, preserving SSA, span and evaluation.
    field:=positive.Writes[0];slot:=&f.Places[field.FormalPlace];oldSymbol:=slot.Symbol
    if rowFor(field)<0||oldSymbol!=f.Params[0]||f.Params[0]==f.Params[1]||p.Symbols[f.Params[0]].Type!=p.Symbols[f.Params[1]].Type{
        t.Fatal("missing same-type actual formal slot control")
    }
    slot.Symbol=f.Params[1]
    mustReject("same typed formal slot",func(){slot.Symbol=oldSymbol})
    // Change only the physical destination ordinal to another actual
    // same-type direct receiver field, with original source unchanged.
    key:=positive.Writes[2]
    dest:=&f.Places[key.DestinationPlace];oldPath:=append([]int(nil),dest.Field...)
    if len(oldPath)!=1||oldPath[0]!=2||!key.RetainsSampledSliceDescriptor{t.Fatal("missing actual slice field control")}
    dest.Field=[]int{4}
    mustReject("same typed receiver destination field",func(){dest.Field=oldPath})
    // The checked true source is not interchangeable with false even
    // though both typecheck; verify exact constant and restore.
    good:=positive.Writes[3]
    var instruction *IRInstr
    for j:=range f.Blocks[f.Entry].Instrs{
        op:=&f.Blocks[f.Entry].Instrs[j]
        if op.Op==IRConst&&len(op.Results)==1&&op.Results[0]==good.SampledValue{if instruction!=nil{t.Fatal("duplicate boolean source")};instruction=op}
    }
    if instruction==nil||instruction.Constant==nil||!constant.BoolVal(instruction.Constant){t.Fatal("missing actual canonical boolean source")}
    saved:=instruction.Constant;instruction.Constant=constant.MakeBool(false)
    mustReject("same typed canonical boolean value",func(){instruction.Constant=saved})
    if final:=fragment();final==nil||final.Status!="fragment_rendered"||final.FormalMutationMethodReceipt==nil{t.Fatal("restored actual source fragment refused",final)}
}

func TestTypedIRArchiveDiagnosticFocusedFormalReceiverMutation(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    source:=`package base
import "unsafe"
func FormalMutationUnenteredUnsafe(p *byte) unsafe.Pointer{return unsafe.Pointer(p)}
type FormalOwner struct{Index int; Low int; Key []byte; Good bool; OtherKey []byte}
func(h *FormalOwner) Set(index,low int,key []byte){
    h.Index=index
    h.Low=low
    h.Key=key
    h.Good=true
}
func(h *FormalOwner) Duplicate(index,low int,key []byte){h.Index=index;h.Index=low;h.Key=key}
func(h *FormalOwner) Computed(index,low int,key []byte){h.Index=index+1;h.Low=low;h.Key=key}
func(h *FormalOwner) Unused(index,low int,key []byte){h.Index=index;h.Key=key}
func(h *FormalOwner) LocalAlias(index,low int,key []byte){x:=index;h.Index=x;h.Low=low;h.Key=key}
func(h *FormalOwner) Address(index,low int,key []byte){*(&h.Index)=index;h.Low=low;h.Key=key}
func(h *FormalOwner) Conditional(index,low int,key []byte){if index>0{h.Index=index};h.Low=low;h.Key=key}
func(h *FormalOwner) SliceView(index,low int,key []byte){h.Index=index;h.Low=low;h.Key=key[:0]}
func(h *FormalOwner) ConstInt(index,low int,key []byte){h.Index=1;h.Low=low;h.Key=key}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"formal_receiver_mutation.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const owner="go.method/v1:example.test/base#FormalOwner."
    run:=func(name,root string,fragment bool)*typedIRArchiveDiagnosticLocalBodyReport{
        t.Helper()
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-local-body"}
        if fragment{args=append(args,"--archive-admission-local-fragment")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||
            !strings.Contains(reject.Detail,"formal_receiver_mutation.go"){t.Fatalf("different actual source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused formal receiver mutation proof emitted a project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
            admission.DiagnosticFocus!=root||!admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment!=fragment||
            report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||
            len(report.Functions)!=0||len(report.OverrideCandidates)!=0||admission.DiagnosticCheckedSource==nil{
            t.Fatal("focused formal receiver mutation acquired ordinary source/graph authority")
        }
        checked:=admission.DiagnosticCheckedSource
        if !checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{
            t.Fatal("missing actual focused checked receiver source")
        }
        focus:=checked.FocusedSourceCalls
        if !focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root||len(focus.Bodies)!=1||
            len(focus.Sites)!=0||focus.LocalBody==nil||focus.LocalBody.Declaration==nil||
            *focus.LocalBody.Declaration!=focus.Bodies[0]{t.Fatalf("different exact complete checked receiver root: %+v",focus)}
        return focus.LocalBody
    }
    local:=run("formal",owner+"Set",true)
    if local.Status!="local_ir_checked"||local.MethodMutation!=nil||local.FormalReceiverMutation==nil||
        len(local.FormalRows)!=3||len(local.Calls)!=0||len(local.ReturnedReceiverDescriptors)!=0||
        local.Receiver==nil||local.StartupExpanded||local.EmissionAuthority{t.Fatalf("different actual formal receiver mutation: %+v",local)}
    report:=local.FormalReceiverMutation
    if report.Schema!="go2rust-archive-diagnostic-focused-formal-receiver-mutation/v1"||!report.NonNilReceiverRequired||
        report.StartupAuthority||report.OwnershipAuthority||report.EmissionAuthority||len(report.Writes)!=4{
        t.Fatal("different actual private sampled receiver field credential",report)
    }
    for j,name:=range []string{"Index","Low","Key","Good"}{
        w:=report.Writes[j]
        if w.Field!=name||w.FieldOrdinal!=j||w.DestinationPlace==0||w.SampledValue==0||w.StoredValue==0||w.ReceiverValue==0||
            !w.Source.Known||!w.Destination.Known||!w.RHS.Known||w.StoreBlock!=report.FinalReturnBlock{
            t.Fatal("different actual checked field source or sampled place",w)
        }
        if j<3{
            if w.Kind!="sampled_formal"||w.FormalIndex==nil||*w.FormalIndex!=j||w.FormalSymbol!=local.FormalRows[j].Symbol||
                w.FormalPlace==0||w.RetainsSampledSliceDescriptor!=(j==2){t.Fatal("different actual formal/descriptor receipt",w)}
        }else if w.Kind!="canonical_boolean_constant"||w.Boolean==nil||!*w.Boolean||w.FormalIndex!=nil{
            t.Fatal("different actual boolean constant receipt",w)
        }
    }
    if local.Fragment==nil||local.Fragment.Status!="fragment_rendered"||local.Fragment.FormalMutationMethodReceipt==nil||
        local.Fragment.MutationMethodReceipt!=nil{t.Fatal("missing independently reverified actual generated formal mutation",local.Fragment)}
    frag:=local.Fragment.FormalMutationMethodReceipt
    if frag.StartupAuthority||frag.ApplicationAuthority||len(frag.Params)!=3||len(frag.Results)!=0||
        frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.TypesRustSHA256!=externalSHA([]byte(frag.TypesRust))||
        frag.ReceiverTypeDeclaration.GoType!="example.test/base.FormalOwner"||
        frag.ReceiverTypeDeclaration.GoSHA256!=local.Declaration.GoSHA256||frag.ReceiverTypeDeclaration.DeclarationSHA256==""{
        t.Fatal("different actual generated formal mutation/TypeSpec receipt",frag)
    }
    for _,name:=range []string{"Duplicate","Computed","Unused","LocalAlias","Address","Conditional","SliceView","ConstInt"}{
        bad:=run("bad-"+name,owner+name,false)
        if bad.Status!="refused"||bad.Failure==""||bad.FormalReceiverMutation!=nil||bad.MethodMutation!=nil||bad.Fragment!=nil{
            t.Fatal("unproved adjacent formal receiver mutation accepted",name,bad)
        }
    }
}
