package compiler

// Explicit bounded observer ownership proofs. These authorize only
// private finite value assignment whose actual checked observers are
// confined to the explicit hand cut (or absent), and private zero-only
// opaque storage with no selected-source observer/provider. Neither
// implies universal Go startup equivalence. All other original roots and
// opaque dependencies remain independent obligations in the final binder.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/token"
    "go/ast"
    "strings"
    "go/types"
    "reflect"
    "sort"
)

type typedIROwnedArchivedRunnableOwnershipContract struct {
    Mode string `json:"mode"`
    Scope string `json:"scope"`
    MaterialSHA string `json:"actual_material_sha256"`
    ResourceManifestSHA string `json:"exact_resource_manifest_sha256"`
    HandAssetsSHA string `json:"actual_hand_asset_abi_roster_sha256"`
    OriginalCargoSHA string `json:"exact_original_cargo_sha256"`
    Root *typedIROwnedArchivedRootEffectCandidate `json:"actual_private_root,omitempty"`
    PrivateConstruction *typedIROwnedArchivedPrivateInitEffectFact `json:"actual_private_source_construction,omitempty"`
    PrivateRegistration *typedIROwnedArchivedRunnablePrivateCallableRegistration `json:"actual_private_callable_registration,omitempty"`
    BlankAssertion *typedIROwnedArchivedBlankInterfaceAssertionSource `json:"actual_discarded_blank_interface_assertion,omitempty"`
    FreshBitset *typedIROwnedArchivedFreshBitsetSource `json:"actual_fresh_finite_bitset_construction,omitempty"`
    FiniteArrayIIFE *typedIROwnedArchivedFiniteArrayIIFESource `json:"actual_source_finite_local_array_iife,omitempty"`
    LocalEndianProbe *typedIROwnedArchivedLocalEndianProbeSource `json:"actual_target_local_endian_probe,omitempty"`
    ClosureFactory *typedIROwnedArchivedDeferredClosureFactorySource `json:"actual_source_deferred_closure_factory,omitempty"`
    ClosedEnvDefault *typedIROwnedArchivedClosedEnvDefaultSource `json:"actual_closed_process_environment_default,omitempty"`
    UnenteredSourceObservers []typedIRArchiveDiagnosticSourceReference `json:"unentered_original_source_observers_owned_by_replacement,omitempty"`
    Opaque *typedIROwnedArchivedStockLocalSourceReceipt `json:"actual_private_opaque_local_storage,omitempty"`
    CanonicalErrors []typedIROwnedArchivedRunnableCanonicalErrorLocalAllocation `json:"actual_canonical_local_error_allocations,omitempty"`
    CanonicalErrorMetadata *typedIROwnedArchivedCanonicalErrorMetadataEffect `json:"actual_canonical_error_type_metadata_local_effect,omitempty"`
    RuntimeBootstrap *typedIROwnedArchivedLanguageRuntimeBootstrapContract `json:"actual_language_runtime_bootstrap_contract,omitempty"`
    HandObserverDeclarations []string `json:"actual_hand_cut_observer_declarations,omitempty"`
    CanonicalExternalInstances []IRInstanceID `json:"actual_bound_external_instances"`
    ConcreteInterfaceSites int `json:"actual_bound_interface_sites"`
    OriginalOpaqueSourceGlobalCallableReferences int `json:"all_original_selected_source_opaque_refs"`
    OriginalOpaqueSourceCallSites int `json:"all_original_selected_source_opaque_calls"`
}
type typedIROwnedArchivedRunnableCanonicalErrorLocalAllocation struct {
    Ordinal int `json:"checked_local_initorder_ordinal"`
    Global string `json:"actual_checked_local_error_global"`
    Message string `json:"actual_checked_constant_error_message"`
    SourceReadonly bool `json:"actual_source_readonly_candidate"`
    LocalReadonly bool `json:"actual_local_readonly_candidate"`
}
type typedIROwnedArchivedRunnableOwnershipCandidate struct {
    ContractID string `json:"contract_id"`
    Contract typedIROwnedArchivedRunnableOwnershipContract `json:"checked_contract"`
}
func typedIROwnedArchivedRunnableContractID(c typedIROwnedArchivedRunnableOwnershipContract)(string,error){
    raw,e:=json.Marshal(c);if e!=nil{return "",e}
    return c.Mode+":"+typedIRManualDigest(raw),nil
}
// Derive the exact physical candidate contract roster from the same
// current material graph. Caller-selected modes do not create proof.
func typedIROwnedArchivedRunnableOwnershipCandidatesFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    handInputs *typedIROwnedArchiveRunnableInputs)([]typedIROwnedArchivedRunnableOwnershipCandidate,error){
    fail:=func(reason string)([]typedIROwnedArchivedRunnableOwnershipCandidate,error){return nil,fmt.Errorf("unproved bounded observer local ownership candidates: %s",reason)}
    if source==nil||observed==nil||observed.Schema!="go2rust-archived-owned-material-startup-observation/v1"||
        observed.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
        len(observed.Failure)!=0||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.candidate==nil||
        observed.SourceEffects==nil||observed.OpaqueSource==nil||observed.Errors==nil||observed.boolPlan==nil||
        observed.Observers==nil||handInputs==nil||handInputs.spec==nil||handInputs.combined==nil||handInputs.combined.library==nil||
        observed.InputSHA256!=typedIRManualDigest(handInputs.combined.raw){return fail("exact complete current material source/IR and hand input")}
    if err:=handInputs.recheck();err!=nil{return nil,err}
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    d,c:=observed.Dynamic,observed.candidate;p,b,q:=d.IR.scratch,d.IR.bindings,d.planner
    if p==nil||b==nil||q==nil||b.Graph==nil||b.Graph.archiveCutObservation==nil||
        typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=q||
        c!=b.Graph.archiveCutObservation.combinedStartup||c.source!=source||c.program!=p||c.bindings!=b||c.planner!=q||c.disposition==nil||c.disposition.program!=source||
        observed.Errors.source!=source||observed.Errors.program!=p||observed.Errors.bindings!=b||observed.Errors.planner!=q||
        observed.Errors.dependency==nil||observed.Errors.stock==nil||observed.boolPlan.source!=source||
        observed.boolPlan.program!=p||observed.boolPlan.bindings!=b||observed.boolPlan.sourcePlan!=c.startup||q.stock!=nil{
        return fail("same exact actual provisional combined registry")
    }
    current,err:=typedIROwnedArchivedRootEffectsFor(source,d,observed.Errors);if err!=nil{return nil,err}
    if !reflect.DeepEqual(current,observed.SourceEffects){return fail("same current actual root effects and source/IR observers")}
    observers,err:=typedIROwnedArchivedCombinedObserverCensusFor(source,d);if err!=nil{return nil,err}
    if !reflect.DeepEqual(observers,observed.Observers){return fail("same complete actual source and IR observer inventory")}
    if err:=observed.Errors.dependency.revalidateSource();err!=nil{return nil,err}
    if observers.ClosureFrames!=0||observers.DynamicSites!=len(d.Sites)+observed.Errors.InterfaceSites||
        len(d.OpaqueErrorInterfaceSites)!=observed.Errors.InterfaceSites{return fail("all entered callable/interface boundaries explicitly bound")}
    // All external instances must be the checked canonical stock error
    // or explicit startup bool provider shells. No arbitrary foreign
    // callee/closure/provider can discharge a private observer.
    externals:=map[IRInstanceID]bool{}
    for _,row:=range observed.Errors.Calls{if row.Callee==0{return fail("actual canonical stock call instance")};externals[row.Callee]=true}
    for _,row:=range observed.boolPlan.Receipts{if row.Callee==0{return fail("actual startup provider call instance")};externals[row.Callee]=true}
    externalOwners:=map[string]bool{}
    for _,row:=range observers.OpaqueInstances{
        if !externals[row.Instance]||row.Package==""{return fail("unbound actual external effect observer")}
        delete(externals,row.Instance);externalOwners[row.Package]=true
    }
    if len(externals)!=0{return fail("unmatched actual external callable proof")}
    ids:=[]IRInstanceID{}
    for _,row:=range observers.OpaqueInstances{ids=append(ids,row.Instance)}
    sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    cut:=b.Graph.archiveCutObservation
    for _,f:=range p.Functions{
        if f==nil||cut.seen[f.Instance]!=""{continue}
        if f.Closure!=0{return fail("unresolved actual closure effect")}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Closure!=0||len(i.SelectCases)!=0||i.Callee!=0&&!typedIROwnedArchivedRunnableBoundMethodCallee(observed,f,block.ID,index,i){return fail("unresolved actual callable, closure or select effect")}
        }}
    }
    library:=handInputs.combined.library
    assets,err:=typedIROwnedArchiveLibraryCaptureAssets(library);if err!=nil{return nil,err}
    if assets==nil||assets.input!=library||len(assets.Rows)==0||len(observed.HandOperations)!=len(library.byID)||
        len(observers.HandBodies)!=len(library.byID){return fail("complete actual exact hand cut and asset contracts")}
    handIDs:=map[string]bool{}
    for _,op:=range observed.HandOperations{
        want,ok:=library.byID[op.Declaration]
        if !ok||want!=op||handIDs[op.Declaration]||op.Hand==""||op.StateAccess==""||!typedIRManualCanonicalDigest(op.ABISHA256){
            return fail("actual checked hand role, source ABI and state boundary")
        }
        handIDs[op.Declaration]=true
    }
    for _,id:=range observers.HandBodies{if !handIDs[id]{return fail("actual checked hand body descriptor")}}
    assetRaw,err:=json.Marshal(struct{
        Rows []typedIROwnedArchiveLibraryHandAsset
        Operations []typedIROwnedArchiveLibraryOperation
        Cargo,Lock string
    }{assets.Rows,observed.HandOperations,assets.CargoManifestSHA256,assets.CargoLockSHA256});if err!=nil{return nil,err}
    base:=typedIROwnedArchivedRunnableOwnershipContract{MaterialSHA:observed.InputSHA256,ResourceManifestSHA:typedIRManualDigest(library.sourceManifest),
        HandAssetsSHA:typedIRManualDigest(assetRaw),OriginalCargoSHA:typedIRManualDigest(handInputs.originalCargo),CanonicalExternalInstances:ids,
        ConcreteInterfaceSites:observers.DynamicSites}
    // Original checked source references remain explicit; actual
    // entered source observers are separately joined to exact current
    // generated/retained pointers before classifying runtime ownership.
    if source.archiveSource==nil||source.archiveSource.graph==nil||source.archiveSource.graph.ownedSource==nil{return fail("complete actual archived source registry")}
    report:=source.archiveSource.graph.ownedSource.report
    if report==nil||report.SourceReferences==nil||!report.SourceReferences.Complete||report.SourceCalls==nil||!report.SourceCalls.Complete{return fail("complete actual checked source references")}
    activeOpaque,err:=typedIROwnedArchivedRunnableActiveOpaqueTargets(source,observed);if err!=nil{return nil,err}
    originalOpaqueRefCounts:=map[string]int{}
    originalOpaqueCallCounts:=map[string]int{}
    for _,ref:=range report.SourceReferences.Sites{if ref.Package!=""&&source.StockPaths[ref.Package]{originalOpaqueRefCounts[ref.Package]++}}
    for _,call:=range report.SourceCalls.Sites{if call.Package!=""&&source.StockPaths[call.Package]{originalOpaqueCallCounts[call.Package]++}}
    // A direct source linker alias can bypass ordinary checked use
    // objects. Keep any matching declaration/target outside this local
    // ownership class. Other opaque link effects are still separate.
    linkAliases:=map[string]bool{}
    for _,file:=range source.Files[1:]{
        if file.AST==nil{continue}
        for _,group:=range file.AST.Comments{for _,comment:=range group.List{
            fields:=strings.Fields(comment.Text)
            if len(fields)==0||fields[0]!="//go:linkname"{continue}
            if len(fields)<2||len(fields)>3{return fail("unmodeled selected source linker alias")}
            for _,name:=range fields[1:]{linkAliases[name]=true}
        }}
    }
    globals:=map[string]typedIROwnedArchivedCombinedGlobalObserver{}
    for _,row:=range observers.Globals{if globals[row.Source.ID].Source.ID!=""{return fail("unique original checked global observer row")};globals[row.Source.ID]=row}
    out:=[]typedIROwnedArchivedRunnableOwnershipCandidate{}
    categoryFailures:=[]string{}
    emit:=func(contract typedIROwnedArchivedRunnableOwnershipContract)error{
        id,e:=typedIROwnedArchivedRunnableContractID(contract);if e!=nil{return e}
        out=append(out,typedIROwnedArchivedRunnableOwnershipCandidate{id,contract});return nil
    }
    originalRoots:=map[typedIROwnedArchivedRetainedRootRequest]typedIROwnedArchivedRetainedRoot{}
    for _,r:=range c.disposition.AllOriginalRootRows{originalRoots[r.Source]=r.root}
    for i:=range current.AllRoots{
        root:=&current.AllRoots[i]
        if root.Selected||len(root.ObserverJoin)==0||root.ConservativeSourceUnknownCalls!=0||root.ConservativeSourceOpaqueCalls!=0||
            root.ConservativeSourceBodylessCalls!=0||len(root.ConservativeSourceRootDependencies)!=0{continue}
        switch root.SourceEffect{
        case "checked_constant_unboxed_value_assignment_only_source_effect_candidate","checked_finite_constant_array_record_value_assignment_only_source_effect_candidate":
        default:continue
        }
        original,ok:=originalRoots[root.Source]
        if !ok||original.initializer==nil||len(original.initializer.Lhs)!=len(root.ObserverJoin){continue}
        for _,lhs:=range original.initializer.Lhs{
            if lhs==nil||lhs.Pkg()==nil||lhs.Name()=="_"||lhs.Exported()||linkAliases[lhs.Name()]||
                linkAliases[lhs.Pkg().Path()+"."+lhs.Name()]{ok=false;break}
        }
        if !ok{continue}
        exactHand:=map[string]bool{};valid:=true
        for _,ref:=range root.ObserverJoin{
            g,ok:=globals[ref.GlobalID]
            if !ok||g.InitializerOwner!=root.Source.Owner||g.SelectedInitializer||ref.Exported||ref.ActualSource!=0||ref.ActualIR!=0||
                ref.OutsideSource!=0||ref.NonReadSourceUses!=0||len(g.ActualSource)!=0||len(g.ActualIR)!=0||len(g.OutsideSource)!=0||
                len(g.HandSource)!=ref.HandSource{valid=false;break}
            pkg:=source.Compiler.pkgs[g.Source.Package]
            if pkg==nil||pkg.Type==nil{valid=false;break}
            v,ok:=pkg.Type.Scope().Lookup(g.Source.Name).(*types.Var)
            if !ok||v.Exported()||typedIRArchiveDiagnosticGlobalID(v)!=ref.GlobalID{valid=false;break}
            for _,site:=range g.HandSource{
                if !handIDs[site.Owner]||site.Target!=ref.GlobalID||site.Access!="read"{valid=false;break}
                exactHand[site.Owner]=true
            }
            if !valid{break}
        }
        if !valid{continue}
        contract:=base;contract.Mode="hand-private-finite-value/v1"
        contract.Scope="bounded observer private finite value assignment only; exact hand cut owns isolated implementation state; no original generated/retained/outside observer or source call; independent hand behavior acceptance remains required"
        contract.Root=root
        for id:=range exactHand{contract.HandObserverDeclarations=append(contract.HandObserverDeclarations,id)}
        sort.Strings(contract.HandObserverDeclarations)
        if err:=emit(contract);err!=nil{return nil,err}
    }
    // Broader private fresh-storage and stored callable construction.
    // The exact original source grammar proves no eager arbitrary
    // call/process/env/exit effect, not allocator equivalence or future
    // callable behavior. Other original bodies may read/mutate this
    // private state: those bodies remain unentered and are explicitly
    // assigned to the typed hand replacement's bounded private domain.
    // The actual complete generated/retained source and IR observer
    // closure above, not absence of original syntax, is the boundary.
    private,err:=typedIROwnedArchivedPrivateInitializerEffectsFor(source,c.disposition);if err!=nil{return nil,err}
    if private==nil||private.Status!="checked_private_source_construction_candidates_no_effect_ownership_or_execution_authority"{
        return fail("actual exact private source construction census")
    }
    byRoot:=map[typedIROwnedArchivedRetainedRootRequest]*typedIROwnedArchivedRootEffectCandidate{}
    for i:=range current.AllRoots{row:=&current.AllRoots[i];byRoot[row.Source]=row}
    for i:=range private.Candidates{
        fact:=&private.Candidates[i];root:=byRoot[fact.Root]
        if root==nil||root.Selected||root.SourceEffect!="unresolved_original_source_effect"||
            len(root.ObserverJoin)!=1||root.ObserverJoin[0].GlobalID!=fact.Global||fact.Status!="checked_private_fresh_storage_and_deferred_callable_construction_source_candidate_no_ownership"{continue}
        ref:=root.ObserverJoin[0];g,ok:=globals[ref.GlobalID]
        if !ok||ref.Exported||ref.ActualSource!=0||ref.ActualIR!=0||len(g.ActualSource)!=0||len(g.ActualIR)!=0||
            g.InitializerOwner!=root.Source.Owner||g.SelectedInitializer||len(g.HandSource)!=ref.HandSource||len(g.OutsideSource)!=ref.OutsideSource{continue}
        pkg:=source.Compiler.pkgs[g.Source.Package]
        if pkg==nil||pkg.Type==nil{continue}
        v,ok:=pkg.Type.Scope().Lookup(g.Source.Name).(*types.Var)
        if !ok||v.Exported()||typedIRArchiveDiagnosticGlobalID(v)!=fact.Global||linkAliases[v.Name()]||linkAliases[v.Pkg().Path()+"."+v.Name()]{continue}
        contract:=base;contract.Mode="hand-private-source-construction-replaced-dependency/v1";contract.Root=root;contract.PrivateConstruction=fact
        contract.Scope="bounded explicit hand-owned private fresh storage and deferred callable construction; original unentered private state semantics not equivalent or proven, no active generated/retained source or IR observer, no eager arbitrary original external effect; final manual runtime behavior acceptance independently required"
        exactHand:=map[string]bool{};valid:=true
        for _,site:=range g.HandSource{
            if !handIDs[site.Owner]||site.Target!=fact.Global{valid=false;break}
            exactHand[site.Owner]=true
        }
        if !valid{continue}
        for id:=range exactHand{contract.HandObserverDeclarations=append(contract.HandObserverDeclarations,id)}
        sort.Strings(contract.HandObserverDeclarations)
        contract.UnenteredSourceObservers=append([]typedIRArchiveDiagnosticSourceReference(nil),g.OutsideSource...)
        if err:=emit(contract);err!=nil{return nil,err}
    }
    // Original exported spelling inside a dependency is not an
    // actual generated public Go API. A distinct bounded contract
    // applies only to the exact unentered source construction and
    // actual absent generated/retained source/IR observers.
    exported,err:=typedIROwnedArchivedUnenteredExportedInitializerEffectsFor(source,c.disposition);if err!=nil{return nil,err}
    if exported==nil||exported.Status!="checked_exported_source_spelling_construction_candidates_no_effect_ownership_or_execution_authority"{
        return fail("actual distinct exported-spelling source construction census")
    }
    for i:=range exported.Candidates{
        fact:=&exported.Candidates[i];root:=byRoot[fact.Root]
        if root==nil||root.Selected||root.Source.Package==source.archiveSource.graph.main||root.SourceEffect!="unresolved_original_source_effect"||
            len(root.ObserverJoin)!=1||root.ObserverJoin[0].GlobalID!=fact.Global||
            fact.Status!="checked_exported_source_spelling_fresh_storage_and_deferred_callable_construction_candidate_no_ownership"{continue}
        ref:=root.ObserverJoin[0];g,ok:=globals[ref.GlobalID]
        if !ok||!ref.Exported||ref.ActualSource!=0||ref.ActualIR!=0||len(g.ActualSource)!=0||len(g.ActualIR)!=0||
            g.InitializerOwner!=root.Source.Owner||g.SelectedInitializer||len(g.HandSource)!=ref.HandSource||len(g.OutsideSource)!=ref.OutsideSource{continue}
        pkg:=source.Compiler.pkgs[g.Source.Package];if pkg==nil||pkg.Type==nil{continue}
        v,ok:=pkg.Type.Scope().Lookup(g.Source.Name).(*types.Var)
        if !ok||!v.Exported()||typedIRArchiveDiagnosticGlobalID(v)!=fact.Global||linkAliases[v.Name()]||linkAliases[v.Pkg().Path()+"."+v.Name()]{continue}
        contract:=base;contract.Mode="hand-unentered-exported-dependency-local-source-construction/v1";contract.Root=root;contract.PrivateConstruction=fact
        contract.Scope="bounded explicit hand-owned unentered dependency-local state with exported original spelling but no generated public Go API or actual generated/retained source/IR observer; exact source fresh storage/deferred construction, no eager external effect; original exported identity not universally equivalent"
        exactHand:=map[string]bool{};valid:=true
        for _,site:=range g.HandSource{if !handIDs[site.Owner]||site.Target!=fact.Global{valid=false;break};exactHand[site.Owner]=true}
        if !valid{continue}
        for id:=range exactHand{contract.HandObserverDeclarations=append(contract.HandObserverDeclarations,id)}
        sort.Strings(contract.HandObserverDeclarations)
        contract.UnenteredSourceObservers=append([]typedIRArchiveDiagnosticSourceReference(nil),g.OutsideSource...)
        if err:=emit(contract);err!=nil{return nil,err}
    }
    for _,original:=range c.disposition.AllOriginalRootRows{
        root:=byRoot[original.Source]
        if root==nil||root.Selected||root.Source.Kind!="variable_initializer"||root.SourceEffect!="unresolved_original_source_effect"||
            original.root.initializer==nil||len(original.root.initializer.Lhs)!=1{continue}
        lhs:=original.root.initializer.Lhs[0];if lhs==nil{continue}
        if lhs.Name()=="_"{
            if len(root.ObserverJoin)!=0{continue}
            fact,e:=typedIROwnedArchivedBlankInterfaceAssertionSourceFor(source,original.root)
            if e!=nil||fact==nil||fact.Root!=root.Source||fact.Status!="checked_actual_blank_nil_or_fresh_zero_pointer_interface_assignment_no_stored_state_or_external_call_source_only"{continue}
            contract:=base;contract.Mode="hand-discarded-interface-assertion-source/v1";contract.Root=root;contract.BlankAssertion=fact
            contract.Scope="bounded exact original discarded typed nil or fresh zero pointer interface assertion, no stored global or escaping identity/eager external call; source initialization row explicitly dispositioned, no arbitrary allocator/interface operation equivalence"
            if err:=emit(contract);err!=nil{return nil,err}
            continue
        }
        if len(root.ObserverJoin)!=1||root.Source.Package==source.archiveSource.graph.main{continue}
        fact,e:=typedIROwnedArchivedFreshBitsetSourceFor(source,original.root)
        if e!=nil||fact==nil||fact.Root!=root.Source||fact.Status!="checked_actual_finite_fresh_bitset_construction_source_only_no_ownership"{continue}
        ref:=root.ObserverJoin[0];g,ok:=globals[ref.GlobalID]
        if !ok||fact.Global!=ref.GlobalID||typedIRArchiveDiagnosticGlobalID(lhs)!=fact.Global||lhs.Exported()!=ref.Exported||
            ref.ActualSource!=0||ref.ActualIR!=0||len(g.ActualSource)!=0||len(g.ActualIR)!=0||g.InitializerOwner!=root.Source.Owner||g.SelectedInitializer||
            len(g.HandSource)!=ref.HandSource||len(g.OutsideSource)!=ref.OutsideSource||
            linkAliases[lhs.Name()]||linkAliases[lhs.Pkg().Path()+"."+lhs.Name()]{continue}
        contract:=base;contract.Mode="hand-unentered-finite-bitset-source-construction/v1";contract.Root=root;contract.FreshBitset=fact
        contract.Scope="bounded explicit hand-owned unentered finite source bitset construction (fresh local fixed array, exact constant variadic indices and local receiver update), no eager external effect/actual generated or retained source/IR observer; original exported spelling/identity not universally equivalent"
        exactHand:=map[string]bool{};valid:=true
        for _,site:=range g.HandSource{if !handIDs[site.Owner]||site.Target!=fact.Global{valid=false;break};exactHand[site.Owner]=true}
        if !valid{continue}
        for id:=range exactHand{contract.HandObserverDeclarations=append(contract.HandObserverDeclarations,id)}
        sort.Strings(contract.HandObserverDeclarations)
        contract.UnenteredSourceObservers=append([]typedIRArchiveDiagnosticSourceReference(nil),g.OutsideSource...)
        if err:=emit(contract);err!=nil{return nil,err}
    }
    // Separate exact source construction proofs for unentered
    // dependency-local IIFE, pinned target local endian probe, and
    // returned closure factories. Actual direct original hand source
    // observers are refused for these narrower classes as well.
    eligible:=func(root *typedIROwnedArchivedRootEffectCandidate)(typedIROwnedArchivedCombinedGlobalObserver,bool){
        if root==nil||root.Selected||root.SourceEffect!="unresolved_original_source_effect"||len(root.ObserverJoin)!=1||
            root.Source.Package==source.archiveSource.graph.main{return typedIROwnedArchivedCombinedGlobalObserver{},false}
        ref:=root.ObserverJoin[0];g,ok:=globals[ref.GlobalID]
        if !ok||ref.ActualSource!=0||ref.ActualIR!=0||ref.HandSource!=0||len(g.ActualSource)!=0||len(g.ActualIR)!=0||
            len(g.HandSource)!=0||len(g.OutsideSource)!=ref.OutsideSource||g.SelectedInitializer||g.InitializerOwner!=root.Source.Owner{return g,false}
        pkg:=source.Compiler.pkgs[g.Source.Package];if pkg==nil||pkg.Type==nil{return g,false}
        v,ok:=pkg.Type.Scope().Lookup(g.Source.Name).(*types.Var)
        if !ok||typedIRArchiveDiagnosticGlobalID(v)!=ref.GlobalID||v.Exported()!=ref.Exported||
            linkAliases[v.Name()]||linkAliases[v.Pkg().Path()+"."+v.Name()]{return g,false}
        return g,true
    }
    enteredSourceSpans:=[]IRSpan{}
    for _,inst:=range b.Graph.Instances(){
        if inst==nil{return fail("actual ordered combined source instances")}
        if inst.InitOwner||inst.Decl==nil{continue}
        span:=source.SpanNode(inst.Decl);if span.File==0{return fail("actual physical checked entered source declaration")}
        enteredSourceSpans=append(enteredSourceSpans,span)
    }
    sourceFactoryUnentered:=func(fact *typedIROwnedArchivedDeferredClosureFactorySource)bool{
        if fact==nil||fact.FactorySpan.File==0||fact.ClosureSpan.File!=fact.FactorySpan.File||
            fact.ClosureSpan.Start<fact.FactorySpan.Start||fact.ClosureSpan.End>fact.FactorySpan.End||
            fact.FactorySpan.End<=fact.FactorySpan.Start||fact.ClosureSpan.End<=fact.ClosureSpan.Start||
            len(b.Graph.closures)!=0||observers.ClosureFrames!=0{return false}
        for _,span:=range enteredSourceSpans{
            if span.File==fact.FactorySpan.File&&span.Start<fact.FactorySpan.End&&fact.FactorySpan.Start<span.End{return false}
            if span.File==fact.ClosureSpan.File&&span.Start<fact.ClosureSpan.End&&fact.ClosureSpan.Start<span.End{return false}
        }
        return true
    }
    for _,original:=range c.disposition.AllOriginalRootRows{
        root:=byRoot[original.Source];g,ok:=eligible(root)
        if !ok||original.Source.Kind!="variable_initializer"{continue}
        var contract=base
        contract.Root=root;contract.UnenteredSourceObservers=append([]typedIRArchiveDiagnosticSourceReference(nil),g.OutsideSource...)
        if fact,e:=typedIROwnedArchivedFiniteArrayIIFESourceFor(source,original.root);e==nil&&fact!=nil&&fact.Root==root.Source&&fact.Global==g.Source.ID&&
            fact.Status=="checked_actual_finite_local_array_iife_source_evaluation_only_no_ownership"&&fact.Length>0&&
            fact.Iterations==fact.Length&&fact.IndexedWrites==fact.Length&&typedIRManualCanonicalDigest(fact.CanonicalValueSHA256){
            contract.Mode="hand-unentered-finite-local-array-iife/v1";contract.FiniteArrayIIFE=fact
            contract.Scope="bounded explicit hand-owned unentered exact local finite array source IIFE evaluation, actual checked fixed extent/index/write/evaluated value digest, no actual generated/retained/direct hand-source observer or eager external effect, no universal original dependency state identity"
        }else if fact,e:=typedIROwnedArchivedLocalEndianProbeSourceFor(source,original.root);e==nil&&fact!=nil&&fact.Root==root.Source&&fact.Global==g.Source.ID&&
            fact.Status=="checked_exact_local_uint16_byte_endian_probe_pinned_target_source_only_no_unsafe_provider"&&fact.ExpectedLittleEndian{
            contract.Mode="hand-unentered-local-endian-profile-state/v1";contract.LocalEndianProbe=fact
            contract.Scope="bounded explicit hand-owned unentered exact pinned-target local uint16 endian probe, same local address sampled and discarded, no actual generated/retained/direct hand-source observer or arbitrary unsafe provider"
        }else if fact,e:=typedIROwnedArchivedDeferredClosureFactorySourceFor(source,original.root);e==nil&&fact!=nil&&fact.Root==root.Source&&fact.Global==g.Source.ID&&
            fact.Status=="checked_actual_returned_closure_factory_eager_source_effect_only_no_ownership"&&fact.DeferredBodyInvocationUnresolved&&
            sourceFactoryUnentered(fact){
            contract.Mode="hand-unentered-deferred-closure-factory/v1";contract.ClosureFactory=fact
            contract.Scope="bounded explicit hand-owned unentered actual constant/nil returned closure factory, exact eager source guard/capture and deferred source metadata, no actual generated/retained/direct hand-source observer or entered factory/closure invocation, no universal original callable behavior"
        }else{continue}
        if err:=emit(contract);err!=nil{return nil,err}
    }
    registrations,err:=typedIROwnedArchivedRunnablePrivateRegistrationsFor(source,observed)
    if err!=nil{categoryFailures=append(categoryFailures,err.Error());registrations=nil}
    for i:=range registrations{
        registration:=&registrations[i];root:=byRoot[registration.Root]
        if root==nil||root.Selected||root.SourceEffect!="unresolved_original_source_effect"{continue}
        contract:=base;contract.Mode="hand-private-opaque-callable-registration-replaced-dependency/v1"
        contract.Root=root;contract.PrivateRegistration=registration
        contract.Scope="bounded explicit hand-owned original private zero callable storage registration, exact actual original assignment but no actual generated/retained source/IR global observer or entered foreign origin; original unentered callable semantics and linkage not equivalent or admitted, no original invocation or eager host effect"
        if err:=emit(contract);err!=nil{return nil,err}
    }
    // Runtime-owned local storage/value construction contracts.
    // Original export spelling is not a generated public API:
    // actual complete entered references/calls/provider instances
    // decide the bounded observer boundary. All original local
    // names, value effects and unentered reference counts remain
    // explicit. All opaque dependencies require independent rows.
    anyActions:=len(observed.Errors.stock.initializationActions())!=0
    for i:=range observed.OpaqueSource.Rows{
        row:=&observed.OpaqueSource.Rows[i];name:=row.Original.Package
        if name==""||row.Failure!=""||!row.PhysicalSourceAuthenticated||!row.CheckedSourceInitOrder||
            row.ExplicitInitCount!=0||len(row.Blockers)!=0||len(row.LocalSites)==0||len(row.SourceSHA)==0||
            row.NoLocalWorkCandidate||activeOpaque.References[name]||anyActions{continue}
        localNames:=map[string]bool{};valid:=true
        for _,site:=range row.LocalSites{
            if site.Kind!="variable"||site.Name==""||site.Name=="_"||!token.IsIdentifier(site.Name)||
                localNames[site.Name]||linkAliases[site.Name]||linkAliases[name+"."+site.Name]||
                !typedIRManualCanonicalDigest(row.SourceSHA[site.File]){valid=false;break}
            localNames[site.Name]=true
        }
        if !valid{continue}
        contract:=base
        contract.Opaque=row
        contract.OriginalOpaqueSourceGlobalCallableReferences=originalOpaqueRefCounts[name]
        contract.OriginalOpaqueSourceCallSites=originalOpaqueCallCounts[name]
        if name=="errors"&&activeOpaque.Calls[name]&&externalOwners[name]{
            // Only the actual bound canonical stock error provider.
            // Its separate selected source proof establishes every
            // local original initializer as a fresh constant text
            // error allocation, not an arbitrary package effect.
            plan:=observed.Errors
            if plan.constructor==nil||plan.constructor.source==nil||plan.constructor.source.graph!=plan.dependency{continue}
            proof,e:=prepareTypedIRStockTextErrorEffects(q,plan.dependency)
            if e!=nil||proof==nil||proof.graph!=plan.dependency||proof.constructor==nil||
                proof.constructor.exportedNew!=plan.constructor.exportedNew||proof.constructor.method!=plan.constructor.method||
                len(proof.packages)!=1{continue}
            pkg:=proof.packages[0]
            if pkg==nil||pkg.source==nil||pkg.source.owner!=plan.dependency.owners[name]||
                len(pkg.otherInit)!=1||len(pkg.otherLocal)!=1||len(pkg.allocations)+len(pkg.otherInit)!=row.InitializerCount||len(pkg.allocations)==0{continue}
            metadata,e:=typedIROwnedArchivedCanonicalErrorMetadataFor(observed,proof,pkg)
            if e!=nil||metadata==nil||!localNames[metadata.Global]{continue}
            contract.CanonicalErrorMetadata=metadata
            for _,effect:=range pkg.allocations{
                if effect.owner!=pkg.source.owner||effect.sourceVar==nil||!localNames[effect.sourceVar.Name()]||!effect.immutableCandidate(){
                    valid=false;break
                }
                contract.CanonicalErrors=append(contract.CanonicalErrors,typedIROwnedArchivedRunnableCanonicalErrorLocalAllocation{
                    effect.initIndex,effect.sourceVar.Name(),effect.message,effect.readonlySource,effect.readonlyLocal})
            }
            if !valid{continue}
            contract.Mode="runtime-canonical-text-error-and-type-metadata-local/v1"
            contract.Scope="bounded actual canonical New/Is/error.Error provider owns original package-local text-error identity allocation and checked unentered builtin error type metadata; actual generated source/IR global observer absent, no As/reflect/unsafe operation authority, original exported identity not universally equivalent, direct opaque dependencies separately dispositioned"
        }else{
            if activeOpaque.Calls[name]||externalOwners[name]{continue}
            if row.InitializerCount==0{
                contract.Mode="runtime-zero-local-storage-replaced-dependency/v1"
                contract.Scope="bounded observer runtime-owned original dependency-local zero storage; zero actual InitOrder/explicit init, no active executable global/callable observer or unresolved eager local effect; original exported identity not universally equivalent"
            }else{
                effect:=row.LocalValueEffects
                if effect==nil||row.LocalValueEffectsFailure!=""||!effect.AllLocalValueConstructionCandidate||
                    len(effect.Roots)!=row.InitializerCount||effect.ExplicitInits!=0{continue}
                contract.Mode="runtime-local-value-construction-replaced-dependency/v1"
                contract.Scope="bounded observer runtime-owned original local value/fresh storage/deferred callable construction; all actual ordered eager source roots checked no arbitrary external effect, no active executable global/callable observer, original private state/identity and future original callable semantics not universally equivalent"
            }
        }
        if err:=emit(contract);err!=nil{return nil,err}
    }
    explicit,err:=typedIRDecodeArchivedRunnableStartupDisposition(handInputs.dispositionRaw);if err!=nil{return nil,err}
    if explicit.LanguageRuntimeProfile!=nil{
        bootstrap,err:=typedIROwnedArchivedLanguageRuntimeBootstrapFor(source,observed,handInputs,explicit.LanguageRuntimeProfile,activeOpaque,externalOwners)
        if err!=nil{categoryFailures=append(categoryFailures,err.Error())}else if bootstrap==nil||!bootstrap.ScopeRequiresActualRuntimeAcceptance{
            categoryFailures=append(categoryFailures,"unproved actual explicit language runtime bootstrap profile")
        }else{
        for _,original:=range c.disposition.AllOriginalRootRows{
            root:=byRoot[original.Source];g,ok:=eligible(root)
            if !ok||original.Source.Kind!="variable_initializer"{continue}
            fact,e:=typedIROwnedArchivedClosedEnvDefaultSourceFor(source,observed,original.root,bootstrap)
            if e!=nil||fact==nil||fact.Root!=root.Source||fact.Global!=g.Source.ID||!fact.RequiresAllPriorStartupEffectsSealed||
                fact.Status!="actual_checked_closed_process_absent_environment_key_returns_constant_default_before_parse_candidate_no_runtime_provider"{continue}
            contract:=base;contract.Mode="hand-unentered-closed-env-default-state/v1";contract.Root=root;contract.ClosedEnvDefault=fact
            contract.Scope="bounded explicit hand-owned unentered original dependency-local default value from exact checked absent-key closed native/current process profile, no actual generated/retained/direct hand-source observer, exact early default return before parsing; requires all prior original startup effects separately sealed, no arbitrary environment operation/provider or external effect waiver"
            contract.UnenteredSourceObservers=append([]typedIRArchiveDiagnosticSourceReference(nil),g.OutsideSource...)
            if err:=emit(contract);err!=nil{return nil,err}
        }
        member:=map[string]bool{};for _,row:=range bootstrap.Closure{member[row.Package]=true}
        for i:=range observed.OpaqueSource.Rows{
            row:=&observed.OpaqueSource.Rows[i];name:=row.Original.Package
            if !member[name]||row.NoLocalWorkCandidate||row.NoLocalKnownDirectiveCandidate||row.BuiltinPseudoNoNativeStartupCandidate{continue}
            contract:=base;contract.Mode="runtime-language-bootstrap-replaced-dependency/v1"
            contract.Scope=bootstrap.Scope;contract.Opaque=row;contract.RuntimeBootstrap=bootstrap
            contract.OriginalOpaqueSourceGlobalCallableReferences=originalOpaqueRefCounts[name]
            contract.OriginalOpaqueSourceCallSites=originalOpaqueCallCounts[name]
            if err:=emit(contract);err!=nil{return nil,err}
        }
        }
    }
    sort.Slice(out,func(i,j int)bool{return out[i].ContractID<out[j].ContractID})
    for i:=1;i<len(out);i++{if out[i-1].ContractID==out[i].ContractID{return fail("unique exact local ownership contracts")}}
    if len(categoryFailures)!=0{sort.Strings(categoryFailures);return out,fmt.Errorf("unproved independent bounded startup ownership categories: %s",strings.Join(categoryFailures,"; "))}
    return out,nil
}

