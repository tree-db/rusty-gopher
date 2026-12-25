package compiler

// Explicit bounded read-only observer startup disposition transaction.
// All original source roots and opaque native startup owners are
// enumerated. A current diagnostic/source candidate alone cannot seal
// this plan. Unknown effects or absent hand/runtime proof refuse the
// executable profile with exact per-row reasons.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "reflect"
    "sort"
)

const typedIROwnedArchivedRunnableStartupSchema="go2rust-archived-original-startup-dispositions/v1"
const typedIROwnedArchivedRunnableStartupSchemaV2="go2rust-archived-original-startup-dispositions/v2"
const typedIROwnedArchivedRunnableStartupPolicy="bounded-readonly-observer-explicit-original-startup-ownership/v1"

type typedIROwnedArchivedRunnableRootSpec struct {
    Source typedIROwnedArchivedRetainedRootRequest `json:"source"`
    NativePackageIndex int `json:"native_package_index"`
    Mode string `json:"mode"`
    ContractID string `json:"contract_id,omitempty"`
}
type typedIROwnedArchivedRunnableOpaqueSpec struct {
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    Mode string `json:"mode"`
    ContractID string `json:"contract_id,omitempty"`
}
type typedIROwnedArchivedRunnableStartupManifest struct {
    Schema string `json:"schema"`
    Policy string `json:"policy"`
    CombinedInputSHA string `json:"combined_input_sha256"`
    StockSourceSnapshotSHA string `json:"stock_source_snapshot_sha256"`
    OriginalRoots []typedIROwnedArchivedRunnableRootSpec `json:"original_root_dispositions"`
    OpaqueOwners []typedIROwnedArchivedRunnableOpaqueSpec `json:"opaque_owner_dispositions"`
    LanguageRuntimeProfile *typedIROwnedArchivedLanguageRuntimeProfileSpec `json:"language_runtime_bootstrap_profile,omitempty"`
}
type typedIROwnedArchivedRunnableRootReceipt struct {
    Spec typedIROwnedArchivedRunnableRootSpec `json:"source_disposition"`
    Effect typedIROwnedArchivedRootEffectCandidate `json:"actual_root_effect_observers"`
    GeneratedStores []typedIROwnedArchivedRetainedStartupStore `json:"generated_original_initializer_stores,omitempty"`
    GeneratedInitFrame IRInstanceID `json:"generated_explicit_init_frame,omitempty"`
    OwnershipContract *typedIROwnedArchivedRunnableOwnershipContract `json:"checked_explicit_ownership_contract,omitempty"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
}
type typedIROwnedArchivedRunnableOpaqueReceipt struct {
    Spec typedIROwnedArchivedRunnableOpaqueSpec `json:"opaque_owner_disposition"`
    LocalSource typedIROwnedArchivedStockLocalSourceReceipt `json:"actual_local_source_evidence"`
    OwnershipContract *typedIROwnedArchivedRunnableOwnershipContract `json:"checked_explicit_ownership_contract,omitempty"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
}
// A manifest cannot make these independent proof objects. A later exact
// hand/runtime effect transaction must construct and seal its proof from
// the actual final combined source/IR/observer/asset registry. No such
// constructor is supplied by the source-only candidate path.
type typedIROwnedArchivedRunnableHandStartupEffectProof struct {
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    combined *typedIROwnedArchivedCombinedStartupCandidate
    root typedIROwnedArchivedRetainedRootRequest
    contractID string
    sealed bool
    contract typedIROwnedArchivedRunnableOwnershipContract
}
type typedIROwnedArchivedRunnableRuntimeStartupEffectProof struct {
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    combined *typedIROwnedArchivedCombinedStartupCandidate
    owner string
    nativeIndex int
    contractID string
    sealed bool
    contract typedIROwnedArchivedRunnableOwnershipContract
}
type typedIROwnedArchivedRunnableStartupDispositionPlan struct {
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    combined *typedIROwnedArchivedCombinedStartupCandidate
    stock *preparedTypedIRStock
    stockActions []typedIRStockStartupAction
    errorsPlan *typedIROwnedArchivedCombinedErrorPlan
    boolPlan *typedIROwnedStartupBoolIRPlan
    sealed bool
    Status string `json:"status"`
    ManifestSHA string `json:"manifest_sha256"`
    RootRows []typedIROwnedArchivedRunnableRootReceipt `json:"all_original_source_root_dispositions"`
    OpaqueRows []typedIROwnedArchivedRunnableOpaqueReceipt `json:"all_original_opaque_startup_dispositions"`
    Refusals []string `json:"unresolved_original_startup_effects"`
}
func typedIRDecodeArchivedRunnableStartupDisposition(raw []byte)(*typedIROwnedArchivedRunnableStartupManifest,error){
    fail:=func()(*typedIROwnedArchivedRunnableStartupManifest,error){return nil,fmt.Errorf("invalid explicit bounded observer startup disposition manifest")}
    if len(raw)==0||len(raw)>4<<20{return fail()}
    decoder:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(decoder);err!=nil{return nil,err}
    if _,err:=decoder.Token();err!=io.EOF{return fail()}
    closed:=func(raw json.RawMessage,keys ...string)(map[string]json.RawMessage,error){
        fields,e:=typedIRDependencyCapsuleKeys(raw,keys...);if e!=nil{return nil,e}
        for k,v:=range fields{if string(bytes.TrimSpace(v))=="null"{return nil,fmt.Errorf("null explicit startup ownership field: %s",k)}}
        return fields,nil
    }
    var envelope struct{Schema string `json:"schema"`}
    if err:=json.Unmarshal(raw,&envelope);err!=nil{return fail()}
    keys:=[]string{"schema","policy","combined_input_sha256","stock_source_snapshot_sha256","original_root_dispositions","opaque_owner_dispositions"}
    if envelope.Schema==typedIROwnedArchivedRunnableStartupSchemaV2{keys=append(keys,"language_runtime_bootstrap_profile")}
    fields,err:=closed(raw,keys...);if err!=nil{return nil,err}
    if envelope.Schema==typedIROwnedArchivedRunnableStartupSchemaV2{
        if _,e:=closed(fields["language_runtime_bootstrap_profile"],"schema","native_reference_result_file","native_reference_result_sha256",
            "native_reference_process_receipt_file","native_reference_process_receipt_sha256","rust_process_environment_policy");e!=nil{return nil,e}
    }
    var roots,opaque []json.RawMessage
    if err=json.Unmarshal(fields["original_root_dispositions"],&roots);err!=nil||len(roots)==0||len(roots)>4096{return fail()}
    if err=json.Unmarshal(fields["opaque_owner_dispositions"],&opaque);err!=nil||opaque==nil||len(opaque)>512{return fail()}
    for _,raw:=range roots{
        var mode struct{Mode string `json:"mode"`};if err=json.Unmarshal(raw,&mode);err!=nil{return fail()}
        keys:=[]string{"source","native_package_index","mode"}
        switch mode.Mode{
        case "generated_original_root","unresolved_retained_refuse":
        case "explicit_hand_owned_private_source_effect":keys=append(keys,"contract_id")
        default:return fail()
        }
        row,e:=closed(raw,keys...);if e!=nil{return nil,e}
        if _,e=closed(row["source"],"package","kind","ordinal","owner","go_file","go_sha256","root_sha256");e!=nil{return nil,e}
    }
    for _,raw:=range opaque{
        var mode struct{Mode string `json:"mode"`};if err=json.Unmarshal(raw,&mode);err!=nil{return fail()}
        keys:=[]string{"package","native_package_index","mode"}
        switch mode.Mode{
        case "checked_selected_source_no_local_startup_action","checked_builtin_pseudo_no_native_startup_action","checked_selected_source_no_local_startup_action_compile_only_directives","unresolved_retained_refuse":
        case "exact_prepared_stock_startup_action","explicit_runtime_owned_opaque_startup":keys=append(keys,"contract_id")
        default:return fail()
        }
        if _,e:=closed(raw,keys...);e!=nil{return nil,e}
    }
    var out typedIROwnedArchivedRunnableStartupManifest
    d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err=d.Decode(&out);err!=nil{return nil,err}
    if !(out.Schema==typedIROwnedArchivedRunnableStartupSchema&&out.LanguageRuntimeProfile==nil||
        out.Schema==typedIROwnedArchivedRunnableStartupSchemaV2&&out.LanguageRuntimeProfile!=nil)||out.Policy!=typedIROwnedArchivedRunnableStartupPolicy||
        !typedIRManualCanonicalDigest(out.CombinedInputSHA)||!typedIRManualCanonicalDigest(out.StockSourceSnapshotSHA){return fail()}
    return &out,nil
}

