package compiler

import (
    "go/ast"
    "go/types"
    "testing"
)

// The source remains exactly the same checked declaration in both
// controls. Ordinary structural verification must accept the mutated
// frame before the private source/physical receipt is required to refuse.
func TestTypedIRArchiveResetPhysicalSourceRejoin(t *testing.T){
    source:=`package main
type Owner struct{Code uint8; IDs []uint32; OtherIDs []uint32}
func(h *Owner) Reset(){
    if h==nil{return}
    h.Code=0
    h.IDs=h.IDs[:0]
}
func main(){var h *Owner; h.Reset()}
`
    actual:=diagnosticCheckedCommand(t,source)
    owner:=actual.SourcePackage(1)
    if owner==nil||len(owner.Files)!=1||len(actual.Files)!=2{t.Fatal("different actual checked source owner")}
    file:=owner.Files[0]
    var decl *ast.FuncDecl
    var origin *types.Func
    for _,node:=range file.Decls{
        if d,ok:=node.(*ast.FuncDecl);ok&&d.Name.Name=="Reset"&&d.Recv!=nil{
            if decl!=nil{t.Fatal("duplicate actual source method")}
            fn,ok:=owner.Info.Defs[d.Name].(*types.Func)
            if !ok{t.Fatal("different actual checked source method")}
            decl,origin=d,fn
        }
    }
    if decl==nil||origin==nil{t.Fatal("missing checked Reset")}
    raw:=typedIRArchiveDiagnosticPhysicalFile{actual.Files[1].Path,actual.Files[1].Source}
    row,e:=typedIRArchiveDiagnosticSourceDeclarationFor(&typedIRLoader{c:actual.Compiler},owner,file,raw,decl,owner.ImportPath)
    if e!=nil{t.Fatal(e)}
    root:=&typedIRArchiveFocusDecl{owner:owner,file:file,decl:decl,origin:origin,raw:raw,fileSHA:row.GoSHA256,row:row}
    calls:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.CallExpr);ok{calls++};return true})
    if calls!=0{t.Fatal("different actual direct checked source call census")}
    focus:=&typedIRArchiveDiagnosticFocusedCalls{Root:row.ID,Complete:true,Status:"complete_static_census",
        LocalBodyRequested:true,Bodies:[]typedIRArchiveDiagnosticSourceDeclaration{row},Sites:[]typedIRArchiveDiagnosticFocusedCall{}}
    mutation:=typedIRArchiveFocusMethodResetSource(root,focus)
    if mutation==nil||len(mutation.writes)!=2{t.Fatal("missing exact neutral actual checked source mutation")}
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
    positive,e:=typedIRArchiveVerifyMethodResetMutation(p,f,mutation,&typedIRArchiveFocusBudget{})
    if e!=nil||positive==nil||len(positive.Writes)!=2{t.Fatalf("actual verified mutation refused: %+v %v",positive,e)}
    // The fragment entry point receives the retained positive report
    // reconstructed exclusively from the actual verified source/frame.
    // Both later mutations reuse this report and a fresh bounded budget.
    loader:=&typedIRLoader{c:actual.Compiler,sizes:actual.GoSizes}
    entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{owner.ImportPath:{Package:owner.ImportPath,Status:"source_typechecked"}}
    total:=0;for _,block:=range f.Blocks[1:]{total+=len(block.Instrs)}
    local:=&typedIRArchiveDiagnosticLocalBodyReport{Root:row.ID,Status:"local_ir_checked",Declaration:&row,
        Blocks:len(f.Blocks)-1,Instructions:total,Values:len(f.Values)-1,Places:len(f.Places)-1,
        Receiver:&typedIRArchiveLocalIRFormal{Symbol:f.Receiver},MethodMutation:positive}
    fragment:=func()*typedIRArchiveLocalFragmentObservation{
        return typedIRObserveFocusedLocalMutationMethodFragment(loader,entries,p,b,f,root,scope,focus,local,&typedIRArchiveFocusBudget{})
    }
    first:=fragment()
    if first==nil||first.Status!="fragment_rendered"||first.MutationMethodReceipt==nil||first.Failure!=""{
        t.Fatalf("actual unchanged fragment entry refused: %+v",first)
    }
    refuseFragment:=func(label string){
        t.Helper()
        got:=fragment()
        if got==nil||got.Status!="refused"||got.Failure==""||got.MutationMethodReceipt!=nil||got.Receipt!=nil||
            got.MethodReceipt!=nil||got.SearchMethodReceipt!=nil{
            t.Fatalf("altered exact physical root retained fragment entry authority (%s): %+v",label,got)
        }
    }
    prior:=positive.Writes[1]
    if prior.Field!="IDs"||prior.FieldOrdinal!=1||prior.PreviousPlace==0||int(prior.PreviousPlace)>=len(f.Places)||
        f.Places[prior.PreviousPlace].Kind!=IRPlaceField||len(f.Places[prior.PreviousPlace].Field)!=1||
        f.Places[prior.PreviousPlace].Field[0]!=1{t.Fatal("different exact positive descriptor place")}
    ownerType:=mutation.writes[1].destination.owner.Underlying().(*types.Struct)
    if ownerType.NumFields()!=3||ownerType.Field(1).Name()!="IDs"||ownerType.Field(2).Name()!="OtherIDs"||
        !types.Identical(ownerType.Field(1).Type(),ownerType.Field(2).Type()){
        t.Fatal("same-typed actual sibling source field missing")
    }
    // Redirect only the same-typed old descriptor field ordinal,
    // preserving physical source, receiver, result type and every op.
    place:=&f.Places[prior.PreviousPlace]
    before:=place.Field
    place.Field=[]int{2}
    if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("sibling ordinal control not verifier-valid:",e)}
    if got,e:=typedIRArchiveVerifyMethodResetMutation(p,f,mutation,&typedIRArchiveFocusBudget{});e==nil||got!=nil{
        t.Fatal("same-typed sibling descriptor substitution retained mutation authority")
    }
    refuseFragment("same-type sibling descriptor")
    place.Field=before
    // Both original successors remain structurally legal but their
    // meaning with respect to the exact checked nil predicate changed.
    branch:=&f.Blocks[positive.GuardBlock].Term
    if len(branch.Targets)!=2||branch.Targets[0]!=positive.NilReturnBlock||branch.Targets[1]!=positive.NonNilTarget{
        t.Fatal("different exact ordered nil branch")
    }
    targets:=branch.Targets
    branch.Targets=[]IRBlockID{targets[1],targets[0]}
    if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("successor-order control not verifier-valid:",e)}
    if got,e:=typedIRArchiveVerifyMethodResetMutation(p,f,mutation,&typedIRArchiveFocusBudget{});e==nil||got!=nil{
        t.Fatal("swapped nil/nonnil branch retained mutation authority")
    }
    refuseFragment("swapped nil successors")
    branch.Targets=targets
    if got,e:=typedIRArchiveVerifyMethodResetMutation(p,f,mutation,&typedIRArchiveFocusBudget{});e!=nil||got==nil{
        t.Fatal("restoring exact original frame did not restore checked mutation authority",e)
    }
    restored:=fragment()
    if restored==nil||restored.Status!="fragment_rendered"||restored.MutationMethodReceipt==nil||
        restored.MutationMethodReceipt.RustSHA256!=first.MutationMethodReceipt.RustSHA256{
        t.Fatal("restoring exact original frame did not restore identical fragment authority")
    }
}