// Join actual entered generated/retained source AST objects to the
// complete physical checked call/reference roster. Original unentered
// source is not counted as an executable observer. Runtime proof still
// requires all actual IR external/direct/interface uses independently.
type typedIROwnedArchivedRunnableActiveOpaqueObservers struct{References,Calls map[string]bool}
func typedIROwnedArchivedRunnableActiveOpaqueTargets(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation)(*typedIROwnedArchivedRunnableActiveOpaqueObservers,error){
    fail:=func(reason string)(*typedIROwnedArchivedRunnableActiveOpaqueObservers,error){return nil,fmt.Errorf("unproved actual active opaque source observer: %s",reason)}
    if source==nil||observed==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.Dynamic.IR.bindings==nil||
        observed.Dynamic.IR.bindings.Graph==nil||source.archiveSource==nil||source.archiveSource.graph==nil||
        source.archiveSource.graph.ownedSource==nil{return fail("actual complete combined source/IR")}
    q:=observed.Dynamic.IR.bindings.Graph;cut:=q.archiveCutObservation
    if cut==nil||cut.combinedStartup!=observed.candidate||cut.retainedStartup==nil{return fail("exact actual combined retained-root graph")}
    report:=source.archiveSource.graph.ownedSource.report
    if report==nil||report.SourceReferences==nil||!report.SourceReferences.Complete||report.SourceCalls==nil||!report.SourceCalls.Complete{
        return fail("complete actual checked source references and calls")
    }
    type key struct{owner,file,pkg,name string;start,end int}
    refs:=map[key]bool{};calls:=map[key]bool{}
    for _,r:=range report.SourceReferences.Sites{
        if r.Package==""||!source.StockPaths[r.Package]{continue}
        k:=key{r.Owner,r.GoFile,r.Package,r.Name,r.Start,r.End};if refs[k]{return fail("duplicate exact opaque checked reference")}
        refs[k]=true
    }
    for _,r:=range report.SourceCalls.Sites{
        if r.Package==""||!source.StockPaths[r.Package]{continue}
        k:=key{r.Owner,r.GoFile,r.Package,r.Name,r.Start,r.End};if calls[k]{return fail("duplicate exact opaque checked call")}
        calls[k]=true
    }
    active:=&typedIROwnedArchivedRunnableActiveOpaqueObservers{References:map[string]bool{},Calls:map[string]bool{}}
    for _,inst:=range q.Instances(){
        if inst==nil{return fail("actual instance")}
        if inst.External||cut.seen[inst.ID]!=""{continue}
        if inst.Package==nil||inst.Package.Info==nil{return fail("actual generated checked source owner")}
        type nodeRow struct{node ast.Node;owner string}
        nodes:=[]nodeRow{}
        if inst.InitOwner{
            if q.Initializer(inst.Package.Type)!=inst.ID{return fail("actual retained initializer owner")}
            for ordinal,root:=range inst.Package.Info.InitOrder{
                keep,e:=cut.checkedProjectedInitializer(inst.Package,ordinal,root);if e!=nil{return nil,e};if !keep{continue}
                row,ok:=cut.retainedStartup.allInitializers[root];if !ok||row.pkg!=inst.Package{return fail("exact retained root pointer")}
                nodes=append(nodes,nodeRow{root.Rhs,row.Request.Owner})
            }
        }else{
            if inst.Decl==nil||inst.Decl.Body==nil||len(inst.Args)!=0{return fail("actual nongeneric generated declaration")}
            span:=source.SpanNode(inst.Decl)
            if span.File==0{return fail("actual physical generated declaration")}
            decl,e:=typedIRDiagnosticDeclarationFor(source,span.File,inst.Decl);if e!=nil{return nil,e}
            nodes=append(nodes,nodeRow{inst.Decl.Body,decl.ID})
        }
        for _,n:=range nodes{
            span:=source.SpanNode(n.node)
            if n.node==nil||n.owner==""||span.File==0||int(span.File)>=len(source.Files){return fail("actual generated/retained physical source scope")}
            file:=source.Files[span.File];if file.AST==nil{return fail("actual physical source AST")}
            parents:=typedIRDiagnosticParents(file.AST);invalid:=""
            match:=func(expr ast.Node,obj types.Object,roster map[key]bool,call bool){
                if obj==nil||obj.Pkg()==nil||!source.StockPaths[obj.Pkg().Path()]{return}
                sp:=source.SpanNode(expr)
                k:=key{n.owner,file.Path,obj.Pkg().Path(),obj.Name(),sp.Start,sp.End}
                if sp.File!=span.File||sp.Start<span.Start||sp.End>span.End||sp.End<=sp.Start||!roster[k]{invalid="different actual opaque source target pointer/physical extent";return}
                if call{active.Calls[k.pkg]=true}else{active.References[k.pkg]=true}
                delete(roster,k)
            }
            ast.Inspect(n.node,func(node ast.Node)bool{
                if node==nil||invalid!=""{return false}
                if _,ok:=node.(*ast.FuncLit);ok{invalid="unmodeled active closure source domain";return false}
                if call,ok:=node.(*ast.CallExpr);ok{
                    obj,_,_,_:=typedIRArchiveDiagnosticCallObject(inst.Package.Info,call.Fun)
                    if fn,ok:=obj.(*types.Func);ok{match(call,fn,calls,true)}
                }
                id,ok:=node.(*ast.Ident);if !ok{return true}
                obj:=inst.Package.Info.Uses[id]
                expr:=typedIRArchiveDiagnosticReferenceExpr(id,inst.Package.Info,parents)
                switch o:=obj.(type){
                case *types.Var:if typedIRArchiveDiagnosticGlobalID(o)!=""{match(expr,o,refs,false)}
                case *types.Func:if !typedIRArchiveDiagnosticReferenceIsCall(expr,id,inst.Package.Info,parents){match(expr,o,refs,false)}
                }
                return true
            })
            if invalid!=""{return fail(invalid)}
            // Any physically reported opaque observer inside this
            // actually entered checked source extent must be consumed.
            for k:=range refs{if k.owner==n.owner&&k.file==file.Path&&k.start>=span.Start&&k.end<=span.End{return fail("unjoined active physical opaque reference")}}
            for k:=range calls{if k.owner==n.owner&&k.file==file.Path&&k.start>=span.Start&&k.end<=span.End{return fail("unjoined active physical opaque call")}}
        }
    }
    return active,nil
}

