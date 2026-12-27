package compiler

// Private report-only emission of the exact checked nil-guarded receiver
// mutation profile. No general projected write/stock/ordinary authority.
import (
    "bytes"
    "fmt"
    "reflect"
)

type typedIRFocusedLocalMutationMethodFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Records []typedIRFocusedMethodFragmentRecord `json:"records"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    MetadataOnlyTypes []typedIRFocusedMethodFragmentMetadataType `json:"metadata_only_types,omitempty"`
    Mutation typedIRArchiveLocalMethodMutationReport `json:"method_mutation"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

func typedIREmitFocusedLocalMutationMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalMutationMethodFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalMutationMethodFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused mutation method fragment: %s",reason)}
    if budget==nil||p==nil||p.Compiler==nil||l==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||scope==nil||
        scope.program!=p||scope.root!=root||!scope.matchesBoundMethod(p,b,root.origin)||
        root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||root.file==nil||root.decl==nil||root.decl.Body==nil||
        root.origin==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||root.origin.Origin()!=root.origin||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        p.SourcePackage(1)!=root.owner||p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||
        f.Decl!=root.decl||f.Body!=root.decl.Body||f.Receiver==0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(b.Graph.Instances())!=1||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        local==nil||local.Status!="local_ir_checked"||local.Root!=root.row.ID||local.Declaration==nil||*local.Declaration!=root.row||
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||len(local.ReturnedReceiverDescriptors)!=0||local.MethodMutation==nil||local.MethodClosure!=nil||local.EndianAppend!=nil||
        local.Receiver==nil||local.Receiver.Symbol!=f.Receiver||local.Blocks!=len(f.Blocks)-1||local.Values!=len(f.Values)-1||
        local.Places!=len(f.Places)-1||len(f.Blocks)>257||len(f.Values)>8193||len(f.Places)>8193{
        return fail("exact private no-stock method and verified ordered receiver mutation")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol||
        !typedIRDiagnosticConcreteReceiver(p,f,inst){return fail("exact actual checked method instance/receiver")}
    sig,owner,err:=typedIRArchiveFocusLocalSignature(root)
    if err!=nil||owner==nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=0||len(f.Params)!=0||len(f.Results)!=0{
        return fail("exact bounded checked method ABI")
    }
    if root.row.Role!="method"||root.row.Generic||root.row.Status!="source_checked_unprobed"||
        p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||len(root.raw.raw)>8<<20||
        externalSHA(root.raw.raw)!=root.fileSHA{return fail("exact original physical method source")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||row!=root.row{return fail("same actual complete checked method declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if err=typedIRFocusedMethodFragmentDataTypes(l,entries,p,f,root,sig.Recv().Type(),f.Signature,&metadata);err!=nil{return nil,err}
    // Re-authenticate the exact checked source and entire verified
    // physical mutation, rather than trusting a previous diagnostic row.
    mutation:=typedIRArchiveFocusMethodResetSource(root,focus)
    if mutation==nil{return fail("different actual checked nil-guarded mutation source")}
    actual,err:=typedIRArchiveVerifyMethodResetMutation(p,f,mutation,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,local.MethodMutation){return fail("different actual verified receiver mutation receipt")}
    total:=0
    for _,block:=range f.Blocks[1:]{total+=len(block.Instrs)}
    if total!=local.Instructions{return fail("different actual complete private mutation instruction census")}
    data,err:=typedIRRenderFocusedMethodFragment(l,p,f,root,row,nil,metadata,budget)
    if err!=nil{return nil,err}
    if len(data.Params)!=0||len(data.Results)!=0{return fail("different exact generated void pointer-method ABI")}
    return &typedIRFocusedLocalMutationMethodFragmentReceipt{Declaration:row,RustSymbol:data.RustSymbol,Rust:data.Rust,
        RustSHA256:data.RustSHA256,TypesRust:data.TypesRust,TypesRustSHA256:data.TypesRustSHA256,
        Receiver:data.Receiver,Params:data.Params,Results:data.Results,Records:data.Records,RuntimeAssets:data.RuntimeAssets,
        MetadataOnlyTypes:metadata,Mutation:*actual},nil
}

func typedIRObserveFocusedLocalMutationMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused receiver mutation renderer interrupted")}}()
    if budget==nil{return refuse("missing actual private mutation method receipt budget")}
    receipt,err:=typedIREmitFocusedLocalMutationMethodFragment(l,entries,p,b,f,root,scope,focus,local,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private mutation method fragment receipt")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",MutationMethodReceipt:receipt}
}
