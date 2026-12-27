package compiler

// Private candidate source rendering only. The checked source receipt
// establishes the original declaration and source guard, not an executable
// owner, concrete class, retained bound, public interface box, or Go-error
// identity. The separate non-Go lower symbols remain explicit obligations.
import (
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

type typedIROwnedForwardedFactoryRendered struct {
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
    errorRoot,field *types.Var,lower *types.Func,prior typedIROwnedV11AdapterSpec,descriptor typedIROwnedArchiveLibraryOperation,
    rootSpec typedIROwnedV7RootSpec,names typedIROwnedForwardedFactoryRenderNames)(*typedIROwnedForwardedFactoryRendered,error){
    fail:=func(reason string)(*typedIROwnedForwardedFactoryRendered,error){return nil,fmt.Errorf("unproved checked factory private render: %s",reason)}
    source,err:=typedIROwnedForwardedFactorySourceFor(p,contract,closed,errorRoot,field,lower)
    if err!=nil{return nil,err}
    if prior.ID!=source.Declaration||prior.Owner!="parent"||prior.Mode!="derive_interface"||
        prior.ResultPolicy!="selected_concrete_with_runtime_guard"||prior.Hand==""||
        descriptor.Declaration!=prior.ID||descriptor.Hand!=prior.Hand||descriptor.ABISHA256!=prior.ABISHA256||
        descriptor.StateAccess!="owner_read_derive"||len(prior.ByteInputs)!=2||names.LowerFactory!=descriptor.Hand{
        return fail("exact prior checked factory source/descriptor and retained bound contract")
    }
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
    classABI,err:=digest("go2rust-forwarded-factory-class-observer/v1",source.Factory.RootGate.GuardSHA256,
        source.Factory.RootGate.RootMethod,source.Factory.ExcludedClassValue,source.Factory.SelectedConcrete,
        source.Factory.Inventory.ConcreteAlternatives,hand+names.SelectedClassObserver)
    if err!=nil{return nil,err}
    lowerABI,err:=digest("go2rust-forwarded-factory-selected-lower/v1",prior.ABISHA256,source.ForwardedDeclaration,
        source.ForwardedBodySHA256,source.Factory.SelectedConcrete,prior.ByteInputs,descriptor,hand+names.LowerFactory,classABI)
    if err!=nil{return nil,err}
    generatedABI,err:=digest("go2rust-forwarded-factory-private-render/v1",source.CandidateABI,source.PublicInterface,
        source.Factory.SelectedConcrete,prior.ABISHA256,rootSpec,names,guardABI,classABI,lowerABI)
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
    return &typedIROwnedForwardedFactoryRendered{Checked:source,PriorSource:prior,PriorDescriptor:descriptor,
        OriginalErrorRoot:rootSpec,Names:names,GeneratedABI:generatedABI,ClosedObservationABI:guardABI,
        ClassObservationABI:classABI,SelectedLowerABI:lowerABI,Rust:body,NeedsIndependentRetainedFreshBoundAdmission:true,
        NeedsIndependentPublicInterfaceBox:true,NeedsIndependentOriginalErrorIdentity:true,NeedsIndependentLiveOwnerAndClass:true},nil
}
