package compiler

// A distinct, explicitly requested bounded observer-only runnable
// experiment. This private proof admits only actual entered generated
// caller/retained-root operations, exact hand ABI/state boundaries and
// actual checked canonical operation providers in the SAME complete
// material source/IR registry. It is not the strict original startup
// ownership transaction: no unentered original effect is sealed or
// inferred equivalent; all such source and opaque startup rows are
// explicitly reported NOT EXECUTED. External frozen fixture parity and
// caller-only regeneration are independent required acceptance.
import (
    "encoding/json"
    "fmt"
    "reflect"
    "sort"
)

const typedIROwnedArchivedObserverOnlyPlanStatus="checked_actual_active_observer_closure_experiment_only_not_strict_startup_sealed"
const typedIROwnedArchivedObserverOnlyGeneratedStatus="observer_experiment_actual_generated_original_root_checked_same_registry"
const typedIROwnedArchivedObserverOnlyUnenteredStatus="original_source_startup_NOT_EXECUTED_unentered_no_equivalence"
const typedIROwnedArchivedObserverOnlyOpaqueStatus="original_opaque_startup_NOT_EXECUTED_no_equivalence"
const typedIROwnedArchivedObserverOnlyOpaqueProviderStatus="original_opaque_startup_NOT_EXECUTED_canonical_rust_operations_only_no_equivalence"

