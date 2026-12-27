package compiler

// An explicit, report-only two-method fragment. The private checked
// source focus has already proved the same-owner direct child and
// once-sampled slice range; the dynamic callback remains a caller-owned
// callable ABI, never a resolved instance or ordinary provider.
import (
    "bytes"
    "fmt"
    "reflect"
)

type typedIRFocusedClosureFragmentBody struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
}
type typedIRFocusedClosureRuntimeSource struct{
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Source string `json:"source"`
}
type typedIRFocusedLocalClosureFragmentReceipt struct{
    Schema string `json:"schema"`
    PackageModule string `json:"package_module"`
    Root typedIRFocusedClosureFragmentBody `json:"root_method"`
    Child typedIRFocusedClosureFragmentBody `json:"child_method"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Records []typedIRFocusedMethodFragmentRecord `json:"records"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    RuntimeSources []typedIRFocusedClosureRuntimeSource `json:"runtime_sources"`
    MetadataOnlyTypes []typedIRFocusedMethodFragmentMetadataType `json:"metadata_only_types,omitempty"`
    ReturnedReceiverDescriptor typedIRArchiveLocalIRReturnedReceiverDescriptor `json:"returned_child_receiver_descriptor"`
    CallerOwnedCallbackABI bool `json:"caller_owned_callback_abi"`
    DynamicTargetResolved bool `json:"dynamic_target_resolved"`
    NilCallbackExecutionQualified bool `json:"nil_callback_execution_qualified"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}
type typedIRFocusedClosureTypeScope struct{
    proof *typedIRArchiveFocusMethodClosure
    child *IRFunction
}
type typedIRFocusedClosureRenderScope struct{
    child *IRFunction
    source *typedIRArchiveFocusDecl
    renderedChild typedIRFocusedClosureFragmentBody
    packageModule string
    runtimeSources []typedIRFocusedClosureRuntimeSource
}

func typedIRObserveFocusedLocalClosureFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,root,child *IRFunction,c *typedIRArchiveFocusMethodClosure,
    local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused two-method fragment renderer interrupted")}}()
    receipt,e:=typedIREmitFocusedLocalClosureFragment(l,entries,p,b,root,child,c,local,budget)
    if e!=nil{return refuse(e.Error())}
    if receipt==nil{return refuse("missing actual private two-method fragment receipt")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",ClosureReceipt:receipt}
}

func typedIREmitFocusedLocalClosureFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,root,child *IRFunction,c *typedIRArchiveFocusMethodClosure,
    local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalClosureFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalClosureFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused two-method fragment: %s",reason)}
    if budget==nil||l==nil||p==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||root==nil||child==nil||root==child||c==nil||
        !c.matches(c.root)||!c.focus.LocalFragmentRequested||p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||
        len(p.Packages)!=2||len(p.Files)!=2||p.SourcePackage(1)!=c.root.owner||p.fileIDs[c.root.file]!=1||p.Files[1].AST!=c.root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||len(p.Functions)!=2||len(b.Graph.Instances())!=2||b.Graph.expanded!=len(b.Graph.instances)||
        len(b.Graph.order)!=1||b.Graph.order[0]!=c.root.owner||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||len(b.Graph.decls)!=2||
        local==nil||local.Status!="local_method_closure_checked"||local.Root!=c.root.row.ID||local.Declaration==nil||*local.Declaration!=c.root.row||
        local.StartupExpanded||local.EmissionAuthority||local.MethodClosure==nil{return fail("different exact private checked two-method source scope")}
    detail:=local.MethodClosure
    if detail.DynamicTargetResolved||detail.StartupAuthority||detail.EmissionAuthority||detail.ChildSourceProof==nil||
        detail.ChildSourceProof.Status!="local_ir_checked"||detail.ChildSourceProof.Declaration==nil||*detail.ChildSourceProof.Declaration!=c.child.row||
        detail.ChildSourceProof.StartupExpanded||detail.ChildSourceProof.EmissionAuthority||detail.ChildSourceProof.Fragment!=nil||
        len(detail.ChildSourceProof.Calls)!=0||len(detail.ChildSourceProof.ReturnedReceiverDescriptors)!=1||len(detail.Bodies)!=2{
        return fail("different exact private child source proof")
    }
    if p.Files[1].Path!=c.root.raw.logical||!bytes.Equal(p.Files[1].Source,c.root.raw.raw)||
        len(c.root.raw.raw)>8<<20||externalSHA(c.root.raw.raw)!=c.root.fileSHA||
        !bytes.Equal(c.root.raw.raw,c.child.raw.raw)||c.root.fileSHA!=c.child.fileSHA{return fail("different actual checked original source bytes")}
    totalInstructions,totalBlocks,totalValues,totalPlaces:=0,0,0,0
    for i,f:=range []*IRFunction{root,child}{
        source:=c.root;if i==1{source=c.child}
        inst:=b.Graph.Instance(f.Instance)
        decl,exists:=b.Graph.decls[source.origin]
        if inst==nil||inst.External||inst.InitOwner||inst.Manual!=nil||inst.Origin!=source.origin||inst.Decl!=source.decl||
            inst.Package!=source.owner||len(inst.Args)!=0||!exists||decl.p!=source.owner||decl.decl!=source.decl||
            f.Decl!=source.decl||f.Body!=source.decl.Body||f.Package!=1||f.File!=1||f.Closure!=0||f.InitOwner||
            len(f.Captures)!=0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0||f.ManualAdapter!=0||
            b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||!typedIRDiagnosticConcreteReceiver(p,f,inst){
            return fail("different actual checked original method frame")
        }
        if e:=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
        actual:=typedIRArchiveClosureBodyReceipt(f,source.row)
        if actual!=detail.Bodies[i]{return fail("different exact checked method physical extent")}
        totalInstructions+=actual.Instructions;totalBlocks+=actual.Blocks;totalValues+=actual.Values;totalPlaces+=actual.Places
        if totalInstructions>8192||totalBlocks>256||totalValues>8192||totalPlaces>8192{return fail("different bounded two-method extent")}
    }
    for _,f:=range []*IRFunction{root,child}{if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}}
    if e:=typedIRArchiveClosureChildRejoin(p,child,detail.ChildSourceProof,budget);e!=nil{return nil,e}
    again,e:=typedIRArchiveVerifyMethodClosure(p,b,root,child,c,budget)
    if e!=nil{return nil,e}
    if again==nil||!reflect.DeepEqual(again.StaticCall,detail.StaticCall)||!reflect.DeepEqual(again.DynamicCall,detail.DynamicCall)||
        again.Range!=detail.Range||again.Error!=detail.Error{return fail("different actual physical callable/range/error receipt")}
    // Emission remains strictly the already measured no-stock alias
    // method grammar, not all source-only child diagnostics. No child
    // callable, address, projected mutation, aggregate creation/append,
    // map, or caller-formal modification is admitted by this fragment.
    for _,place:=range child.Places[1:]{
        if place.Kind==IRPlaceSymbol&&(place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
            p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External){return fail("child acquired nonlocal storage")}
    }
    for _,block:=range child.Blocks[1:]{for _,op:=range block.Instrs{
        switch op.Op{
        case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRConvert,IRLen,IRBinary,IRIsNil:
        default:return fail("unproved no-stock child operation")
        }
        if op.Op==IRStore{
            if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(child.Places){return fail("different child store")}
            place:=child.Places[op.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Symbol==child.Receiver||
                len(child.Params)!=1||place.Symbol==child.Params[0]||p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External{
                return fail("child acquired receiver/formal/projected mutation")
            }
        }
    }}
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    typeScope:=&typedIRFocusedClosureTypeScope{proof:c,child:child}
    if e=typedIRFocusedMethodDataTypes(l,entries,p,root,c.root,c.rootSig.Recv().Type(),root.Signature,&metadata,nil,nil,typeScope);e!=nil{
        return nil,e
    }
    renderScope:=&typedIRFocusedClosureRenderScope{child:child,source:c.child}
    data,e:=typedIRRenderFocusedMethodFragmentWithClosure(l,p,root,c.root,c.root.row,nil,metadata,budget,renderScope)
    if e!=nil{return nil,e}
    if data==nil||renderScope.packageModule==""||renderScope.renderedChild.RustSymbol==""||len(renderScope.runtimeSources)<5{
        return fail("missing exact two-method rendered sources and required assets")
    }
    rootBody:=typedIRFocusedClosureFragmentBody{Declaration:c.root.row,RustSymbol:data.RustSymbol,Rust:data.Rust,RustSHA256:data.RustSHA256,
        Receiver:data.Receiver,Params:data.Params,Results:data.Results}
    return &typedIRFocusedLocalClosureFragmentReceipt{Schema:"go2rust-focused-local-two-method-fragment/v1",PackageModule:renderScope.packageModule,
        Root:rootBody,Child:renderScope.renderedChild,TypesRust:data.TypesRust,TypesRustSHA256:data.TypesRustSHA256,
        Records:data.Records,RuntimeAssets:data.RuntimeAssets,RuntimeSources:renderScope.runtimeSources,
        MetadataOnlyTypes:metadata,ReturnedReceiverDescriptor:detail.ChildSourceProof.ReturnedReceiverDescriptors[0],
        CallerOwnedCallbackABI:true},nil
}
