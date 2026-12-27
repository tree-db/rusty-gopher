package compiler

// Private candidate source rendering only. The checked source receipt
// establishes the original declaration and source guard, not an executable
// owner, concrete class, retained bound, public interface box, or Go-error
// identity. The separate non-Go lower symbols remain explicit obligations.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/types"
    "reflect"
    "strings"
)

type typedIROwnedForwardedFactoryRenderNames struct {
    Wrapper string
    ParentHandle string
    ChildHandle string
    RootRole string
    HandModule string
    ClosedObserver string
    SelectedClassObserver string
    LowerFactory string
}

// The caller must supply independently authorized prior manifest/library
// pins, not hashes derived from the proposed replacement names.
type typedIROwnedForwardedFactoryBinding struct {
    Manifest, Library []byte
    ManifestSHA256, LibrarySHA256 string
}

type typedIROwnedForwardedFactoryRendered struct {
    PriorManifestSHA256 string `json:"prior_manifest_sha256"`
    PriorLibrarySHA256 string `json:"prior_library_sha256"`
    Checked *typedIROwnedForwardedFactoryCandidate `json:"checked_source"`
    PriorSource typedIROwnedV11AdapterSpec `json:"prior_source"`
    PriorDescriptor typedIROwnedArchiveLibraryOperation `json:"prior_descriptor"`
    OriginalErrorRoot typedIROwnedV7RootSpec `json:"original_error_root"`
    Names typedIROwnedForwardedFactoryRenderNames `json:"private_names"`
    GeneratedABI string `json:"generated_abi"`
    ClosedObservationABI string `json:"closed_observation_abi"`
    ClassObservationABI string `json:"class_observation_abi"`
    SelectedLowerABI string `json:"selected_lower_abi"`
    Rust string `json:"private_generated_body"`
    NeedsIndependentRetainedFreshBoundAdmission bool `json:"needs_independent_retained_fresh_bound_admission"`
    NeedsIndependentPublicInterfaceBox bool `json:"needs_independent_public_interface_box"`
    NeedsIndependentOriginalErrorIdentity bool `json:"needs_independent_original_error_identity"`
    NeedsIndependentLiveOwnerAndClass bool `json:"needs_independent_live_owner_and_class"`
    ExecutableOwnerAdmission bool `json:"executable_owner_admission"`
}