type typedIROwnedArchivedRunnableRootKey struct{pkg,kind string;ordinal int}
func typedIROwnedArchivedRunnableKey(r typedIROwnedArchivedRetainedRootRequest)typedIROwnedArchivedRunnableRootKey{
    return typedIROwnedArchivedRunnableRootKey{r.Package,r.Kind,r.Ordinal}
}

func typedIROwnedArchivedBindRunnableStartupDisposition(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    effects *typedIROwnedArchivedRootEffectCandidates,opaque *typedIROwnedArchivedStockLocalSourceCensus,
    errorsPlan *typedIROwnedArchivedCombinedErrorPlan,boolPlan *typedIROwnedStartupBoolIRPlan,
    raw []byte,manifestSHA string,stockSnapshotRaw []byte,stockSnapshotSHA string,
    handProofs map[string]*typedIROwnedArchivedRunnableHandStartupEffectProof,
    runtimeProofs map[string]*typedIROwnedArchivedRunnableRuntimeStartupEffectProof)(*typedIROwnedArchivedRunnableStartupDispositionPlan,error){
    fail:=func(reason string)(*typedIROwnedArchivedRunnableStartupDispositionPlan,error){return nil,fmt.Errorf("unproved explicit bounded observer startup transaction: %s",reason)}
    if source==nil||observed==nil||observed.Schema!="go2rust-archived-owned-material-startup-observation/v1"||observed.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
        len(observed.Failure)!=0||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.candidate==nil||
        observed.Errors!=errorsPlan||errorsPlan==nil||observed.boolPlan!=boolPlan||boolPlan==nil||effects==nil||opaque==nil||observed.SourceEffects!=effects||observed.OpaqueSource!=opaque||
        !typedIRManualCanonicalDigest(manifestSHA)||typedIRManualDigest(raw)!=manifestSHA{return fail("actual complete same combined source/IR/resource effect evidence")}
    dynamic:=observed.Dynamic;p,b,q:=dynamic.IR.scratch,dynamic.IR.bindings,dynamic.planner;combined:=observed.candidate
    if p==nil||b==nil||q==nil||typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=q||
        combined!=b.Graph.archiveCutObservation.combinedStartup||combined.source!=source||combined.program!=p||combined.bindings!=b||
        combined.planner!=q||combined.disposition==nil||combined.disposition.program!=source||
        errorsPlan.source!=source||errorsPlan.program!=p||errorsPlan.bindings!=b||errorsPlan.planner!=q||errorsPlan.stock==nil||
        boolPlan.source!=source||boolPlan.program!=p||boolPlan.bindings!=b||boolPlan.sourcePlan!=combined.startup||
        q.stock!=nil{return fail("distinct same actual provisional source and generated registry")}
    m,err:=typedIRDecodeArchivedRunnableStartupDisposition(raw);if err!=nil{return nil,err}
    if m.CombinedInputSHA!=observed.InputSHA256||m.StockSourceSnapshotSHA!=stockSnapshotSHA{return fail("exact current material input and retained opaque source metadata")}
    if err=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    // Independently revalidate current source/effects/stores; report
    // copies supplied by a caller cannot create ownership.
    actualEffects,err:=typedIROwnedArchivedRootEffectsFor(source,dynamic,errorsPlan);if err!=nil{return nil,err}
    if !reflect.DeepEqual(actualEffects,effects){return fail("same actual complete root effect/observer census")}
    actualOpaque,err:=typedIROwnedArchivedStockLocalSourceCensusFor(source,dynamic,stockSnapshotRaw,stockSnapshotSHA,errorsPlan);if err!=nil{return nil,err}
    if !reflect.DeepEqual(actualOpaque,opaque){return fail("same exact checked opaque startup source census")}
    global,err:=typedIROwnedArchivedCombinedGlobals(source,dynamic);if err!=nil{return nil,err}
    if global==nil||global.Status!="checked_actual_combined_global_and_original_initializer_store_ir_no_execution_authority"||
        len(global.MissingRootSlots)!=0{return fail("actual generated global initializer store census")}
    nowBool,err:=typedIROwnedStartupBoolIRFor(source,b,combined.startup);if err!=nil{return nil,err}
    if nowBool==nil||!reflect.DeepEqual(nowBool.Receipts,boolPlan.Receipts)||!reflect.DeepEqual(observed.BoolStartup,boolPlan.Receipts){return fail("actual generated startup bool source/IR adapter/store proof")}
    out:=&typedIROwnedArchivedRunnableStartupDispositionPlan{source:source,program:p,bindings:b,planner:q,combined:combined,
        stock:errorsPlan.stock,stockActions:append([]typedIRStockStartupAction(nil),errorsPlan.stock.initializationActions()...),
        errorsPlan:errorsPlan,boolPlan:boolPlan,Status:"refused_unresolved_original_startup_ownership",ManifestSHA:manifestSHA,
        RootRows:[]typedIROwnedArchivedRunnableRootReceipt{},OpaqueRows:[]typedIROwnedArchivedRunnableOpaqueReceipt{},Refusals:[]string{}}
    rootSpecs:=map[typedIROwnedArchivedRunnableRootKey]typedIROwnedArchivedRunnableRootSpec{}
    opaqueSpecs:=map[string]typedIROwnedArchivedRunnableOpaqueSpec{}
    for _,s:=range m.OriginalRoots{
        k:=typedIROwnedArchivedRunnableKey(s.Source);if k.pkg==""||k.ordinal<0||rootSpecs[k].Source.Owner!=""{return fail("unique explicit original root disposition")}
        rootSpecs[k]=s
    }
    for _,s:=range m.OpaqueOwners{if s.Package==""||s.NativePackageIndex<0||opaqueSpecs[s.Package].Package!=""{return fail("unique explicit opaque startup disposition")};opaqueSpecs[s.Package]=s}
    originalRoots:=map[typedIROwnedArchivedRunnableRootKey]typedIROwnedArchivedStartupRootDisposition{}
    for _,row:=range combined.disposition.AllOriginalRootRows{originalRoots[typedIROwnedArchivedRunnableKey(row.Source)]=row}
    stores:=map[string]typedIROwnedArchivedRetainedStartupStore{}
    for _,r:=range global.Stores{if stores[r.Global].Global!=""{return fail("unique actual selected original initializer global store")};stores[r.Global]=r}
    seenHand:=map[string]bool{};seenRuntime:=map[string]bool{}
    for _,effect:=range actualEffects.AllRoots{
        k:=typedIROwnedArchivedRunnableKey(effect.Source);spec,ok:=rootSpecs[k];original:=originalRoots[k]
        if !ok||spec.Source!=effect.Source||spec.NativePackageIndex!=effect.NativePackageIndex||original.Source!=effect.Source{return fail("complete physical original root disposition roster")}
        delete(rootSpecs,k)
        row:=typedIROwnedArchivedRunnableRootReceipt{Spec:spec,Effect:effect,Status:"unresolved_original_root"}
        switch spec.Mode{
        case "generated_original_root":
            if !effect.Selected||!original.SelectedForObservation{row.Failure="actual original root not selected in final combined source/IR";break}
            switch spec.Source.Kind{
            case "variable_initializer":
                for _,v:=range original.root.initializer.Lhs{
                    if v.Name()=="_"{continue}
                    id:=typedIRArchiveDiagnosticGlobalID(v);store,ok:=stores[id]
                    if !ok||store.Owner!=spec.Source.Owner||store.Ordinal!=spec.Source.Ordinal{row.Failure="actual generated source global initializer store missing";break}
                    row.GeneratedStores=append(row.GeneratedStores,store)
                }
                if row.Failure!=""{break}
                // Even blank-only RHS must have its actual selected
                // synthetic initializer frame; no fabricated effect.
                inst:=b.Graph.Initializer(original.root.pkg.Type)
                frame:=p.Function(b.functions[inst])
                if inst==0||frame==nil||frame.Instance!=inst||!frame.InitOwner{row.Failure="actual original synthetic initializer owner missing"}
            case "explicit_init_function":
                for _,inst:=range b.Graph.Instances(){
                    if inst!=nil&&inst.Origin==original.root.explicit&&inst.Package==original.root.pkg&&!inst.External{
                        if row.GeneratedInitFrame!=0{return fail("unique actual explicit init frame")}
                        frame:=p.Function(b.functions[inst.ID]);if frame!=nil&&frame.Instance==inst.ID{row.GeneratedInitFrame=inst.ID}
                    }
                }
                if row.GeneratedInitFrame==0{row.Failure="actual selected explicit original init frame missing"}
            default:row.Failure="different actual generated root kind"
            }
            if row.Failure==""&&original.StartupBodylessSourceID!=""{
                matches:=0
                for _,r:=range boolPlan.Receipts{if r.Source.Source.BodylessID==original.StartupBodylessSourceID&&r.Source.Source.RootOwner==spec.Source.Owner&&
                    r.Source.Source.RootOrdinal==spec.Source.Ordinal{matches++}}
                if matches!=1{row.Failure="actual generated explicit bodyless startup adapter proof missing"}
            }
            if row.Failure==""{row.Status="actual_generated_original_root_checked_same_registry"}
        case "explicit_hand_owned_private_source_effect":
            proof:=handProofs[spec.ContractID]
            if effect.Selected||spec.ContractID==""||proof==nil||!proof.sealed||proof.source!=source||proof.program!=p||
                proof.bindings!=b||proof.planner!=q||proof.combined!=combined||proof.root!=spec.Source||proof.contractID!=spec.ContractID||
                effect.SourceEffect=="unresolved_original_source_effect"&&proof.contract.Mode!="hand-private-source-construction-replaced-dependency/v1"&&
                proof.contract.Mode!="hand-private-opaque-callable-registration-replaced-dependency/v1"&&
                proof.contract.Mode!="hand-unentered-exported-dependency-local-source-construction/v1"&&
                proof.contract.Mode!="hand-discarded-interface-assertion-source/v1"&&proof.contract.Mode!="hand-unentered-finite-bitset-source-construction/v1"&&
                proof.contract.Mode!="hand-unentered-finite-local-array-iife/v1"&&proof.contract.Mode!="hand-unentered-local-endian-profile-state/v1"&&
                proof.contract.Mode!="hand-unentered-deferred-closure-factory/v1"&&proof.contract.Mode!="hand-unentered-closed-env-default-state/v1"||seenHand[spec.ContractID]{row.Failure="missing exact independently sealed hand source/effect/observer ownership proof";break}
            for _,g:=range effect.ObserverJoin{
                if g.ActualSource!=0||g.ActualIR!=0||
                    g.Exported&&proof.contract.Mode!="hand-unentered-exported-dependency-local-source-construction/v1"&&proof.contract.Mode!="hand-unentered-finite-bitset-source-construction/v1"&&
                    proof.contract.Mode!="hand-unentered-finite-local-array-iife/v1"&&proof.contract.Mode!="hand-unentered-local-endian-profile-state/v1"&&
                    proof.contract.Mode!="hand-unentered-deferred-closure-factory/v1"&&proof.contract.Mode!="hand-unentered-closed-env-default-state/v1"||
                    proof.contract.Mode=="hand-private-finite-value/v1"&&g.NonReadSourceUses!=0{
                    row.Failure="original hand-owned private effect has generated/exported or unproved mutable/address observer";break
                }
            }
            if row.Failure==""{
                id,e:=typedIROwnedArchivedRunnableContractID(proof.contract)
                if e!=nil||id!=spec.ContractID||proof.contract.Root==nil||!reflect.DeepEqual(*proof.contract.Root,effect)||proof.contract.MaterialSHA!=observed.InputSHA256||
                    proof.contract.Mode=="hand-private-source-construction-replaced-dependency/v1"&&(proof.contract.PrivateConstruction==nil||proof.contract.PrivateConstruction.Root!=spec.Source)||
                    proof.contract.Mode=="hand-private-opaque-callable-registration-replaced-dependency/v1"&&(proof.contract.PrivateRegistration==nil||proof.contract.PrivateRegistration.Root!=spec.Source)||
                    proof.contract.Mode=="hand-unentered-exported-dependency-local-source-construction/v1"&&(proof.contract.PrivateConstruction==nil||proof.contract.PrivateConstruction.Root!=spec.Source)||
                    proof.contract.Mode=="hand-discarded-interface-assertion-source/v1"&&(proof.contract.BlankAssertion==nil||proof.contract.BlankAssertion.Root!=spec.Source||len(effect.ObserverJoin)!=0)||
                    proof.contract.Mode=="hand-unentered-finite-bitset-source-construction/v1"&&(proof.contract.FreshBitset==nil||proof.contract.FreshBitset.Root!=spec.Source)||
                    proof.contract.Mode=="hand-unentered-finite-local-array-iife/v1"&&(proof.contract.FiniteArrayIIFE==nil||proof.contract.FiniteArrayIIFE.Root!=spec.Source)||
                    proof.contract.Mode=="hand-unentered-local-endian-profile-state/v1"&&(proof.contract.LocalEndianProbe==nil||proof.contract.LocalEndianProbe.Root!=spec.Source)||
                    proof.contract.Mode=="hand-unentered-deferred-closure-factory/v1"&&(proof.contract.ClosureFactory==nil||proof.contract.ClosureFactory.Root!=spec.Source)||
                    proof.contract.Mode=="hand-unentered-closed-env-default-state/v1"&&(proof.contract.ClosedEnvDefault==nil||proof.contract.ClosedEnvDefault.Root!=spec.Source||!proof.contract.ClosedEnvDefault.RequiresAllPriorStartupEffectsSealed){
                    row.Failure="different exact checked hand source ownership contract"
                }else{seenHand[spec.ContractID]=true;row.Status="actual_explicit_sealed_hand_owned_private_effect";row.OwnershipContract=&proof.contract}
            }
        default:row.Failure="original source startup effect unresolved and retained"
        }
        if row.Failure!=""{out.Refusals=append(out.Refusals,fmt.Sprintf("%s:%s:%d: %s",spec.Source.Package,spec.Source.Kind,spec.Source.Ordinal,row.Failure))}
        out.RootRows=append(out.RootRows,row)
    }
    if len(rootSpecs)!=0{return fail("unmatched explicit original source roots")}
    // Actual prepared stock actions remain pointer-identical to the
    // current provider plan; a missing action is never a no-op claim.
    actions:=map[string]typedIRStockStartupAction{}
    for _,action:=range out.stockActions{
        owner,err:=action.startupOwner(p,q);if err!=nil{return nil,err}
        if owner==nil||actions[owner.Path()]!=nil{return fail("unique actual canonical prepared stock startup action owner")}
        actions[owner.Path()]=action
    }
    opaqueOrdinal:=map[string]int{}
    for _,row:=range actualOpaque.Rows{opaqueOrdinal[row.Original.Package]=row.Original.NativePackageIndex}
    for _,local:=range actualOpaque.Rows{
        owner:=local.Original;spec,ok:=opaqueSpecs[owner.Package]
        if !ok||spec.NativePackageIndex!=owner.NativePackageIndex{return fail("complete actual original opaque startup disposition roster")}
        delete(opaqueSpecs,owner.Package)
        row:=typedIROwnedArchivedRunnableOpaqueReceipt{Spec:spec,LocalSource:local,Status:"unresolved_opaque_startup_owner"}
        switch spec.Mode{
        case "checked_selected_source_no_local_startup_action":
            if !local.NoLocalWorkCandidate||!local.CheckedSourceInitOrder||local.InitializerCount!=0||local.ExplicitInitCount!=0||
                len(local.LocalSites)!=0||len(local.Blockers)!=0||actions[owner.Package]!=nil{row.Failure="actual checked selected stock local no-action source proof missing";break}
            for _,dep:=range local.DirectDependencies{
                ordinal,ok:=opaqueOrdinal[dep]
                if !ok||ordinal>=owner.NativePackageIndex{row.Failure="actual local no-action source dependency is absent or follows its native owner";break}
            }
            if row.Failure==""{row.Status="actual_checked_stock_source_no_local_action_dependencies_separately_dispositioned"}
        case "checked_selected_source_no_local_startup_action_compile_only_directives":
            if !local.NoLocalKnownDirectiveCandidate||!local.PhysicalSourceAuthenticated||!local.CheckedSourceInitOrder||
                local.InitializerCount!=0||local.ExplicitInitCount!=0||len(local.LocalSites)!=0||len(local.Blockers)==0||
                len(owner.AssemblyFiles)!=0||actions[owner.Package]!=nil{
                row.Failure="exact checked compile-only function directive no-local action proof missing";break
            }
            for _,dep:=range local.DirectDependencies{
                ordinal,ok:=opaqueOrdinal[dep]
                if !ok||ordinal>=owner.NativePackageIndex{row.Failure="actual compile-only directive source dependency absent or follows native owner";break}
            }
            if row.Failure==""{row.Status="actual_checked_compile_only_directive_bodyless_no_local_startup_action_no_operation_grant"}
        case "checked_builtin_pseudo_no_native_startup_action":
            if owner.Package!="unsafe"||owner.SelectedExportPresent||!local.BuiltinPseudoNoNativeStartupCandidate||local.CheckedSourceInitOrder||
                len(local.SourceSHA)!=1||!typedIRManualCanonicalDigest(local.SourceSHA["unsafe.go"])||len(local.LocalSites)!=0||
                len(local.Blockers)!=0||len(local.DirectDependencies)!=0||actions[owner.Package]!=nil{
                row.Failure="actual exact canonical built-in pseudo-package no-native-startup proof missing";break
            }
            row.Status="actual_canonical_builtin_pseudo_package_no_native_startup_action_no_operation_grant"
        case "exact_prepared_stock_startup_action":
            if spec.ContractID!="stock-action:"+owner.Package||actions[owner.Package]==nil{row.Failure="actual exact prepared stock startup action missing";break}
            delete(actions,owner.Package);row.Status="actual_exact_stock_startup_action_requires_native_order_emission"
        case "explicit_runtime_owned_opaque_startup":
            proof:=runtimeProofs[spec.ContractID]
            if spec.ContractID==""||proof==nil||!proof.sealed||proof.source!=source||proof.program!=p||proof.bindings!=b||
                proof.planner!=q||proof.combined!=combined||proof.owner!=owner.Package||proof.nativeIndex!=owner.NativePackageIndex||
                proof.contractID!=spec.ContractID||seenRuntime[spec.ContractID]||actions[owner.Package]!=nil{
                row.Failure="missing exact independently sealed bounded runtime-owned startup effect proof";break
            }
            id,e:=typedIROwnedArchivedRunnableContractID(proof.contract)
            if e!=nil||id!=spec.ContractID||proof.contract.Opaque==nil||!reflect.DeepEqual(*proof.contract.Opaque,local)||proof.contract.MaterialSHA!=observed.InputSHA256{
                row.Failure="different exact checked local runtime ownership contract";break
            }
            for _,dep:=range local.DirectDependencies{
                ordinal,ok:=opaqueOrdinal[dep]
                if !ok||ordinal>=owner.NativePackageIndex{row.Failure="actual runtime-owned source dependency absent or follows native owner";break}
            }
            if row.Failure==""&&proof.contract.Mode=="runtime-language-bootstrap-replaced-dependency/v1"{
                bootstrap:=proof.contract.RuntimeBootstrap
                if bootstrap==nil||m.LanguageRuntimeProfile==nil||bootstrap.NativeResultSHA!=m.LanguageRuntimeProfile.NativeResultSHA||
                    bootstrap.NativeProcessReceiptSHA!=m.LanguageRuntimeProfile.NativeProcessReceiptSHA||
                    !bootstrap.ScopeRequiresActualRuntimeAcceptance{
                    row.Failure="different exact explicit language runtime bootstrap scope"
                }else{
                    matched:=false
                    for _,member:=range bootstrap.Closure{
                        if member.Package!=owner.Package{continue}
                        if matched||member.NativePackageIndex!=owner.NativePackageIndex||member.NativeExportSHA!=local.NativeExportSHA||
                            !reflect.DeepEqual(member.PhysicalSourceFiles,local.PhysicalSourceFiles){
                            row.Failure="different actual native runtime bootstrap dependency owner";break
                        }
                        matched=true
                        for _,dep:=range member.DirectDependencies{
                            ordinal,ok:=opaqueOrdinal[dep]
                            if !ok||ordinal>=owner.NativePackageIndex{row.Failure="different actual original runtime dependency order";break}
                        }
                    }
                    if !matched{row.Failure="actual owner absent from exact language runtime dependency closure"}
                }
            }
            if row.Failure==""{seenRuntime[spec.ContractID]=true;row.Status="actual_explicit_sealed_runtime_owned_opaque_effect";row.OwnershipContract=&proof.contract}
        default:row.Failure="original opaque startup effect unresolved and retained"
        }
        if row.Failure!=""{out.Refusals=append(out.Refusals,fmt.Sprintf("%s opaque startup: %s",owner.Package,row.Failure))}
        out.OpaqueRows=append(out.OpaqueRows,row)
    }
    if len(opaqueSpecs)!=0||len(seenHand)!=len(handProofs)||len(seenRuntime)!=len(runtimeProofs){return fail("unmatched original opaque/explicit effect proof roster")}
    leftoverActions:=[]string{}
    for name:=range actions{leftoverActions=append(leftoverActions,name)}
    sort.Strings(leftoverActions)
    for _,name:=range leftoverActions{out.Refusals=append(out.Refusals,name+" opaque startup: actual prepared stock action not explicitly dispositioned")}
    if len(out.RootRows)!=len(combined.disposition.AllOriginalRootRows)||len(out.OpaqueRows)!=len(combined.disposition.OpaqueOwners){return fail("complete original startup ownership transaction")}
    if len(out.Refusals)==0{out.sealed=true;out.Status="sealed_bounded_readonly_observer_original_startup_ownership"}
    return out,nil
}
func (r *typedIROwnedArchivedRunnableStartupDispositionPlan) matchesActual(source,p *IRProgram,b *typedIRInstanceBindings,
    planner *typedIRInterfacePlanner,combined *typedIROwnedArchivedCombinedStartupCandidate)bool{
    return r!=nil&&r.sealed&&r.Status=="sealed_bounded_readonly_observer_original_startup_ownership"&&len(r.Refusals)==0&&
        r.source==source&&r.program==p&&r.bindings==b&&r.planner==planner&&r.combined==combined&&
        source!=nil&&p!=nil&&b!=nil&&planner!=nil&&combined!=nil&&combined.disposition!=nil&&
        typedIROwnedArchivedCombinedIRPlanner(p,b,source)==planner&&b.Graph.archiveCutObservation.combinedStartup==combined&&
        len(r.RootRows)==len(combined.disposition.AllOriginalRootRows)&&len(r.OpaqueRows)==len(combined.disposition.OpaqueOwners)&&
        r.stock!=nil&&r.errorsPlan!=nil&&r.boolPlan!=nil&&(planner.stock==nil||planner.stock==r.stock)
}
func (r *typedIROwnedArchivedRunnableStartupDispositionPlan) preparedProvidersForActual(source,p *IRProgram,b *typedIRInstanceBindings,
    planner *typedIRInterfacePlanner,combined *typedIROwnedArchivedCombinedStartupCandidate,errorsPlan *typedIROwnedArchivedCombinedErrorPlan)(*preparedTypedIRStock,error){
    if !r.matchesActual(source,p,b,planner,combined)||errorsPlan==nil||r.errorsPlan!=errorsPlan||errorsPlan.stock!=r.stock||
        errorsPlan.dependency==nil{return nil,fmt.Errorf("unsealed actual bounded observer startup/provider transaction")}
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    if err:=errorsPlan.dependency.revalidateSource();err!=nil{return nil,err}
    now:=r.stock.initializationActions()
    if len(now)!=len(r.stockActions){return nil,fmt.Errorf("different actual prepared stock startup actions")}
    for i,x:=range now{
        a,c:=reflect.ValueOf(x),reflect.ValueOf(r.stockActions[i])
        if !a.IsValid()||!c.IsValid()||a.Kind()!=reflect.Pointer||c.Kind()!=reflect.Pointer||a.IsNil()||c.IsNil()||a.Type()!=c.Type()||a.Pointer()!=c.Pointer(){
            return nil,fmt.Errorf("different exact prepared stock startup action")
        }
    }
    return r.stock,nil
}