func typedIROwnedArchivedPrepareRunnableOwnershipProofs(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    raw []byte,handInputs *typedIROwnedArchiveRunnableInputs)(map[string]*typedIROwnedArchivedRunnableHandStartupEffectProof,
    map[string]*typedIROwnedArchivedRunnableRuntimeStartupEffectProof,error){
    hand:=map[string]*typedIROwnedArchivedRunnableHandStartupEffectProof{}
    runtime:=map[string]*typedIROwnedArchivedRunnableRuntimeStartupEffectProof{}
    if handInputs==nil||!bytes.Equal(raw,handInputs.dispositionRaw){return nil,nil,fmt.Errorf("different explicit current startup disposition bytes")}
    spec,err:=typedIRDecodeArchivedRunnableStartupDisposition(raw);if err!=nil{return nil,nil,err}
    candidates,err:=typedIROwnedArchivedRunnableOwnershipCandidatesFor(source,observed,handInputs);if err!=nil{return nil,nil,err}
    if spec.CombinedInputSHA!=observed.InputSHA256||spec.StockSourceSnapshotSHA!=observed.OpaqueSource.RetainedSnapshotSHA{
        return nil,nil,fmt.Errorf("different exact material/opaque source ownership evidence")
    }
    byID:=map[string]typedIROwnedArchivedRunnableOwnershipCandidate{};for _,c:=range candidates{byID[c.ContractID]=c}
    d,c:=observed.Dynamic,observed.candidate;p,b,q:=d.IR.scratch,d.IR.bindings,d.planner
    for _,r:=range spec.OriginalRoots{
        if r.Mode!="explicit_hand_owned_private_source_effect"{continue}
        candidate,ok:=byID[r.ContractID];proof:=candidate.Contract
        if !ok||proof.Root==nil||proof.Root.Source!=r.Source||proof.Root.NativePackageIndex!=r.NativePackageIndex{continue}
        hand[r.ContractID]=&typedIROwnedArchivedRunnableHandStartupEffectProof{source:source,program:p,bindings:b,planner:q,combined:c,
            root:r.Source,contractID:r.ContractID,sealed:true,contract:proof}
    }
    for _,r:=range spec.OpaqueOwners{
        if r.Mode!="explicit_runtime_owned_opaque_startup"{continue}
        candidate,ok:=byID[r.ContractID];proof:=candidate.Contract
        if !ok||proof.Opaque==nil||proof.Opaque.Original.Package!=r.Package||proof.Opaque.Original.NativePackageIndex!=r.NativePackageIndex{continue}
        runtime[r.ContractID]=&typedIROwnedArchivedRunnableRuntimeStartupEffectProof{source:source,program:p,bindings:b,planner:q,combined:c,
            owner:r.Package,nativeIndex:r.NativePackageIndex,contractID:r.ContractID,sealed:true,contract:proof}
    }
    return hand,runtime,nil
}