func typedIROwnedForwardedFactoryRenderFor(p *IRProgram,contract *typedIROwnedLifecycleContract,closed string,
    errorRoot,field *types.Var,lower *types.Func,rootInput typedIROwnedFactoryRootInputSpec,prior typedIROwnedV11AdapterSpec,descriptor typedIROwnedArchiveLibraryOperation,
    rootSpec typedIROwnedV7RootSpec,names typedIROwnedForwardedFactoryRenderNames,binding typedIROwnedForwardedFactoryBinding)(*typedIROwnedForwardedFactoryRendered,error){
    fail:=func(reason string)(*typedIROwnedForwardedFactoryRendered,error){return nil,fmt.Errorf("unproved checked factory private render: %s",reason)}
    source,err:=typedIROwnedForwardedFactorySourceFor(p,contract,closed,errorRoot,field,lower,rootInput)
    if err!=nil{return nil,err}
    if prior.ID!=source.Declaration||prior.Owner!="parent"||prior.Mode!="derive_interface"||
        prior.ResultPolicy!="selected_concrete_with_runtime_guard"||prior.Hand==""||
        descriptor.Declaration!=prior.ID||descriptor.Hand!=prior.Hand||descriptor.ABISHA256!=prior.ABISHA256||
        descriptor.StateAccess!="owner_read_derive"||len(prior.ByteInputs)!=2||names.LowerFactory!=descriptor.Hand{
        return fail("exact prior checked factory source/descriptor and retained bound contract")
    }
    if !typedIRManualCanonicalDigest(binding.ManifestSHA256)||!typedIRManualCanonicalDigest(binding.LibrarySHA256)||
        typedIRManualDigest(binding.Manifest)!=binding.ManifestSHA256||typedIRManualDigest(binding.Library)!=binding.LibrarySHA256{return fail("independently authorized prior source and library bytes")}
    original,err:=typedIROwnedV11Decode(binding.Manifest);if err!=nil{return nil,err}
    fresh,err:=typedIROwnedV11Decode(binding.Manifest);if err!=nil{return nil,err}
    fresh,report:=typedIROwnedV11Author(p,fresh)
    if report==nil||len(report.Refusals)!=0||!reflect.DeepEqual(original,fresh){return fail("exact complete reauthored prior source manifest")}
    canonical,err:=json.MarshalIndent(fresh,"","  ");if err!=nil{return nil,err}
    canonical=append(canonical,'\n')
    if !bytes.Equal(canonical,binding.Manifest){return fail("exact canonical authored source bytes")}
    library,err:=typedIROwnedArchiveLibraryDecode(binding.Library);if err!=nil{return nil,err}
    if library.ResourceManifestSHA256!=binding.ManifestSHA256{return fail("exact authorized prior library manifest binding")}
    // Require the complete authorized hand descriptor correspondence, not
    // merely the selected declaration's identically spelled row.
    authoredRows:=map[string]typedIROwnedV11AdapterSpec{}
    for _,row:=range original.Adapters{if row.Hand!=""{authoredRows[row.ID]=row}}
    if len(authoredRows)!=len(library.Operations){return fail("complete authorized hand descriptor roster")}
    for _,row:=range library.Operations{
        a,ok:=authoredRows[row.Declaration]
        if !ok||a.Hand!=row.Hand||a.ABISHA256!=row.ABISHA256||!typedIROwnedArchiveLibraryOperationMode(a,row.StateAccess){return fail("actual authorized hand mode and ABI roster")}
    }
    // The independently authorized resource hand asset owns this module.
    // An identically spelled operation in another module is not a match.
    selectedModule:=""
    for _,asset:=range original.HandAssets{
        if asset.RustFile==original.Resource.RustFile&&asset.RustSHA256==original.Resource.RustSHA256{
            if selectedModule!=""{return fail("unique authorized resource hand module")}
            selectedModule=asset.Module
        }
    }
    if selectedModule==""||names.HandModule!=selectedModule{return fail("actual independently authorized hand module")}
    priorRows,descriptorRows,rootRows:=0,0,0
    for _,row:=range original.Adapters{if row.ID==source.Declaration{if !reflect.DeepEqual(row,prior){return fail("actual authorized prior source row")};priorRows++}}
    for _,row:=range library.Operations{if row.Declaration==source.Declaration{if row!=descriptor{return fail("actual authorized prior hand descriptor")};descriptorRows++}}
    for _,row:=range original.ErrorRoots{if row.Variable==rootSpec.Variable{if row!=rootSpec{return fail("actual authorized prior error root")};rootRows++}}
    if priorRows!=1||descriptorRows!=1||rootRows!=1{return fail("unique authorized prior source, hand and root rows")}
    now,decl,err:=typedIROwnedV11CheckedOperation(p,contract.Owner,contract.Derived,prior)
    if err!=nil{return nil,err}
    if decl==nil||decl.origin!=contract.Origin||!reflect.DeepEqual(now,prior){return fail("actual recomputed prior source operation")}
    rootNow,err:=typedIROwnedV11ErrorRoot(p,contract.Owner,rootSpec)
    if err!=nil{return nil,err}
    if rootNow!=rootSpec||rootSpec.Variable!=errorRoot.Name()||errorRoot!=contract.Owner.Obj().Pkg().Scope().Lookup(rootSpec.Variable){
        return fail("actual independently authored original error identity")
    }
    for j,input:=range prior.ByteInputs{
        if input.Parameter!=j||input.Mode!="retained_fresh_bound"||input.Maximum<=0||input.Maximum>64*1024*1024{return fail("exact ordered retained fresh bounds")}
    }
    if !typedIROwnedLifecycleWrapperRole(names.Wrapper){return fail("exact nonshadowing generated wrapper role")}
    for _,name:=range []string{names.ParentHandle,names.ChildHandle,names.RootRole,names.HandModule,names.ClosedObserver,names.SelectedClassObserver,names.LowerFactory,rootSpec.Variable}{
        if !typedIROwnedLifecycleRustIdent(name){return fail("explicit valid Rust candidate symbol")}
    }
    if names.ClosedObserver==names.SelectedClassObserver||names.ClosedObserver==names.LowerFactory||names.SelectedClassObserver==names.LowerFactory||
        names.Wrapper==names.ClosedObserver||names.Wrapper==names.SelectedClassObserver||names.Wrapper==names.LowerFactory||
        names.ParentHandle==names.ChildHandle||names.ParentHandle==names.RootRole||names.ChildHandle==names.RootRole{
        return fail("distinct private generated, owner-observer, class and factory names")
    }
    hand:="crate::"+names.HandModule+"::"
    role:=names.RootRole+"::"+rootSpec.Variable
    digest:=func(parts ...any)(string,error){raw,e:=json.Marshal(parts);if e!=nil{return "",e};return typedIRManualDigest(raw),nil}
    guardABI,err:=digest("go2rust-forwarded-factory-closed-observer/v1",source.SourceABI,source.Guard.ABISHA256,rootSpec,hand+names.ClosedObserver)
    if err!=nil{return nil,err}
    // These independently bound, non-Go class and lower inputs remain
    // separate from the checked original source declaration.
    classABI,err:=digest("go2rust-forwarded-factory-class-observer/v3",source.Factory.RootGate.GuardSHA256,
        source.Factory.RootGate.RootMethod,source.RootClassMethod.ID,source.RootClassMethod.GoSHA256,source.RootClassMethod.DeclarationSHA256,source.RootClassMethod.BodySHA256,source.CandidateABI,source.Factory.ExcludedClassValue,source.Factory.SelectedConcrete,
        source.Factory.Inventory.ConcreteAlternatives,hand+names.SelectedClassObserver)
    if err!=nil{return nil,err}
    lowerABI,err:=digest("go2rust-forwarded-factory-selected-lower/v1",prior.ABISHA256,source.ForwardedDeclaration,
        source.ForwardedBodySHA256,source.Factory.SelectedConcrete,prior.ByteInputs,descriptor,hand+names.LowerFactory,classABI)
    if err!=nil{return nil,err}
    generatedABI,err:=digest("go2rust-forwarded-factory-private-render/v1",source.CandidateABI,source.PublicInterface,
        source.Factory.SelectedConcrete,prior.ABISHA256,rootSpec,names,guardABI,classABI,lowerABI,binding.ManifestSHA256,binding.LibrarySHA256)
    if err!=nil{return nil,err}
    seen:=map[string]bool{}
    for _,abi:=range []string{prior.ABISHA256,source.SourceABI,source.CandidateABI,guardABI,classABI,lowerABI,generatedABI}{
        if !typedIRManualCanonicalDigest(abi)||seen[abi]{return fail("distinct checked source, guard, class, lower and candidate ABIs")};seen[abi]=true
    }
    // The original successful tail returns the interface and nil error.
    // A lower hand SourceError after a proved live/open guard is outside
    // that source tail and must NOT silently become an original Go error.
    // Inputs are private already independently qualified fresh bounds;
    // this body is not a public raw Slice or arbitrary freeze admission.
    body:=fmt.Sprintf(`pub(crate) fn %s(receiver: &%s, start: &crate::go_native_visible_byte_input::VisibleBytes, end: &crate::go_native_visible_byte_input::VisibleBytes) -> Outcome<%s, %s> {
    construct_derived_resource(receiver, ReceiverErrorPolicy { nil: Some(%s), retired: Some(%s) }, |state| {
        if %s(state) { return Outcome::SourceError(%s); }
        if !%s(state) { return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unqualified selected factory root class")); }
        let start = start.as_option();
        let end = end.as_option();
        if start.map_or(0, |x| x.len()) > %dusize || end.map_or(0, |x| x.len()) > %dusize {
            return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("retained fresh factory bound budget"));
        }
        match %s(state, start, end) {
            Outcome::Success(child_state) => Outcome::Success(child_state),
            Outcome::SourceError(_) => Outcome::Unsupported(LocalResourceOperationFault::Unsupported("lower source error outside original nil-error factory tail")),
            Outcome::Unsupported(fault) => Outcome::Unsupported(fault),
        }
    })
}
`,names.Wrapper,names.ParentHandle,names.ChildHandle,names.RootRole,role,role,hand+names.ClosedObserver,role,
        hand+names.SelectedClassObserver,prior.ByteInputs[0].Maximum,prior.ByteInputs[1].Maximum,hand+names.LowerFactory)
    if strings.Count(body,hand+names.LowerFactory+"(")!=1{return fail("one exact source-selected lower invocation")}
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    return &typedIROwnedForwardedFactoryRendered{Checked:source,PriorSource:prior,PriorDescriptor:descriptor,PriorManifestSHA256:binding.ManifestSHA256,PriorLibrarySHA256:binding.LibrarySHA256,
        OriginalErrorRoot:rootSpec,Names:names,GeneratedABI:generatedABI,ClosedObservationABI:guardABI,
        ClassObservationABI:classABI,SelectedLowerABI:lowerABI,Rust:body,NeedsIndependentRetainedFreshBoundAdmission:true,
        NeedsIndependentPublicInterfaceBox:true,NeedsIndependentOriginalErrorIdentity:true,NeedsIndependentLiveOwnerAndClass:true},nil
}