type typedIROwnedArchivedObserverOnlyHandSourceReplacement struct{
    Root typedIROwnedArchivedRetainedRootRequest `json:"original_unentered_source_root"`
    GlobalID string `json:"original_unentered_global_id"`
    OriginalHandSourceReferences []typedIRArchiveDiagnosticSourceReference `json:"actual_original_hand_cut_source_references_not_executed"`
    HandOperationDescriptors []typedIROwnedArchiveLibraryOperation `json:"actual_admitted_replacement_operation_abi_and_state_descriptors"`
    Status string `json:"status_no_original_initializer_equivalence"`
}
type typedIROwnedArchivedObserverOnlyPlan struct{
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    combined *typedIROwnedArchivedCombinedStartupCandidate
    observed *typedIROwnedArchivedCombinedObservation
    inputs *typedIROwnedArchiveRunnableInputs
    stock *preparedTypedIRStock
    stockActions []typedIRStockStartupAction
    errorsPlan *typedIROwnedArchivedCombinedErrorPlan
    boolPlan *typedIROwnedStartupBoolIRPlan
    checked bool
    receiptSHA string
    Status string `json:"status"`
    MaterialSHA string `json:"actual_material_sha256"`
    ManifestSHA string `json:"prior_startup_disposition_manifest_sha256_custody_only"`
    ResourceManifestSHA string `json:"exact_resource_manifest_sha256"`
    HandAssetsSHA string `json:"actual_hand_asset_abi_roster_sha256"`
    StartupHandAssetsSHA string `json:"exact_startup_hand_asset_bytes_sha256"`
    OriginalCargoSHA string `json:"exact_original_cargo_sha256"`
    ActualObserverSHA string `json:"actual_combined_direct_observer_receipt_sha256"`
    ProjectedActive *typedIRArchivedProjectedHasActiveCalls `json:"actual_projected_method_active_call_scope,omitempty"`
    ProjectedGetActive *typedIRArchivedProjectedGetActiveCalls `json:"actual_projected_get_method_active_call_scope,omitempty"`
    ProjectedGetAppendActive *typedIRArchivedProjectedGetAppendActiveCalls `json:"actual_projected_get_append_active_call_scope,omitempty"`
    ProjectedPointerAppendActive *typedIRArchivedProjectedPointerAppendActiveCalls `json:"actual_projected_pointer_append_active_call_scope,omitempty"`
    ProjectedRoots *typedIRArchivedProjectedHasRootPlan `json:"actual_projected_original_error_roles,omitempty"`
    CanonicalExternalInstances []IRInstanceID `json:"actual_bound_external_instances"`
    CanonicalActiveStockOperationOwners []string `json:"actual_bound_active_stock_operation_owners"`
    ActualConcreteInterfaceSites int `json:"actual_bound_interface_sites"`
    ActualConditionalPointerInterfaceSites int `json:"actual_conditional_pointer_interface_sites,omitempty"`
    ActualHandOperations int `json:"actual_bound_hand_source_operations"`
    HandSourceObserverReplacements []typedIROwnedArchivedObserverOnlyHandSourceReplacement `json:"original_unentered_hand_source_observer_replacements"`
    OriginalRootCount int `json:"all_original_source_root_count"`
    GeneratedRootCount int `json:"actual_selected_generated_original_root_count"`
    UnenteredRootCount int `json:"original_unentered_source_startup_not_executed_count"`
    OpaqueNotExecutedCount int `json:"original_opaque_startup_not_executed_count"`
    RootRows []typedIROwnedArchivedRunnableRootReceipt `json:"all_original_source_root_dispositions"`
    OpaqueRows []typedIROwnedArchivedRunnableOpaqueReceipt `json:"all_original_opaque_startup_dispositions"`
    ExperimentalRunnableCandidate bool `json:"explicit_observer_only_runnable_experiment"`
    StartupAuthority bool `json:"startup_authority"`
    StrictStartupSealed bool `json:"strict_startup_sealed"`
    UniversalStartupEquivalence bool `json:"universal_original_startup_equivalence"`
    RequiresActualFixtureParity bool `json:"requires_actual_frozen_fixture_external_parity"`
    Scope string `json:"scope"`
}
func typedIROwnedArchivedBindObserverOnly(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    input *typedIROwnedArchiveRunnableInputs)(*typedIROwnedArchivedObserverOnlyPlan,error){
    fail:=func(reason string)(*typedIROwnedArchivedObserverOnlyPlan,error){return nil,fmt.Errorf("unproved explicit observer-only active runtime closure: %s",reason)}
    if source==nil||source.Compiler==nil||observed==nil||observed.Schema!="go2rust-archived-owned-material-startup-observation/v1"||
        observed.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
        len(observed.Failure)!=0||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.candidate==nil||
        observed.SourceEffects==nil||observed.OpaqueSource==nil||observed.Errors==nil||observed.boolPlan==nil||
        observed.Observers==nil||observed.Globals==nil||input==nil||input.spec==nil||!input.observerOnly()||input.combined==nil||input.combined.library==nil||
        observed.InputSHA256!=typedIRManualDigest(input.combined.raw){return fail("actual complete current material source and same explicit hand input")}
    if err:=input.recheck();err!=nil{return nil,err}
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    d,c:=observed.Dynamic,observed.candidate;p,b,q:=d.IR.scratch,d.IR.bindings,d.planner
    if p==nil||b==nil||q==nil||b.Graph==nil||b.Graph.archiveCutObservation==nil||
        typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=q||
        c!=b.Graph.archiveCutObservation.combinedStartup||c.source!=source||c.program!=p||c.bindings!=b||c.planner!=q||
        c.disposition==nil||c.disposition.program!=source||c.disposition.executionReady||c.registration!=nil||
        observed.Errors.source!=source||observed.Errors.program!=p||observed.Errors.bindings!=b||observed.Errors.planner!=q||
        observed.Errors.dependency==nil||observed.Errors.stock==nil||observed.boolPlan.source!=source||
        observed.boolPlan.program!=p||observed.boolPlan.bindings!=b||observed.boolPlan.sourcePlan!=c.startup||q.stock!=nil{
        return fail("same exact actual complete nonemitting combined material registry")
    }
    projected:=c.projected
    var projectedActive *typedIRArchivedProjectedHasActiveCalls
    var projectedGetActive *typedIRArchivedProjectedGetActiveCalls
    var projectedGetAppendActive *typedIRArchivedProjectedGetAppendActiveCalls
    var projectedPointerAppendActive *typedIRArchivedProjectedPointerAppendActiveCalls
    var projectedRoots *typedIRArchivedProjectedHasRootPlan
    handDescriptors:=input.combined.library.byID
    projectedOwner:=""
    if projected!=nil{
        if input.projectedRequest==nil||projected.input!=input.projectedRequest||observed.ProjectedSource!=projected||observed.ProjectedActive==nil||observed.ProjectedRoots==nil||observed.ProjectedRoots.Active!=observed.ProjectedActive{return fail("exact positive projected methods proof and descriptor")}
        projectedActive,projectedRoots=observed.ProjectedActive,observed.ProjectedRoots
        fresh,e:=typedIRArchivedProjectedHasActiveCallsFor(source,p,b,d.ProjectedGuardIR,d.ProjectedFieldIR);if e!=nil{return nil,e};if !reflect.DeepEqual(fresh,projectedActive)||fresh.loadOrigin==nil||fresh.loadOrigin.Pkg()==nil{return fail("same exact current projected call observations")}
        var freshRoots *typedIRArchivedProjectedHasRootPlan
        if projected.Get!=nil{
            get:=projected.Get
            if input.projectedGetRequest!=get.input||observed.ProjectedGetActive==nil||projectedRoots.GetActive!=observed.ProjectedGetActive||!observed.ProjectedGetActive.coexistsWith(projectedActive)||get.LowerCapacity==nil{return fail("same exact actual projected bytes scope, lower capacity source and effective active calls")}
            projectedGetActive=observed.ProjectedGetActive
            if get.GetAppend==nil{
                if input.projectedGetAppendRequest!=nil||input.projectedPointerAppendRequest!=nil||observed.ProjectedGetAppendActive!=nil||observed.ProjectedPointerAppendActive!=nil||projectedRoots.GetAppendActive!=nil||!get.LowerCapacity.matchesActual(source,p,b,d.ProjectedGetChildIR){return fail("same exact old nil-only hand lower capacity profile")}
                again,e:=typedIRArchivedProjectedGetActiveCallsFor(source,p,b,d.ProjectedGetGuardIR,d.ProjectedGetChildIR);if e!=nil{return nil,e};if !reflect.DeepEqual(again,projectedGetActive){return fail("same exact actual projected bytes call observations")}
                freshRoots,e=typedIRArchivedProjectedHasBindRootsWithGet(source,observed,projectedActive,projectedGetActive,input.combined.library,projected.actualEffectiveHand(),projected.missingSpec,projected.closedSpec);if e!=nil{return nil,e}
            }else{
                plan:=get.GetAppend
                if input.projectedGetAppendRequest!=plan.input||observed.ProjectedGetAppendActive==nil||projectedRoots.GetAppendActive!=observed.ProjectedGetAppendActive{return fail("same exact actual generated nil-only GetAppend source observation")}
                projectedGetAppendActive=observed.ProjectedGetAppendActive
                again,e:=typedIRArchivedProjectedGetActiveCallsForGenerated(source,p,b,d.ProjectedGetGuardIR,d.ProjectedGetChildIR,plan);if e!=nil{return nil,e};if !reflect.DeepEqual(again,projectedGetActive){return fail("same exact actual projected bytes generated-lower calls")}
                var actualAppend *typedIRArchivedProjectedGetAppendActiveCalls
                if plan.PointerAppend==nil{
                    if input.projectedPointerAppendRequest!=nil||observed.ProjectedPointerAppendActive!=nil||projectedGetAppendActive.PointerActive!=nil||!get.LowerCapacity.matchesActualGenerated(source,p,b,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan){return fail("same exact original GetAppend and two raw lower capacity observations")}
                    actualAppend,e=typedIRArchivedProjectedGetAppendActiveCallsFor(source,p,b,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan)
                }else{
                    pointer:=plan.PointerAppend
                    if input.projectedPointerAppendRequest!=pointer.input||observed.ProjectedPointerAppendActive==nil||projectedGetAppendActive.PointerActive!=observed.ProjectedPointerAppendActive||c.pointerAppendIR!=d.ProjectedPointerAppendIR||c.pointerAppendActive==nil{return fail("same actual generated original pointer successor and explicit conditional provider observation")}
                    projectedPointerAppendActive=observed.ProjectedPointerAppendActive
                    freshPointer,e2:=typedIRArchivedProjectedPointerAppendActiveCallsFor(source,p,b,d.ProjectedGetAppendIR,d.ProjectedPointerAppendIR,pointer)
                    if e2!=nil{return nil,e2}
                    if !reflect.DeepEqual(freshPointer,projectedPointerAppendActive)||!reflect.DeepEqual(freshPointer,c.pointerAppendActive)||!get.LowerCapacity.matchesActualGeneratedPointer(source,p,b,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan,projectedPointerAppendActive){return fail("same exact original conditional pointer source/IR and generated nil-only capacity scope")}
                    actualAppend,e=typedIRArchivedProjectedGetAppendActiveCallsForGeneratedPointer(source,p,b,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan,projectedPointerAppendActive)
                }
                if e!=nil{return nil,e};if !reflect.DeepEqual(actualAppend,projectedGetAppendActive){return fail("same exact actual generated GetAppend call observations")}
                freshRoots,e=typedIRArchivedProjectedHasBindRootsWithGetAppend(source,observed,projectedActive,projectedGetActive,projectedGetAppendActive,input.combined.library,projected.actualEffectiveHand(),projected.missingSpec,projected.closedSpec);if e!=nil{return nil,e}
            }
        }else{
            if input.projectedGetRequest!=nil||input.projectedGetAppendRequest!=nil||input.projectedPointerAppendRequest!=nil||observed.ProjectedGetActive!=nil||observed.ProjectedGetAppendActive!=nil||observed.ProjectedPointerAppendActive!=nil||projectedRoots.GetActive!=nil||projectedRoots.GetAppendActive!=nil{return fail("unexpected additional projected bytes proof")}
            freshRoots,e=typedIRArchivedProjectedHasBindRoots(source,observed,projectedActive,input.combined.library,projected.effectiveHand,projected.missingSpec,projected.closedSpec);if e!=nil{return nil,e}
        }
        if !reflect.DeepEqual(freshRoots,projectedRoots){return fail("same exact current projected root observations")}
        projectedOwner=fresh.loadOrigin.Pkg().Path();handDescriptors=projected.actualEffectiveHand();if handDescriptors==nil{return fail("actual effective hand descriptor roster")}
    }else if input.projectedRequest!=nil||input.projectedGetRequest!=nil||input.projectedGetAppendRequest!=nil||input.projectedPointerAppendRequest!=nil||observed.ProjectedSource!=nil||observed.ProjectedActive!=nil||observed.ProjectedGetActive!=nil||observed.ProjectedGetAppendActive!=nil||observed.ProjectedPointerAppendActive!=nil||observed.ProjectedRoots!=nil{return fail("unexpected projected methods proof")}
    // Existing strict manifest is read only for exact physical
    // original identity and selected source-row intent, NEVER for
    // hand/runtime contract authority or sealing its requested modes.
    m,err:=typedIRDecodeArchivedRunnableStartupDisposition(input.dispositionRaw);if err!=nil{return nil,err}
    if m.CombinedInputSHA!=observed.InputSHA256||m.StockSourceSnapshotSHA!=observed.OpaqueSource.RetainedSnapshotSHA{
        return fail("actual exact original source root/opaque roster custody")
    }
    current,err:=typedIROwnedArchivedRootEffectsFor(source,d,observed.Errors);if err!=nil{return nil,err}
    if !reflect.DeepEqual(current,observed.SourceEffects){return fail("same actual complete root effects and observers")}
    observers,err:=typedIROwnedArchivedCombinedObserverCensusFor(source,d);if err!=nil{return nil,err}
    if !reflect.DeepEqual(observers,observed.Observers){return fail("same complete actual source and IR observer inventory")}
    global,err:=typedIROwnedArchivedCombinedGlobals(source,d);if err!=nil{return nil,err}
    if global==nil||global.Status!="checked_actual_combined_global_and_original_initializer_store_ir_no_execution_authority"||
        observed.Globals.Status!=global.Status||global.Slots==nil||observed.Globals.Slots==nil||
        len(global.MissingRootSlots)!=0||len(observed.Globals.MissingRootSlots)!=0||!reflect.DeepEqual(global.Stores,observed.Globals.Stores){
        return fail("actual complete original selected global slots and generated stores, no missing active initializer")
    }
    nowBool,err:=typedIROwnedStartupBoolIRFor(source,b,c.startup);if err!=nil{return nil,err}
    if nowBool==nil||!reflect.DeepEqual(nowBool.Receipts,observed.boolPlan.Receipts)||!reflect.DeepEqual(observed.BoolStartup,observed.boolPlan.Receipts){
        return fail("actual checked generated startup Bool source/IR adapter and original store proof")
    }
    if err:=observed.Errors.dependency.revalidateSource();err!=nil{return nil,err}
    pointerInterfaceSites:=0
    if projectedPointerAppendActive!=nil{pointerInterfaceSites=len(d.ProjectedPointerInterfaceSites);if pointerInterfaceSites!=4{return fail("actual all four conditional pointer interface sites")}}else if len(d.ProjectedPointerInterfaceSites)!=0{return fail("unexpected conditional pointer interface sites")}
    if observers.ClosureFrames!=0||observers.DynamicSites!=len(d.Sites)+observed.Errors.InterfaceSites+pointerInterfaceSites||
        len(d.OpaqueErrorInterfaceSites)!=observed.Errors.InterfaceSites{return fail("all entered callable/interface boundaries explicitly bound")}
    if len(observed.Errors.stock.initializationActions())!=0{return fail("unexpected original opaque stock startup action in observer-only experiment")}
    // Exact active external instances only. No original bodyless
    // registration graph target/provider, arbitrary foreign callee,
    // opaque stock global/callable or unbound external call.
    externals:=map[IRInstanceID]bool{}
    for _,row:=range observed.Errors.Calls{if row.Callee==0{return fail("actual canonical stock error operation call instance")};externals[row.Callee]=true}
    for _,row:=range observed.boolPlan.Receipts{if row.Callee==0{return fail("actual exact generated startup Bool provider call instance")};externals[row.Callee]=true}
    if projectedActive!=nil{if projectedActive.Load.Target==0||externals[projectedActive.Load.Target]{return fail("unique actual projected closed field external target")};externals[projectedActive.Load.Target]=true}
    if projectedGetActive!=nil&&(!projectedGetActive.coexistsWith(projectedActive)||projectedGetActive.Load.Target!=projectedActive.Load.Target){return fail("same actual closed field external instance with two independently exact source call sites")}
    ids:=[]IRInstanceID{};activeStock:=map[string]bool{}
    for _,row:=range observers.OpaqueInstances{
        if !externals[row.Instance]||row.Package==""{return fail("unbound actual external operation observer")}
        delete(externals,row.Instance);ids=append(ids,row.Instance)
        if source.StockPaths[row.Package]{
            if row.Package!="errors"&&(projectedActive==nil||row.Instance!=projectedActive.Load.Target||row.Package!=projectedOwner){return fail("unknown active original stock operation owner")}
            activeStock[row.Package]=true
        }
    }
    if len(externals)!=0{return fail("unmatched actual external callable proof")}
    sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    activeOpaque,err:=typedIROwnedArchivedRunnableActiveOpaqueTargets(source,observed);if err!=nil{return nil,err}
    if len(activeOpaque.References)!=0{return fail("unexpected active original opaque global or callable reference")}
    for owner:=range activeOpaque.Calls{if !activeStock[owner]{return fail("unknown active original opaque stock operation")}}
    for owner:=range activeStock{if !activeOpaque.Calls[owner]{return fail("unjoined active checked original stock operation source")}}
    stockOwners:=[]string{};for owner:=range activeStock{stockOwners=append(stockOwners,owner)};sort.Strings(stockOwners)
    cut:=b.Graph.archiveCutObservation
    for index,f:=range p.Functions{
        if f==nil{if index==0{continue};return fail("missing actual active IR frame")}
        if cut.seen[f.Instance]!=""{continue}
        if f.Closure!=0{return fail("unresolved actual closure effect")}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Closure!=0||len(i.SelectCases)!=0||i.Callee!=0&&!typedIROwnedArchivedRunnableBoundMethodCallee(observed,f,block.ID,index,i)&&(projectedActive==nil||!projectedActive.isBoundCall(f,block.ID,index,i))&&(projectedGetActive==nil||!projectedGetActive.isBoundCall(f,block.ID,index,i))&&(projectedGetAppendActive==nil||!projectedGetAppendActive.isBoundCall(f,block.ID,index,i)){
                return fail("unresolved active callable, closure or select effect")
            }
        }}
    }
    // All actual hand-cut operation source identities, checked ABI
    // and state access descriptors, current physical asset bytes and
    // Cargo commitment are the exact prior explicit hand contract.
    library:=input.combined.library
    assets,err:=typedIROwnedArchiveLibraryCaptureAssets(library);if err!=nil{return nil,err}
    if assets==nil||assets.input!=library||len(assets.Rows)==0||len(observed.HandOperations)!=len(handDescriptors)||
        len(observers.HandBodies)!=len(handDescriptors){return fail("complete actual hand cut and asset contracts")}
    handIDs:=map[string]bool{}
    for _,op:=range observed.HandOperations{
        want,ok:=handDescriptors[op.Declaration]
        if !ok||want!=op||handIDs[op.Declaration]||op.Hand==""||op.StateAccess==""||!typedIRManualCanonicalDigest(op.ABISHA256){
            return fail("actual checked hand role, source ABI and state boundary")
        }
        handIDs[op.Declaration]=true
    }
    for _,id:=range observers.HandBodies{if !handIDs[id]{return fail("actual checked hand body descriptor")}}
    actualGlobals:=map[string]typedIROwnedArchivedCombinedGlobalObserver{}
    for _,g:=range observers.Globals{
        if g.Source.ID==""||actualGlobals[g.Source.ID].Source.ID!=""{return fail("unique actual complete original global observer")}
        for _,ref:=range g.HandSource{if ref.Target!=g.Source.ID||!handIDs[ref.Owner]{return fail("unbound actual original hand-source global observer")}}
        actualGlobals[g.Source.ID]=g
    }
    assetRaw,err:=json.Marshal(struct{
        Rows []typedIROwnedArchiveLibraryHandAsset
        Operations []typedIROwnedArchiveLibraryOperation
        Cargo,Lock string
    }{assets.Rows,observed.HandOperations,assets.CargoManifestSHA256,assets.CargoLockSHA256});if err!=nil{return nil,err}
    startupHand:=map[string]string{}
    for name,raw:=range input.startupHand{if name==""||len(raw)==0{return fail("actual exact physical startup hand module")};startupHand[name]=typedIRManualDigest(raw)}
    if len(startupHand)==0{return fail("actual explicit startup hand module bytes")}
    startupRaw,err:=json.Marshal(startupHand);if err!=nil{return nil,err}
    observerRaw,err:=json.Marshal(observers);if err!=nil{return nil,err}
    out:=&typedIROwnedArchivedObserverOnlyPlan{source:source,program:p,bindings:b,planner:q,combined:c,observed:observed,inputs:input,
        stock:observed.Errors.stock,stockActions:[]typedIRStockStartupAction{},errorsPlan:observed.Errors,boolPlan:observed.boolPlan,
        Status:typedIROwnedArchivedObserverOnlyPlanStatus,MaterialSHA:observed.InputSHA256,ManifestSHA:typedIRManualDigest(input.dispositionRaw),
        ResourceManifestSHA:typedIRManualDigest(library.sourceManifest),HandAssetsSHA:typedIRManualDigest(assetRaw),StartupHandAssetsSHA:typedIRManualDigest(startupRaw),
        OriginalCargoSHA:typedIRManualDigest(input.originalCargo),ActualObserverSHA:typedIRManualDigest(observerRaw),CanonicalExternalInstances:ids,ProjectedActive:projectedActive,ProjectedGetActive:projectedGetActive,ProjectedGetAppendActive:projectedGetAppendActive,ProjectedPointerAppendActive:projectedPointerAppendActive,ProjectedRoots:projectedRoots,
        CanonicalActiveStockOperationOwners:stockOwners,ActualConcreteInterfaceSites:observers.DynamicSites-pointerInterfaceSites,ActualConditionalPointerInterfaceSites:pointerInterfaceSites,ActualHandOperations:len(handIDs),
        RootRows:[]typedIROwnedArchivedRunnableRootReceipt{},OpaqueRows:[]typedIROwnedArchivedRunnableOpaqueReceipt{},
        HandSourceObserverReplacements:[]typedIROwnedArchivedObserverOnlyHandSourceReplacement{},
        ExperimentalRunnableCandidate:true,RequiresActualFixtureParity:true,
        Scope:"explicit bounded read-only observer-only runnable experiment: actual selected generated original roots, actual checked hand ABI/state operation replacements and canonical active Rust operation providers only; all unentered original source and all original opaque startup NOT EXECUTED, including prior requested strict hand/runtime contracts themselves not sealed; no universal original Go dependency startup/effect equivalence; independent full frozen original fixture transcript, database immutability and caller-only regeneration required"}
    rootSpecs:=map[typedIROwnedArchivedRunnableRootKey]typedIROwnedArchivedRunnableRootSpec{}
    for _,s:=range m.OriginalRoots{
        k:=typedIROwnedArchivedRunnableKey(s.Source);if k.pkg==""||k.ordinal<0||s.Source.Owner==""||rootSpecs[k].Source.Owner!=""{return fail("unique actual original root identity in custody manifest")}
        rootSpecs[k]=s
    }
    opaqueSpecs:=map[string]typedIROwnedArchivedRunnableOpaqueSpec{}
    for _,s:=range m.OpaqueOwners{if s.Package==""||s.NativePackageIndex<0||opaqueSpecs[s.Package].Package!=""{return fail("unique original opaque owner identity in custody manifest")};opaqueSpecs[s.Package]=s}
    originalRoots:=map[typedIROwnedArchivedRunnableRootKey]typedIROwnedArchivedStartupRootDisposition{}
    for _,r:=range c.disposition.AllOriginalRootRows{
        k:=typedIROwnedArchivedRunnableKey(r.Source);if originalRoots[k].Source.Owner!=""{return fail("unique actual complete original root identity")};originalRoots[k]=r
    }
    stores:=map[string]typedIROwnedArchivedRetainedStartupStore{}
    for _,r:=range global.Stores{if r.Global==""||stores[r.Global].Global!=""{return fail("unique actual selected original initializer store")};stores[r.Global]=r}
    usedStores:=map[string]bool{}
    for _,effect:=range current.AllRoots{
        k:=typedIROwnedArchivedRunnableKey(effect.Source);spec,ok:=rootSpecs[k];original,found:=originalRoots[k]
        if !ok||!found||spec.Source!=effect.Source||spec.NativePackageIndex!=effect.NativePackageIndex||
            original.Source!=effect.Source||original.NativePackageIndex!=effect.NativePackageIndex||
            effect.Selected!=original.SelectedForObservation{return fail("complete exact original source root identity and actual selection")}
        delete(rootSpecs,k);delete(originalRoots,k)
        row:=typedIROwnedArchivedRunnableRootReceipt{Spec:spec,Effect:effect,Status:typedIROwnedArchivedObserverOnlyUnenteredStatus}
        if effect.Selected{
            if spec.Mode!="generated_original_root"||spec.ContractID!=""||original.root.pkg==nil||original.root.pkg.Type==nil{return fail("actual selected generated original root intent and source pointer")}
            switch spec.Source.Kind{
            case "variable_initializer":
                if original.root.initializer==nil{return fail("actual selected original initializer source pointer")}
                for _,v:=range original.root.initializer.Lhs{
                    if v==nil{return fail("actual selected source initializer LHS")}
                    if v.Name()=="_"{continue}
                    id:=typedIRArchiveDiagnosticGlobalID(v);store,ok:=stores[id]
                    if !ok||usedStores[id]||store.Owner!=spec.Source.Owner||store.Ordinal!=spec.Source.Ordinal{return fail("actual generated selected original source global initializer store missing")}
                    usedStores[id]=true;row.GeneratedStores=append(row.GeneratedStores,store)
                }
                inst:=b.Graph.Initializer(original.root.pkg.Type);frame:=p.Function(b.functions[inst])
                if inst==0||frame==nil||frame.Instance!=inst||!frame.InitOwner{return fail("actual selected original synthetic initializer frame missing")}
            case "explicit_init_function":
                for _,inst:=range b.Graph.Instances(){
                    if inst!=nil&&inst.Origin==original.root.explicit&&inst.Package==original.root.pkg&&!inst.External{
                        if row.GeneratedInitFrame!=0{return fail("unique actual original explicit init frame")}
                        frame:=p.Function(b.functions[inst.ID]);if frame!=nil&&frame.Instance==inst.ID{row.GeneratedInitFrame=inst.ID}
                    }
                }
                if row.GeneratedInitFrame==0{return fail("actual selected original explicit init frame missing")}
            default:return fail("unknown actual selected original root kind")
            }
            if original.StartupBodylessSourceID!=""{
                matches:=0
                for _,r:=range observed.boolPlan.Receipts{
                    if r.Source.Source.BodylessID==original.StartupBodylessSourceID&&r.Source.Source.RootOwner==spec.Source.Owner&&
                        r.Source.Source.RootOrdinal==spec.Source.Ordinal{matches++}
                }
                if matches!=1{return fail("actual generated original startup bodyless Bool provider/store proof")}
            }
            row.Status=typedIROwnedArchivedObserverOnlyGeneratedStatus;out.GeneratedRootCount++
        }else{
            if spec.Mode=="generated_original_root"{return fail("custody manifest selected root absent in actual generated graph")}
            for _,g:=range effect.ObserverJoin{
                actual,ok:=actualGlobals[g.GlobalID]
                if !ok||g.ActualSource!=0||g.ActualIR!=0||len(actual.ActualSource)!=0||len(actual.ActualIR)!=0||
                    g.HandSource!=len(actual.HandSource)||g.OutsideSource!=len(actual.OutsideSource)||actual.InitializerOwner!=spec.Source.Owner{
                    return fail("unentered original source root has active or unjoined generated/retained/hand global observer")
                }
                if len(actual.HandSource)==0{continue}
                replacement:=typedIROwnedArchivedObserverOnlyHandSourceReplacement{Root:spec.Source,GlobalID:g.GlobalID,
                    OriginalHandSourceReferences:append([]typedIRArchiveDiagnosticSourceReference(nil),actual.HandSource...),
                    Status:"original_hand_source_observer_not_executed_explicit_replacement_function_and_state_boundary_only_no_original_initializer_equivalence"}
                seen:=map[string]bool{}
                for _,ref:=range actual.HandSource{
                    op,ok:=handDescriptors[ref.Owner]
                    if !ok||!handIDs[ref.Owner]||ref.Target!=g.GlobalID||op.Declaration!=ref.Owner||op.Hand==""||op.StateAccess==""||
                        !typedIRManualCanonicalDigest(op.ABISHA256){return fail("unbound original unentered hand source observer operation boundary")}
                    if !seen[ref.Owner]{seen[ref.Owner]=true;replacement.HandOperationDescriptors=append(replacement.HandOperationDescriptors,op)}
                }
                sort.Slice(replacement.HandOperationDescriptors,func(i,j int)bool{return replacement.HandOperationDescriptors[i].Declaration<replacement.HandOperationDescriptors[j].Declaration})
                out.HandSourceObserverReplacements=append(out.HandSourceObserverReplacements,replacement)
            }
            // The original strict requested contract IDs remain visible
            // as historical custody only; no proof is attached and no
            // original unentered source effect is executed or owned
            // by implication.
            out.UnenteredRootCount++
        }
        out.RootRows=append(out.RootRows,row)
    }
    if len(rootSpecs)!=0||len(originalRoots)!=0||len(usedStores)!=len(stores)||out.GeneratedRootCount==0||
        out.GeneratedRootCount+out.UnenteredRootCount!=len(out.RootRows){return fail("complete actual selected source store and unentered original root accounting")}
    out.OriginalRootCount=len(out.RootRows)
    originalOpaque:=map[string]typedIROwnedArchivedStartupOpaqueDisposition{}
    for _,r:=range c.disposition.OpaqueOwners{if originalOpaque[r.Package].Package!=""{return fail("unique actual original opaque startup owner")};originalOpaque[r.Package]=r}
    for _,local:=range observed.OpaqueSource.Rows{
        name:=local.Original.Package;spec,ok:=opaqueSpecs[name];original,found:=originalOpaque[name]
        if !ok||!found||spec.NativePackageIndex!=local.Original.NativePackageIndex||!reflect.DeepEqual(original,local.Original)||
            !local.PhysicalSourceAuthenticated{return fail("complete actual original opaque source/native owner identity")}
        delete(opaqueSpecs,name);delete(originalOpaque,name)
        status:=typedIROwnedArchivedObserverOnlyOpaqueStatus
        if activeStock[name]{status=typedIROwnedArchivedObserverOnlyOpaqueProviderStatus}
        out.OpaqueRows=append(out.OpaqueRows,typedIROwnedArchivedRunnableOpaqueReceipt{Spec:spec,LocalSource:local,Status:status})
    }
    if len(opaqueSpecs)!=0||len(originalOpaque)!=0{return fail("all original opaque startup owners explicitly NOT EXECUTED")}
    out.OpaqueNotExecutedCount=len(out.OpaqueRows)
    sort.Slice(out.RootRows,func(i,j int)bool{
        a,b:=out.RootRows[i].Spec,out.RootRows[j].Spec
        if a.NativePackageIndex!=b.NativePackageIndex{return a.NativePackageIndex<b.NativePackageIndex}
        if a.Source.Kind!=b.Source.Kind{return a.Source.Kind=="variable_initializer"}
        return a.Source.Ordinal<b.Source.Ordinal
    })
    sort.Slice(out.OpaqueRows,func(i,j int)bool{return out.OpaqueRows[i].Spec.NativePackageIndex<out.OpaqueRows[j].Spec.NativePackageIndex})
    sort.Slice(out.HandSourceObserverReplacements,func(i,j int)bool{a,b:=out.HandSourceObserverReplacements[i],out.HandSourceObserverReplacements[j];return a.GlobalID<b.GlobalID})
    raw,err:=json.Marshal(out);if err!=nil{return nil,err}
    out.receiptSHA=typedIRManualDigest(raw);out.checked=true
    return out,nil
}
func (plan *typedIROwnedArchivedObserverOnlyPlan)matchesActual(source,p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    combined *typedIROwnedArchivedCombinedStartupCandidate)bool{
    return plan!=nil&&plan.checked&&plan.source==source&&plan.program==p&&plan.bindings==b&&plan.planner==q&&plan.combined==combined&&
        plan.observed!=nil&&plan.observed.candidate==combined&&plan.inputs!=nil&&plan.inputs.observerOnly()&&plan.inputs.combined!=nil&&
        plan.MaterialSHA==typedIRManualDigest(plan.inputs.combined.raw)&&plan.ManifestSHA==typedIRManualDigest(plan.inputs.dispositionRaw)&&
        plan.stock!=nil&&len(plan.stockActions)==0&&plan.errorsPlan!=nil&&plan.errorsPlan.stock==plan.stock&&plan.errorsPlan==plan.observed.Errors&&
        plan.boolPlan!=nil&&plan.boolPlan==plan.observed.boolPlan&&q!=nil&&(q.stock==nil||q.stock==plan.stock)&&
        plan.ExperimentalRunnableCandidate&&plan.RequiresActualFixtureParity&&!plan.StartupAuthority&&!plan.StrictStartupSealed&&!plan.UniversalStartupEquivalence&&
        plan.Status==typedIROwnedArchivedObserverOnlyPlanStatus&&typedIRManualCanonicalDigest(plan.receiptSHA)
}
func (plan *typedIROwnedArchivedObserverOnlyPlan)preparedProvidersForActual(source,p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    combined *typedIROwnedArchivedCombinedStartupCandidate,errorsPlan *typedIROwnedArchivedCombinedErrorPlan)(*preparedTypedIRStock,error){
    if !plan.matchesActual(source,p,b,q,combined)||errorsPlan!=plan.errorsPlan||len(plan.stock.initializationActions())!=0{
        return nil,fmt.Errorf("different actual active-only experiment provider transaction")
    }
    raw,e:=json.Marshal(plan);if e!=nil||typedIRManualDigest(raw)!=plan.receiptSHA{return nil,fmt.Errorf("different actual active-only experiment original row accounting receipt")}
    if e=plan.inputs.recheck();e!=nil{return nil,e}
    if e=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
    if e=errorsPlan.dependency.revalidateSource();e!=nil{return nil,e}
    return plan.stock,nil
}
