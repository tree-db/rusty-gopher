package compiler

// Private report-only emission of the exact sampled formal receiver
// mutation profile. No general projected write/stock/ordinary authority.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIRFocusedLocalFormalMutationMethodFragmentReceipt struct{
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
    Mutation typedIRArchiveLocalFormalReceiverMutationReport `json:"formal_receiver_mutation"`
    ReceiverTypeDeclaration typedIRFocusedFormalReceiverTypeDeclaration `json:"receiver_type_declaration"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

type typedIRFocusedFormalReceiverTypeDeclaration struct{
    GoType string `json:"go_type"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    GoStart int `json:"go_start"`
    GoEnd int `json:"go_end"`
    DeclarationSHA256 string `json:"declaration_sha256"`
}

// The original selected receiver TypeSpec is the stable source identity
// for any later independent same-record ABI join. For this first profile
// it must be physically present in the already authenticated root file;
// no other source file or ordinary layout authority is inferred.
func typedIRFocusedFormalReceiverProof(l *typedIRLoader,root *typedIRArchiveFocusDecl,owner *types.Named,budget *typedIRArchiveFocusBudget)(typedIRFocusedFormalReceiverTypeDeclaration,error){
    fail:=func()(typedIRFocusedFormalReceiverTypeDeclaration,error){return typedIRFocusedFormalReceiverTypeDeclaration{},fmt.Errorf("different exact same-file checked receiver TypeSpec")}
    if l==nil||l.c==nil||root==nil||owner==nil||owner.Obj()==nil||owner.Obj().Pkg()!=root.owner.Type||budget==nil{return fail()}
    var selected *ast.TypeSpec
    for _,decl:=range root.file.Decls{
        gen,ok:=decl.(*ast.GenDecl);if !ok{continue}
        for _,spec:=range gen.Specs{
            if t,ok:=spec.(*ast.TypeSpec);ok&&root.owner.Info.Defs[t.Name]==owner.Obj(){if selected!=nil{return fail()};selected=t}
        }
    }
    if selected==nil||!types.Identical(root.owner.Info.TypeOf(selected.Name),owner){return fail()}
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw)||l.c.fs.File(selected.Pos())!=tf||l.c.fs.File(selected.End())!=tf{return fail()}
    start,end:=tf.Offset(selected.Pos()),tf.Offset(selected.End())
    if start<0||end<=start||end>len(root.raw.raw){return fail()}
    if e:=budget.spendHash(end-start);e!=nil{return typedIRFocusedFormalReceiverTypeDeclaration{},e}
    shown,e:=budget.typeText(owner);if e!=nil{return typedIRFocusedFormalReceiverTypeDeclaration{},e}
    row:=typedIRFocusedFormalReceiverTypeDeclaration{GoType:shown,GoFile:root.raw.logical,GoSHA256:root.fileSHA,
        GoStart:start,GoEnd:end,DeclarationSHA256:externalSHA(root.raw.raw[start:end])}
    if e=budget.spendReceipt(2,row.GoType,row.GoFile,row.GoSHA256,row.DeclarationSHA256);e!=nil{return typedIRFocusedFormalReceiverTypeDeclaration{},e}
    return row,nil
}

func typedIREmitFocusedLocalFormalMutationMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalFormalMutationMethodFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalFormalMutationMethodFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused mutation method fragment: %s",reason)}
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
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||len(local.ReturnedReceiverDescriptors)!=0||local.MethodMutation!=nil||local.FormalReceiverMutation==nil||local.MethodClosure!=nil||local.EndianAppend!=nil||
        local.Receiver==nil||local.Receiver.Symbol!=f.Receiver||local.Blocks!=len(f.Blocks)-1||local.Values!=len(f.Values)-1||
        local.Places!=len(f.Places)-1||len(f.Blocks)>257||len(f.Values)>8193||len(f.Places)>8193{
        return fail("exact private no-stock method and verified ordered receiver mutation")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol||
        !typedIRDiagnosticConcreteReceiver(p,f,inst){return fail("exact actual checked method instance/receiver")}
    sig,owner,err:=typedIRArchiveFocusLocalSignature(root)
    if err!=nil||owner==nil||sig.Variadic()||sig.Params().Len()==0||sig.Params().Len()>32||sig.Results().Len()!=0||len(f.Params)!=sig.Params().Len()||len(f.Results)!=0{
        return fail("exact bounded checked method ABI")
    }
    if root.row.Role!="method"||root.row.Generic||root.row.Status!="source_checked_unprobed"||
        p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||len(root.raw.raw)>8<<20{return fail("exact original physical method source")}
    if err=budget.spendHash(len(root.raw.raw));err!=nil{return nil,err}
    exactFileSHA:=externalSHA(root.raw.raw)
    if exactFileSHA!=root.fileSHA{return fail("same actual physical root file")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath,
        exactFileSHA,budget.spendHash,budget.typeText)
    if err!=nil||row!=root.row{return fail("same actual complete checked method declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if err=typedIRFocusedMethodFragmentDataTypes(l,entries,p,f,root,sig.Recv().Type(),f.Signature,&metadata);err!=nil{return nil,err}
    // Re-authenticate the exact checked source and entire verified
    // physical mutation, rather than trusting a previous diagnostic row.
    mutation:=typedIRArchiveFocusFormalReceiverMutationSource(root,focus)
    if mutation==nil{return fail("different actual checked sampled formal mutation source")}
    actual,err:=typedIRArchiveVerifyFormalReceiverMutation(p,f,mutation,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,local.FormalReceiverMutation){return fail("different actual verified receiver mutation receipt")}
    total:=0
    for _,block:=range f.Blocks[1:]{total+=len(block.Instrs)}
    if total!=local.Instructions{return fail("different actual complete private mutation instruction census")}
    data,err:=typedIRRenderFocusedMethodFragment(l,p,f,root,row,nil,metadata,budget)
    if err!=nil{return nil,err}
    if len(data.Params)!=sig.Params().Len()||len(data.Results)!=0{return fail("different exact generated sampled formal void pointer-method ABI")}
    receiverProof,err:=typedIRFocusedFormalReceiverProof(l,root,owner,budget);if err!=nil{return nil,err}
    return &typedIRFocusedLocalFormalMutationMethodFragmentReceipt{Declaration:row,RustSymbol:data.RustSymbol,Rust:data.Rust,
        RustSHA256:data.RustSHA256,TypesRust:data.TypesRust,TypesRustSHA256:data.TypesRustSHA256,
        Receiver:data.Receiver,Params:data.Params,Results:data.Results,Records:data.Records,RuntimeAssets:data.RuntimeAssets,
        MetadataOnlyTypes:metadata,Mutation:*actual,ReceiverTypeDeclaration:receiverProof},nil
}

func typedIRObserveFocusedLocalFormalMutationMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused receiver mutation renderer interrupted")}}()
    if budget==nil{return refuse("missing actual private mutation method receipt budget")}
    receipt,err:=typedIREmitFocusedLocalFormalMutationMethodFragment(l,entries,p,b,f,root,scope,focus,local,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private mutation method fragment receipt")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",FormalMutationMethodReceipt:receipt}
}
