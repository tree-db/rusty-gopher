package compiler

// Bounded observer-only original archived runnable source ownership.
// This is not an admission path or promotion. It records the actual
// active observer source/IR/provider binding and physical pending output.
// Caller regeneration independently authenticates prior receipt/ledger,
// rejoins immutable selected/hand/startup identities, and rederives
// current generated evidence; external fixture runtime remains separate.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "reflect"
 "sort"
)

const typedIROwnedArchivedObserverOnlyOwnershipPath="go2rust-archived-owned-observer-only-ownership.json"
const typedIROwnedArchivedObserverOnlyPrimaryReceiptPath="go2rust-archived-owned-observer-only-experiment.json"
const typedIROwnedArchivedProjectedGetOwnershipPath="go2rust-archived-owned-projected-methods-get-ownership.json"
const typedIROwnedArchivedProjectedGetPrimaryReceiptPath="go2rust-archived-owned-projected-methods-get-experiment.json"
const typedIROwnedArchivedProjectedGetOwnershipSchema="go2rust-archived-owned-projected-methods-get/ownership-v1"
const typedIROwnedArchivedProjectedMethodsOwnershipPath="go2rust-archived-owned-projected-methods-ownership.json"
const typedIROwnedArchivedProjectedMethodsPrimaryReceiptPath="go2rust-archived-owned-projected-methods-experiment.json"
const typedIROwnedArchivedProjectedMethodsOwnershipSchema="go2rust-archived-owned-projected-methods/ownership-v1"
const typedIROwnedArchivedObserverOnlyOwnershipSchema="go2rust-archived-owned-observer-only/ownership-v1"

type typedIROwnedArchivedRunnableStableDeclaration struct{
 ID string `json:"id"`
 Package string `json:"package"`
 Function string `json:"function"`
 ReceiverType string `json:"receiver_type,omitempty"`
 Pointer bool `json:"pointer,omitempty"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 GoFileVersion string `json:"go_file_version"`
 DeclarationSHA256 string `json:"declaration_sha256"`
 BodySHA256 string `json:"body_sha256"`
}
type typedIROwnedArchivedRunnableOwnedHand struct{
 Source typedIROwnedArchivedRunnableStableDeclaration `json:"source"`
 Contract typedIROwnedV11AdapterSpec `json:"stable_checked_contract"`
 Descriptor typedIROwnedArchiveLibraryOperation `json:"stable_hand_state_access"`
 Wrapper typedIROwnedArchiveLibraryWrapper `json:"current_physical_wrapper"`
 OriginalRustSHA256 string `json:"current_original_rust_sha256"`
}
type typedIROwnedArchivedRunnableOwnedGenerated struct{
 Source typedIROwnedArchivedRunnableStableDeclaration `json:"source"`
 SelectedContract *typedIROwnedV11AdapterSpec `json:"stable_selected_generated_contract,omitempty"`
 RustPath string `json:"current_rust_path"`
 RustSHA256 string `json:"current_rust_sha256"`
}
type typedIROwnedArchivedRunnableOwnedAsset struct{
 Ownership string `json:"ownership"`
 InputRustFile string `json:"input_rust_file"`
 Module string `json:"module"`
 RustPath string `json:"rust_path"`
 SHA256 string `json:"sha256"`
 Bytes int `json:"bytes"`
}
type typedIROwnedArchivedRunnableOwnershipProfile struct{
 GOOS string `json:"goos"`
 GOARCH string `json:"goarch"`
 GOAMD64 string `json:"goamd64"`
 GOVERSION string `json:"goversion"`
 CGOEnabled string `json:"cgo_enabled"`
 GOFLAGS string `json:"goflags"`
 GOEXPERIMENT string `json:"goexperiment"`
 GO111MODULE string `json:"go111module"`
 GOFIPS140 string `json:"gofips140"`
 GODEBUG string `json:"godebug"`
 IntBits int `json:"go_int_bits"`
}
type typedIROwnedArchivedRunnableOwnership struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 CompilerSHA256 string `json:"compiler_sha256"`
 RequestSHA256 string `json:"request_sha256"`
 MaterialManifestSHA256 string `json:"material_manifest_sha256"`
 ResourceManifestSHA256 string `json:"resource_manifest_sha256"`
 LibraryManifestSHA256 string `json:"library_manifest_sha256"`
 RegistrationManifestSHA256 string `json:"registration_manifest_sha256"`
 NilCopyMaximum int64 `json:"nil_copy_maximum"`
 ActualArchiveNativeInputSHA256 string `json:"actual_archive_native_input_sha256"`
 StartupDispositionSHA256 string `json:"startup_disposition_sha256"`
 ActualStartupProofSHA256 string `json:"actual_startup_proof_sha256"`
 ActualArchivePinSHA256 string `json:"actual_archive_pin_sha256"`
 CurrentSourceCensusSHA256 string `json:"current_source_census_sha256"`
 SourceMappingSHA256 string `json:"source_mapping_sha256"`
 CargoManifestSHA256 string `json:"cargo_manifest_sha256"`
 CargoLockSHA256 string `json:"cargo_lock_sha256"`
 Profile typedIROwnedArchivedRunnableOwnershipProfile `json:"actual_checked_profile"`
 Resource typedIROwnedV7ResourceSpec `json:"stable_original_resource"`
 Child typedIROwnedV10ChildSpec `json:"stable_original_child"`
 ErrorRoots []typedIROwnedV7RootSpec `json:"stable_original_error_roots"`
 Hand []typedIROwnedArchivedRunnableOwnedHand `json:"manual_declarations"`
 Generated []typedIROwnedArchivedRunnableOwnedGenerated `json:"generated_declarations"`
 Assets []typedIROwnedArchivedRunnableOwnedAsset `json:"user_owned_assets"`
 StartupAdapters []typedIRArchivedOwnedStartupAdapterReceipt `json:"stable_original_startup_adapter_contracts"`
 CurrentStartupBoolIRSHA256 string `json:"current_startup_bool_ir_sha256"`
 SourceFiles []typedIROwnedArchiveLibrarySourceFile `json:"actual_source_files"`
 StartupRust []typedIROwnedArchivedRunnableStartupRustRow `json:"current_startup_rust_spans"`
 Entry string `json:"stable_entry_source"`
 Root string `json:"runnable_root"`
 OriginalEntryRustSHA256 string `json:"actual_runnable_root_sha256"`
 Files []typedIROwnedArchiveLibraryPhysicalFile `json:"physical_files"`
 ExcludedReceiptPaths []string `json:"excluded_receipt_paths"`
 Runnable bool `json:"runnable"`
 StartupAuthority bool `json:"startup_authority"`
 RustRuntimeExecuted bool `json:"rust_runtime_executed"`
 ImplicitPromotion bool `json:"implicit_promotion"`
}
// Distinct observer-only ledger envelope. Preserve its existing embedded
// receipt shape and explicitly record no universal/original unentered
// startup execution authority; no strict runnable ownership route.
type typedIROwnedArchivedObserverOnlyOwnership struct{
 typedIROwnedArchivedRunnableOwnership
 ObserverOnlyExperiment bool `json:"observer_only_experiment"`
 ActiveSelectedStartupAuthority bool `json:"active_selected_startup_authority"`
 OriginalUnenteredStartupExecuted bool `json:"original_unentered_startup_executed"`
 UniversalOriginalStartupEquivalence bool `json:"universal_original_startup_equivalence"`
 StartupDispositionInputRole string `json:"startup_disposition_input_role"`
 OriginalSourceRootCount int `json:"original_source_root_count"`
 ActiveSelectedSourceRootCount int `json:"active_selected_source_root_count"`
 OriginalUnenteredSourceRootCount int `json:"original_unentered_source_root_count"`
 OriginalUnenteredOpaqueOwnerCount int `json:"original_unentered_opaque_owner_count"`
 CanonicalActiveStockOperationOwnerCount int `json:"canonical_active_stock_operation_owner_count"`
}

func typedIROwnedArchivedRunnableDeclarationStable(row typedIRDiagnosticDeclaration)typedIROwnedArchivedRunnableStableDeclaration{
 return typedIROwnedArchivedRunnableStableDeclaration{row.ID,row.Package,row.Function,row.ReceiverType,row.Pointer,row.GoFile,row.GoSHA256,row.GoFileVersion,row.DeclarationSHA256,row.BodySHA256}
}
func typedIROwnedArchivedRunnableStableMatchesContract(row typedIROwnedArchivedRunnableStableDeclaration,s typedIROwnedV11AdapterSpec)bool{
 return row.ID==s.ID&&row.Function==s.Function&&row.GoFile==s.GoFile&&row.GoSHA256==s.GoSHA256&&
 row.DeclarationSHA256==s.DeclarationSHA256&&row.BodySHA256==s.BodySHA256&&typedIRManualCanonicalDigest(s.ABISHA256)
}
func typedIROwnedArchivedRunnableStableValid(row typedIROwnedArchivedRunnableStableDeclaration)bool{
 return typedIRProjectIdentity(row.ID)&&typedIRProjectIdentity(row.Package)&&typedIRProjectIdentity(row.Function)&&
 typedIRProjectRelative(row.GoFile)&&row.GoFileVersion!=""&&typedIRManualCanonicalDigest(row.GoSHA256)&&
 typedIRManualCanonicalDigest(row.DeclarationSHA256)&&typedIRManualCanonicalDigest(row.BodySHA256)
}

// Called after every actual runnable code/asset/source-map byte has been
// assembled, but before primary receipt physical census. Ledger excludes
// its own bytes and primary receipt to avoid a hash cycle. Primary receipt
// includes this exact ledger as one physical emitted leaf.
type typedIROwnedArchivedProjectedLowerOwnership struct{
 Source typedIROwnedArchivedRunnableStableDeclaration `json:"source"`
 Descriptor typedIROwnedArchiveLibraryOperation `json:"actual_checked_projected_hand_descriptor"`
 Shell typedIROwnedV12EntryManualShell `json:"actual_checked_hand_shell"`
 OriginalRustPath string `json:"current_original_rust_path"`
 OriginalRustSHA256 string `json:"current_original_rust_sha256"`
 HandPath string `json:"hand_path"`
 HandSHA256 string `json:"hand_sha256"`
 FullRecordBodyEmitted bool `json:"full_record_body_emitted"`
}
type typedIROwnedArchivedProjectedMethodsOwnership struct{
 typedIROwnedArchivedObserverOnlyOwnership
 ProjectedMethodsExperiment bool `json:"projected_methods_experiment"`
 OuterRequestSHA256 string `json:"projected_outer_request_sha256"`
 ProjectedMethods *typedIRArchivedProjectedMethodsPlan `json:"projected_methods"`
 PromotedPriorContract typedIROwnedV11AdapterSpec `json:"prior_manual_contract_custody_only"`
 ProjectedLower typedIROwnedArchivedProjectedLowerOwnership `json:"projected_lower"`
 OwnerRust *typedIRProjectedGuardedOwnerRustReceipt `json:"projected_owner_rust"`
 ChildRust *typedIRProjectedChildRustReceipt `json:"projected_child_rust"`
 OwnerRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_owner_rust_span"`
 ChildRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_child_rust_span"`
}
type typedIROwnedArchivedProjectedGetLowerOwnership struct{
 Source typedIROwnedArchivedRunnableStableDeclaration `json:"source"`
 Descriptor typedIROwnedArchiveLibraryOperation `json:"actual_checked_projected_hand_descriptor"`
 Shell typedIROwnedV12EntryManualShell `json:"actual_checked_hand_shell"`
 OriginalRustPath string `json:"current_original_rust_path"`
 OriginalRustSHA256 string `json:"current_original_rust_sha256"`
 HandPath string `json:"hand_path"`
 HandSHA256 string `json:"hand_sha256"`
 CompleteOriginalBodyEmitted bool `json:"complete_original_body_emitted"`
 NilDestinationOnly bool `json:"nil_destination_only"`
 Adapter string `json:"actual_emitted_nil_only_lower_adapter"`
 AdapterRustSHA256 string `json:"actual_emitted_nil_only_lower_adapter_sha256"`
 AdapterRustBytes int `json:"actual_emitted_nil_only_lower_adapter_bytes"`
 ValueMaximum int `json:"explicit_selected_value_maximum"`
 CapacityClassSHA256 string `json:"actual_emitted_capacity_class_sha256"`
}
type typedIROwnedArchivedProjectedGetOwnership struct{
 typedIROwnedArchivedProjectedMethodsOwnership
 ProjectedMethodsGetExperiment bool `json:"projected_methods_get_experiment"`
 OuterGetRequestSHA256 string `json:"projected_get_outer_request_sha256"`
 ProjectedGet *typedIRArchivedProjectedGetPlan `json:"projected_get"`
 PromotedGetPriorContract typedIROwnedV11AdapterSpec `json:"prior_get_manual_contract_custody_only"`
 ProjectedGetLower typedIROwnedArchivedProjectedGetLowerOwnership `json:"projected_get_lower"`
 GetOwnerRust *typedIRProjectedGuardedOwnerBytesRustReceipt `json:"projected_get_owner_rust"`
 GetChildRust *typedIRProjectedNilAppendGetRustReceipt `json:"projected_get_child_rust"`
 GetOwnerRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_get_owner_rust_span"`
 GetChildRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_get_child_rust_span"`
}
type typedIROwnedArchivedProjectedGetAppendLowerOwnership struct{
 Source typedIROwnedArchivedRunnableStableDeclaration `json:"source"`
 Descriptor typedIROwnedArchiveLibraryOperation `json:"actual_checked_projected_hand_descriptor"`
 Shell typedIROwnedV12EntryManualShell `json:"actual_checked_hand_shell"`
 OriginalRustPath string `json:"current_original_rust_path"`
 OriginalRustSHA256 string `json:"current_original_rust_sha256"`
 HandPath string `json:"hand_path"`
 HandSHA256 string `json:"hand_sha256"`
 CompleteOriginalBodyEmitted bool `json:"complete_original_body_emitted"`
 NilDestinationOnly bool `json:"nil_destination_only"`
}
type typedIROwnedArchivedProjectedGetAppendOwnership struct{
 typedIROwnedArchivedProjectedMethodsOwnership
 ProjectedMethodsGetExperiment bool `json:"projected_methods_get_experiment"`
 OuterGetRequestSHA256 string `json:"projected_get_outer_request_sha256"`
 ProjectedGet *typedIRArchivedProjectedGetPlan `json:"projected_get"`
 PromotedGetPriorContract typedIROwnedV11AdapterSpec `json:"prior_get_manual_contract_custody_only"`
 GetOwnerRust *typedIRProjectedGuardedOwnerBytesRustReceipt `json:"projected_get_owner_rust"`
 GetChildRust *typedIRProjectedNilAppendGetRustReceipt `json:"projected_get_child_rust"`
 GetOwnerRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_get_owner_rust_span"`
 GetChildRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_get_child_rust_span"`
 ProjectedMethodsGetAppendExperiment bool `json:"projected_methods_get_append_experiment"`
 OuterGetAppendRequestSHA256 string `json:"projected_get_append_outer_request_sha256"`
 ProjectedGetAppend *typedIRArchivedProjectedGetAppendPlan `json:"projected_get_append"`
 PriorGetAppendLowerCustody typedIROwnedArchiveLibraryOperation `json:"prior_get_append_nil_only_lower_custody"`
 GetAppendLookup typedIROwnedArchivedProjectedGetAppendLowerOwnership `json:"projected_get_append_lookup_lower"`
 GetAppendPointer *typedIROwnedArchivedProjectedGetAppendLowerOwnership `json:"projected_get_append_pointer_lower,omitempty"`
 GetAppendRust *typedIRProjectedGetAppendRustReceipt `json:"projected_get_append_rust"`
 GetAppendRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_get_append_rust_span"`
 StatsRustSHA256 string `json:"projected_get_append_stats_rust_sha256"`
 StatsRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_get_append_stats_rust_span"`
 CapacityClassSHA256 string `json:"actual_emitted_capacity_class_sha256"`
}
type typedIROwnedArchivedProjectedPointerAppendOwnership struct{
 typedIROwnedArchivedProjectedGetAppendOwnership
 ProjectedMethodsPointerAppendExperiment bool `json:"projected_methods_pointer_append_experiment"`
 OuterPointerAppendRequestSHA256 string `json:"projected_pointer_append_outer_request_sha256"`
 ProjectedPointerAppend *typedIRArchivedProjectedPointerAppendPlan `json:"projected_pointer_append"`
 PriorPointerLowerCustody typedIROwnedArchiveLibraryOperation `json:"prior_pointer_append_selected_lower_custody"`
 ConcreteProvider typedIROwnedArchivedProjectedGetAppendLowerOwnership `json:"projected_pointer_append_concrete_lower"`
 PointerAppendRust *typedIRProjectedPointerAppendRustReceipt `json:"projected_pointer_append_rust"`
 PointerAppendRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_pointer_append_rust_span"`
 PointerStatsRustSHA256 string `json:"projected_pointer_append_stats_rust_sha256"`
 PointerStatsRustSpan *typedIRArchivedProjectedRustSpan `json:"projected_pointer_append_stats_rust_span"`
}
func appendTypedIROwnedArchivedObserverOnlyOwnership(r *typedIROwnedArchivedRunnableBinding,receipt *typedIROwnedArchiveLibraryReceipt,
 out map[string][]byte,roles map[string]string)error{
 return appendTypedIROwnedArchivedRunnableOwnershipCurrent(r,receipt,out,roles,false,false,false,false)
}
func appendTypedIROwnedArchivedProjectedMethodsOwnership(r *typedIROwnedArchivedRunnableBinding,receipt *typedIROwnedArchiveLibraryReceipt,
 out map[string][]byte,roles map[string]string)error{
 return appendTypedIROwnedArchivedRunnableOwnershipCurrent(r,receipt,out,roles,true,false,false,false)
}
func appendTypedIROwnedArchivedProjectedGetOwnership(r *typedIROwnedArchivedRunnableBinding,receipt *typedIROwnedArchiveLibraryReceipt,
 out map[string][]byte,roles map[string]string)error{
 return appendTypedIROwnedArchivedRunnableOwnershipCurrent(r,receipt,out,roles,true,true,false,false)
}
func appendTypedIROwnedArchivedProjectedGetAppendOwnership(r *typedIROwnedArchivedRunnableBinding,receipt *typedIROwnedArchiveLibraryReceipt,
 out map[string][]byte,roles map[string]string)error{
 return appendTypedIROwnedArchivedRunnableOwnershipCurrent(r,receipt,out,roles,true,true,true,false)
}
func appendTypedIROwnedArchivedProjectedPointerAppendOwnership(r *typedIROwnedArchivedRunnableBinding,receipt *typedIROwnedArchiveLibraryReceipt,
 out map[string][]byte,roles map[string]string)error{
 return appendTypedIROwnedArchivedRunnableOwnershipCurrent(r,receipt,out,roles,true,true,true,true)
}
func appendTypedIROwnedArchivedRunnableOwnershipCurrent(r *typedIROwnedArchivedRunnableBinding,receipt *typedIROwnedArchiveLibraryReceipt,
 out map[string][]byte,roles map[string]string,projected,projectedGet,projectedGetAppend,projectedPointerAppend bool)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved actual bounded original runnable ownership: %s",reason)}
 if r==nil||r.source==nil||r.source.archiveSource==nil||r.program==nil||r.bindings==nil||r.carriers==nil||r.input==nil||r.input.spec==nil||
 !typedIROwnedArchivedRunnableIRScope(r,r.program,r.bindings,r.source)||receipt==nil||receipt.Binding!=r.carriers||
 !receipt.Runnable||!receipt.ReceiptExcludesSelf||receipt.RootPath!="src/main.rs"||
 receipt.RunnableEntrySource==""||len(receipt.PhysicalFiles)!=0||len(out)==0||len(out)!=len(roles){return fail("same actual final runnable binding and pending source byte emission")}
 ledgerPath,primaryPath,ledgerSchema,ledgerStatus,ledgerRole:=typedIROwnedArchivedObserverOnlyOwnershipPath,typedIROwnedArchivedObserverOnlyPrimaryReceiptPath,
  typedIROwnedArchivedObserverOnlyOwnershipSchema,"actual_observer_only_source_ownership_unentered_startup_not_executed_not_yet_observed","compiler_generated_observer_only_runnable_ownership"
 rootRole:="compiler_generated_observer_only_experiment_root"
 sourceBackend:="typed-ir-bounded-observer-only-experiment"
 var projection *typedIRArchivedProjectedMethodsPlan
 var getProjection *typedIRArchivedProjectedGetPlan
 var appendProjection *typedIRArchivedProjectedGetAppendPlan
 var pointerProjection *typedIRArchivedProjectedPointerAppendPlan
 var effectiveHand map[string]typedIROwnedArchiveLibraryOperation
 primarySchema,primaryStatus:="go2rust-archived-owned-observer-only-experiment/receipt-v1","generated_observer_only_experiment_unentered_original_startup_not_executed_not_yet_observed"
 if projected{
  if r.combined==nil||r.combined.projected==nil||r.projected==nil||r.projectedLower==nil||r.regeneration!=nil{return fail("actual projected methods binding without previous promotion authority")}
  projection=r.combined.projected
  effectiveHand=projection.actualEffectiveHand()
  if projection.input==nil||projection.source!=r.source||projection.promote==nil||projection.target==nil||projection.lower==nil||
   receipt.ProjectedMethods!=projection||receipt.ProjectedLower!=r.projectedLower||
   receipt.ProjectedOwnerRust==nil||receipt.ProjectedChildRust==nil||receipt.ProjectedOwnerRustSpan==nil||receipt.ProjectedChildRustSpan==nil||
   receipt.ProjectedOuterRequestSHA256!=typedIRManualDigest(projection.input.raw){return fail("exact projected source overlay and actual rendered proof")}
  if e:=projection.input.recheckDescriptor();e!=nil{return e}
  ledgerPath,primaryPath,ledgerSchema,ledgerStatus,ledgerRole=typedIROwnedArchivedProjectedMethodsOwnershipPath,typedIROwnedArchivedProjectedMethodsPrimaryReceiptPath,
   typedIROwnedArchivedProjectedMethodsOwnershipSchema,"actual_projected_methods_source_ownership_unentered_startup_not_executed_not_yet_observed","compiler_generated_projected_methods_runnable_ownership"
  rootRole="compiler_generated_projected_methods_experiment_root"
  sourceBackend="typed-ir-bounded-projected-methods-experiment"
  primarySchema,primaryStatus="go2rust-archived-owned-projected-methods-experiment/receipt-v1","generated_projected_methods_observer_experiment_unentered_original_startup_not_executed_not_yet_observed"
 }else if r.projected!=nil||r.projectedLower!=nil||receipt.ProjectedMethods!=nil||receipt.ProjectedLower!=nil||
  receipt.ProjectedOwnerRust!=nil||receipt.ProjectedChildRust!=nil||receipt.ProjectedOwnerRustSpan!=nil||receipt.ProjectedChildRustSpan!=nil||receipt.ProjectedOuterRequestSHA256!=""{
  return fail("ordinary observer ownership cannot receive projected authority")
 }
 if projectedGet{
  if !projected||projection==nil||projection.Get==nil||(!projectedGetAppend&&r.projectedGetLower==nil)||(projectedGetAppend&&r.projectedGetLower!=nil){return fail("actual explicit distinct projected Get binding")}
  getProjection=projection.Get
  if getProjection.input==nil||getProjection.source!=r.source||getProjection.has!=projection||
   getProjection.promote==nil||getProjection.target==nil||getProjection.lower==nil||
   receipt.ProjectedGet!=getProjection||receipt.ProjectedGetLower!=r.projectedGetLower||
   receipt.ProjectedGetOwnerRust==nil||receipt.ProjectedGetChildRust==nil||receipt.ProjectedGetOwnerRustSpan==nil||receipt.ProjectedGetChildRustSpan==nil||
   receipt.ProjectedGetOuterRequestSHA256!=typedIRManualDigest(getProjection.input.raw){return fail("actual nested Has and explicit Get source overlay and rendered nil-only proof")}
  if e:=getProjection.input.recheckDescriptor();e!=nil{return e}
  ledgerPath,primaryPath,ledgerSchema,ledgerStatus,ledgerRole=typedIROwnedArchivedProjectedGetOwnershipPath,typedIROwnedArchivedProjectedGetPrimaryReceiptPath,
   typedIROwnedArchivedProjectedGetOwnershipSchema,"actual_projected_methods_get_source_ownership_unentered_startup_not_executed_not_yet_observed","compiler_generated_projected_methods_get_runnable_ownership"
  rootRole="compiler_generated_projected_methods_get_experiment_root"
  sourceBackend="typed-ir-bounded-projected-methods-get-experiment"
  primarySchema,primaryStatus="go2rust-archived-owned-projected-methods-get-experiment/receipt-v1","generated_projected_methods_get_experiment_unentered_original_startup_not_executed_not_yet_observed"
 }else if (projection!=nil&&projection.Get!=nil)||r.projectedGetLower!=nil||receipt.ProjectedGet!=nil||receipt.ProjectedGetLower!=nil||
  receipt.ProjectedGetOwnerRust!=nil||receipt.ProjectedGetChildRust!=nil||receipt.ProjectedGetOwnerRustSpan!=nil||receipt.ProjectedGetChildRustSpan!=nil||receipt.ProjectedGetOuterRequestSHA256!=""{
  return fail("non-Get ownership cannot receive projected Get authority")
 }
 if projectedGetAppend{
  if !projectedGet||getProjection==nil||getProjection.GetAppend==nil||r.projectedGetAppendLookup==nil||(!projectedPointerAppend&&r.projectedGetAppendPointer==nil)||(projectedPointerAppend&&r.projectedGetAppendPointer!=nil)||r.projectedGetLower!=nil||receipt.ProjectedGetLower!=nil{return fail("actual distinct generated GetAppend binding and two lower shells")}
  appendProjection=getProjection.GetAppend
  if appendProjection.input==nil||appendProjection.source!=r.source||appendProjection.get!=getProjection||appendProjection.generated==nil||appendProjection.stats==nil||appendProjection.lookup==nil||appendProjection.pointer==nil||
   receipt.ProjectedGetAppend!=appendProjection||receipt.ProjectedGetAppendLookup!=r.projectedGetAppendLookup||receipt.ProjectedGetAppendPointer!=r.projectedGetAppendPointer||
   receipt.ProjectedGetAppendRust==nil||receipt.ProjectedGetAppendRustSpan==nil||receipt.ProjectedGetAppendStatsRustSpan==nil||receipt.ProjectedGetAppendStatsRustSHA256==""||
   receipt.ProjectedGetAppendOuterRequestSHA256!=typedIRManualDigest(appendProjection.input.raw)||!receipt.ProjectedGetChildRust.ActualGeneratedLower{return fail("actual explicit nested GetAppend source/IR/rendered proof")}
  if e:=appendProjection.input.recheckDescriptor();e!=nil{return e}
  ledgerPath,primaryPath,ledgerSchema,ledgerStatus,ledgerRole="go2rust-archived-owned-projected-methods-get-append-ownership.json","go2rust-archived-owned-projected-methods-get-append-experiment.json",
   "go2rust-archived-owned-projected-methods-get-append/ownership-v1","actual_projected_methods_get_append_source_ownership_unentered_startup_not_executed_not_yet_observed","compiler_generated_projected_methods_get_append_runnable_ownership"
  rootRole="compiler_generated_projected_methods_get_append_experiment_root"
  sourceBackend="typed-ir-bounded-projected-methods-get-append-experiment"
  primarySchema,primaryStatus="go2rust-archived-owned-projected-methods-get-append-experiment/receipt-v1","generated_projected_methods_get_append_experiment_unentered_original_startup_not_executed_not_yet_observed"
 }else if (getProjection!=nil&&getProjection.GetAppend!=nil)||r.projectedGetAppendLookup!=nil||r.projectedGetAppendPointer!=nil||receipt.ProjectedGetAppend!=nil||receipt.ProjectedGetAppendLookup!=nil||receipt.ProjectedGetAppendPointer!=nil||
  receipt.ProjectedGetAppendRust!=nil||receipt.ProjectedGetAppendRustSpan!=nil||receipt.ProjectedGetAppendStatsRustSpan!=nil||receipt.ProjectedGetAppendStatsRustSHA256!=""||receipt.ProjectedGetAppendOuterRequestSHA256!=""{
  return fail("non-GetAppend ownership cannot receive explicit GetAppend authority")
 }
 if projectedPointerAppend{
  if !projectedGetAppend||appendProjection==nil||appendProjection.PointerAppend==nil||r.projectedGetAppendPointer!=nil||receipt.ProjectedGetAppendPointer!=nil||
   r.projectedPointerAppendProvider==nil||r.combined.pointerAppendIR==nil||r.combined.pointerAppendActive==nil{return fail("actual distinct generated pointer append binding and concrete interface hand shell")}
  pointerProjection=appendProjection.PointerAppend
  if pointerProjection.input==nil||pointerProjection.source!=r.source||pointerProjection.getAppend!=appendProjection||pointerProjection.generated==nil||pointerProjection.provider==nil||pointerProjection.stats==nil||
   pointerProjection.SourceAuthority||receipt.ProjectedPointerAppend!=pointerProjection||receipt.ProjectedPointerAppendProvider!=r.projectedPointerAppendProvider||
   receipt.ProjectedPointerAppendRust==nil||receipt.ProjectedPointerAppendRustSpan==nil||receipt.ProjectedPointerAppendStatsRustSpan==nil||receipt.ProjectedPointerAppendStatsRustSHA256==""||
   receipt.ProjectedPointerAppendOuterRequestSHA256!=typedIRManualDigest(pointerProjection.input.raw)||!receipt.ProjectedGetAppendRust.ActualGeneratedPointerLower{return fail("actual nested generated pointer append source/IR/rendered proof")}
  if e:=pointerProjection.input.recheckDescriptor();e!=nil{return e}
  ledgerPath,primaryPath,ledgerSchema,ledgerStatus,ledgerRole="go2rust-archived-owned-projected-methods-pointer-append-ownership.json","go2rust-archived-owned-projected-methods-pointer-append-experiment.json",
   "go2rust-archived-owned-projected-methods-pointer-append/ownership-v1","actual_projected_methods_pointer_append_source_ownership_unentered_startup_not_executed_not_yet_observed","compiler_generated_projected_methods_pointer_append_runnable_ownership"
  rootRole="compiler_generated_projected_methods_pointer_append_experiment_root"
  sourceBackend="typed-ir-bounded-projected-methods-pointer-append-experiment"
  primarySchema,primaryStatus="go2rust-archived-owned-projected-methods-pointer-append-experiment/receipt-v1","generated_projected_methods_pointer_append_experiment_unentered_original_startup_not_executed_not_yet_observed"
 }else if (appendProjection!=nil&&appendProjection.PointerAppend!=nil)||r.projectedPointerAppendProvider!=nil||receipt.ProjectedPointerAppend!=nil||receipt.ProjectedPointerAppendProvider!=nil||
  receipt.ProjectedPointerAppendRust!=nil||receipt.ProjectedPointerAppendRustSpan!=nil||receipt.ProjectedPointerAppendStatsRustSpan!=nil||receipt.ProjectedPointerAppendStatsRustSHA256!=""||receipt.ProjectedPointerAppendOuterRequestSHA256!=""||
  (receipt.ProjectedGetAppendRust!=nil&&receipt.ProjectedGetAppendRust.ActualGeneratedPointerLower){
  return fail("non-pointer append ownership cannot receive projected concrete pointer authority")
 }
 observerActive,observerUnentered,observerOpaque,observerCanonicalOwners:=0,0,0,0
 actualStartupProof:=r.experiment
  if r.experiment==nil||r.startup!=nil||receipt.ObserverOnlyExperiment!=r.experiment||receipt.RunnableStartupDisposition!=nil||
   receipt.Schema!=primarySchema||
   receipt.Status!=primaryStatus||
   receipt.StartupAuthority||r.experiment.Status!=typedIROwnedArchivedObserverOnlyPlanStatus||
   !r.experiment.ExperimentalRunnableCandidate||r.experiment.StartupAuthority||r.experiment.StrictStartupSealed||
   r.experiment.UniversalStartupEquivalence||!r.experiment.RequiresActualFixtureParity||
   r.experiment.ManifestSHA!=typedIRManualDigest(r.input.dispositionRaw){return fail("exact separate bounded observer-only active startup proof without original unentered startup authority")}
  rootIDs:=map[typedIROwnedArchivedRetainedRootRequest]bool{}
  for _,row:=range r.experiment.RootRows{
   if row.Spec.Source.Owner==""||rootIDs[row.Spec.Source]||row.OwnershipContract!=nil{return fail("unique exact original observer-only source-root identity without strict ownership")}
   rootIDs[row.Spec.Source]=true
   switch row.Status{
   case typedIROwnedArchivedObserverOnlyGeneratedStatus:
    if row.Failure!=""||row.Spec.Source.Kind!="variable_initializer"&&row.Spec.Source.Kind!="explicit_init_function"||
     row.Spec.Source.Kind=="explicit_init_function"&&row.GeneratedInitFrame==0{return fail("exact active observer-only generated original startup root")}
    // Blank-only variable RHS may have no store. The private exact experiment
    // plan independently verifies its actual selected synthetic initializer frame.
    observerActive++
   case typedIROwnedArchivedObserverOnlyUnenteredStatus:
    if len(row.GeneratedStores)!=0||row.GeneratedInitFrame!=0{return fail("observer-only unentered source root cannot own generated execution")}
    observerUnentered++
   default:return fail("explicit active or not-executed status for every original source root")
   }
  }
  opaqueIDs,providerIDs:=map[string]bool{},map[string]bool{}
  for _,name:=range r.experiment.CanonicalActiveStockOperationOwners{
   if name==""||providerIDs[name]{return fail("exact active canonical operation provider owner roster")}
   providerIDs[name]=true
  }
  for _,row:=range r.experiment.OpaqueRows{
   if row.Spec.Package==""||opaqueIDs[row.Spec.Package]||row.OwnershipContract!=nil{return fail("unique explicit original opaque startup NOT EXECUTED without strict ownership")}
   switch row.Status{
   case typedIROwnedArchivedObserverOnlyOpaqueStatus:
    if providerIDs[row.Spec.Package]{return fail("actual canonical operation provider needs distinct opaque startup not-executed status")}
   case typedIROwnedArchivedObserverOnlyOpaqueProviderStatus:
    if !providerIDs[row.Spec.Package]{return fail("unbound canonical operation provider cannot own active operations")}
    observerCanonicalOwners++
   default:return fail("explicit original opaque startup NOT EXECUTED status")
   }
   opaqueIDs[row.Spec.Package]=true;observerOpaque++
  }
  if observerActive==0||observerUnentered==0||observerOpaque==0||observerActive+observerUnentered!=len(r.experiment.RootRows)||
    observerOpaque!=len(r.experiment.OpaqueRows)||observerCanonicalOwners!=len(providerIDs)||
    len(r.experiment.RootRows)!=r.experiment.OriginalRootCount||observerActive!=r.experiment.GeneratedRootCount||
    observerUnentered!=r.experiment.UnenteredRootCount||observerOpaque!=r.experiment.OpaqueNotExecutedCount{
   return fail("complete actual observer-only active/unentered original startup identity ledger")
  }
 if e:=r.input.recheck();e!=nil{return e}
 if e:=typedIROwnedV11RecheckSourceOnly(r.source.ownedV7,r.source);e!=nil{return e}
 library:=r.carriers.inputs
 if library==nil||library.spec==nil||r.input.combined==nil||r.input.combined.library!=library||
 receipt.RequestSHA256!=typedIRManualDigest(r.input.raw)||receipt.ResourceManifestSHA256!=typedIRManualDigest(library.sourceManifest)||
 receipt.CargoManifestSHA256!=typedIRManualDigest(r.input.originalCargo)||receipt.CargoLockSHA256!=typedIRManualDigest(library.lock)||
 receipt.NilCopyMaximum!=library.spec.NilCopyMaximum||receipt.NilCopyMaximum<=0||
 r.input.spec.MaterialManifestSHA256!=typedIRManualDigest(r.input.combined.raw)||
 r.input.spec.StartupDispositionSHA256!=typedIRManualDigest(r.input.dispositionRaw){return fail("actual immutable original request, material, source and startup input identities")}
 if _,ok:=out[ledgerPath];ok{return fail("ownership output overlap")}
 if _,ok:=out[primaryPath];ok{return fail("primary receipt output overlap")}
 allowed:=map[string]bool{
  "compiler_runtime":true,"compiler_license":true,"compiler_generated_original_error_roles":true,
  "compiler_generated_hand_abi_wrapper":true,"compiler_generated_original_source_counterpart":true,
  "compiler_generated_package_module":true,"compiler_generated_selected_type_layouts":true,
  "user_owned_handwritten_source":true,"user_owned_explicit_startup_hand_source":true,
  "user_owned_original_binary_cargo_manifest":true,rootRole:true,
  "user_owned_original_cargo_lock":true,"compiler_generated_source_mapping":true,
 }
 names:=[]string{ledgerPath,primaryPath}
 files:=make([]typedIROwnedArchiveLibraryPhysicalFile,0,len(out))
 for path,raw:=range out{
  role,ok:=roles[path]
  if !typedIRProjectRelative(path)||len(raw)==0||!ok||!allowed[role]{return fail("invalid exact physical path/role")}
  names=append(names,path);files=append(files,typedIROwnedArchiveLibraryPhysicalFile{path,role,typedIRManualDigest(raw),len(raw)})
 }
 if e:=typedIRProjectPaths(names);e!=nil{return e}
 sort.Slice(files,func(i,j int)bool{return files[i].Path<files[j].Path})
 physical:=map[string]typedIROwnedArchiveLibraryPhysicalFile{}
 for _,row:=range files{physical[row.Path]=row}
 exact:=func(path,role,digest string)bool{
  row,ok:=physical[path];return ok&&row.Role==role&&typedIRManualCanonicalDigest(digest)&&row.SHA256==digest&&row.Bytes==len(out[path])
 }
 if !exact("src/main.rs",rootRole,typedIRManualDigest(out["src/main.rs"]))||
 !exact("Cargo.toml","user_owned_original_binary_cargo_manifest",receipt.CargoManifestSHA256)||
 !exact("Cargo.lock","user_owned_original_cargo_lock",receipt.CargoLockSHA256)||
 !exact("go2rust-manifest.json","compiler_generated_source_mapping",typedIRManualDigest(out["go2rust-manifest.json"])){
  return fail("exact generated runnable root and original Cargo/source mapping assets")
 }
 sourceByFile:=map[string]typedIROwnedArchiveLibrarySourceFile{}
 originalFiles:=map[string]IRFile{}
 for _,file:=range r.source.Files[1:]{
  if file.ID==0||file.AST==nil||file.Package==0||int(file.Package)>=len(r.source.Packages)||!typedIRProjectRelative(file.Path){return fail("actual original physical checked source file")}
  key:=r.source.Packages[file.Package].Path+"\x00"+file.Path
  if _,ok:=originalFiles[key];ok{return fail("duplicate actual original source file")}
  originalFiles[key]=file
 }
 counterparts:=map[string]bool{}
 sources:=append([]typedIROwnedArchiveLibrarySourceFile(nil),receipt.SourceFiles...)
 for _,row:=range sources{
  key:=row.Package+"\x00"+row.GoFile;file,ok:=originalFiles[key]
  if !ok||sourceByFile[key].GoFile!=""||row.GoSHA256!=typedIRManualDigest(file.Source){return fail("exact checked source inventory row")}
  if row.Status=="actual_bounded_runnable_source_counterpart"{
   if row.RustPath==""||counterparts[row.RustPath]||!exact(row.RustPath,"compiler_generated_original_source_counterpart",typedIRManualDigest(out[row.RustPath])){return fail("exact generated counterpart ownership")}
   counterparts[row.RustPath]=true
  }else if row.Status!="source_checked_no_actual_generated_runnable_frame"||row.RustPath!=""{return fail("invalid selected-only source disposition")}
  sourceByFile[key]=row
 }
 if len(sourceByFile)!=len(originalFiles)||len(counterparts)==0{return fail("complete actual original checked source file roster")}
 for path,row:=range physical{if row.Role=="compiler_generated_original_source_counterpart"&&!counterparts[path]{return fail("unowned original counterpart")}}
 sort.Slice(sources,func(i,j int)bool{if sources[i].Package!=sources[j].Package{return sources[i].Package<sources[j].Package};return sources[i].GoFile<sources[j].GoFile})

 // The existing source-map receipt is independently joined to the actual
 // source/counterpart inventory; do not trust a path role or filename alone.
 type mappingRow struct{Go string `json:"go"`;Rust string `json:"rust"`;Package string `json:"package"`;Role string `json:"role"`;SHA256 string `json:"sha256"`}
 var mapping struct{Schema string `json:"schema"`;Backend string `json:"backend"`;Files []mappingRow `json:"files"`;NotSelected []string `json:"not_selected"`}
 dec:=json.NewDecoder(bytes.NewReader(out["go2rust-manifest.json"]));dec.DisallowUnknownFields()
 if e:=dec.Decode(&mapping);e!=nil{return e};if _,e:=dec.Token();e!=io.EOF{return fail("trailing original source mapping")}
 if mapping.Schema!="go2rust-manifest/v1"||mapping.Backend!=sourceBackend||len(mapping.Files)!=len(counterparts){return fail("actual bounded source mapping schema")}
 mapped,unselected:=map[string]bool{},map[string]bool{}
 for _,row:=range mapping.Files{
  key:=row.Package+"\x00"+row.Go;source:=sourceByFile[key]
  if mapped[key]||row.Role!="bounded_runnable_source"||source.Status!="actual_bounded_runnable_source_counterpart"||
  source.RustPath!=row.Rust||source.GoSHA256!=row.SHA256{return fail("actual exact source counterpart mapping")}
  mapped[key]=true
 }
 wantUnselected:=map[string]bool{};for _,row:=range sources{if row.RustPath==""{if wantUnselected[row.GoFile]{return fail("ambiguous unselected source path")};wantUnselected[row.GoFile]=true}}
 for _,path:=range mapping.NotSelected{if unselected[path]||!wantUnselected[path]{return fail("actual exact unselected source mapping")};unselected[path]=true}
 if len(unselected)!=len(wantUnselected){return fail("complete unselected source roster")}

 // Stable hand/source ABI identity is separate from current wrapper and
 // Go source counterpart bytes. No selected generated method is a hand row.
 manifest:=library.source
 specs:=map[string]typedIROwnedV11AdapterSpec{}
 for _,spec:=range manifest.Adapters{if spec.ID==""||specs[spec.ID].ID!=""{return fail("duplicate original checked source contract")};specs[spec.ID]=spec}
 wrappers:=map[string]typedIROwnedArchiveLibraryWrapper{};wrapperPaths:=map[string]bool{}
 for _,w:=range receipt.Wrappers{
  if w.Declaration==""||wrappers[w.Declaration].Declaration!=""||wrapperPaths[w.WrapperPath]||
  !exact(w.WrapperPath,"compiler_generated_hand_abi_wrapper",w.WrapperSHA256)||
  !exact(w.HandPath,"user_owned_handwritten_source",w.HandSHA256){return fail("exact actual materialized wrapper and user-owned hand source")}
  wrappers[w.Declaration]=w;wrapperPaths[w.WrapperPath]=true
 }
 manual:=[]typedIROwnedArchivedRunnableOwnedHand{};seen:=map[string]bool{}
 for _,hand:=range r.carriers.Hand{
  source:=typedIROwnedArchivedRunnableDeclarationStable(hand.Source);spec,ok:=specs[source.ID];w:=wrappers[source.ID]
  actualSource:=sourceByFile[source.Package+"\x00"+source.GoFile]
  if !ok||seen[source.ID]||spec.Mode=="generated_method"||!typedIROwnedArchivedRunnableStableValid(source)||
  !typedIROwnedArchivedRunnableStableMatchesContract(source,spec)||hand.Descriptor.Declaration!=source.ID||
  hand.Descriptor.ABISHA256!=spec.ABISHA256||hand.Descriptor.Hand!=spec.Hand||
  w.Declaration!=source.ID||w.ABISHA256!=spec.ABISHA256||
  actualSource.RustPath==""||w.OriginalRustPath!=actualSource.RustPath||actualSource.GoSHA256!=source.GoSHA256||
  w.HandPath!="src/hand_operations.rs"||w.HandSHA256!=manifest.Resource.RustSHA256||
  hand.function==nil||r.program.Function(hand.function.Symbol)!=hand.function||hand.function.Instance==0||
  r.bindings.Graph.archiveCutObservation.seen[hand.function.Instance]!=source.ID{
   return fail("actual exact original manual declaration, checked ABI, wrapper and source ownership")
  }
  seen[source.ID]=true;manual=append(manual,typedIROwnedArchivedRunnableOwnedHand{source,spec,hand.Descriptor,w,physical[w.OriginalRustPath].SHA256})
 }
 expectedManual:=len(library.byID)
 if projected{
  expectedManual--
  lowerCount:=1
  if projectedGet{expectedManual--;lowerCount++}
  if projectedGetAppend{lowerCount++}
  if len(effectiveHand)!=expectedManual+lowerCount{return fail("exact effective retained and projected lower hand roster")}
 }
 if len(manual)==0||len(manual)!=len(wrappers)||len(manual)!=expectedManual{return fail("complete explicit selected hand declaration roster")}
 for path,row:=range physical{if row.Role=="compiler_generated_hand_abi_wrapper"&&!wrapperPaths[path]{return fail("unowned wrapper")}}
 generated:=[]typedIROwnedArchivedRunnableOwnedGenerated{};entry:=false
 for _,row:=range r.carriers.Generated{
  source:=typedIROwnedArchivedRunnableDeclarationStable(row);actualSource:=sourceByFile[source.Package+"\x00"+source.GoFile]
  if seen[source.ID]||!typedIROwnedArchivedRunnableStableValid(source)||actualSource.RustPath==""||actualSource.GoSHA256!=source.GoSHA256{
   return fail("actual ordinary generated declaration and counterpart ownership")
  }
  var selected *typedIROwnedV11AdapterSpec
  if spec,ok:=specs[source.ID];ok{
   if !typedIROwnedArchivedRunnableStableMatchesContract(source,spec){return fail("exact selected original declaration source")}
   if (projected&&source.ID==projection.Promoted)||(projectedGet&&source.ID==getProjection.Promoted){
    if spec.Mode=="generated_method"{return fail("projected promoted parent must replace a prior manual source contract")}
   }else{
    if spec.Mode!="generated_method"{return fail("selected generated source contract must remain generated")}
    copy:=spec;selected=&copy
   }
  }
  if wrappers[source.ID].Declaration!=""{return fail("generated declaration cannot own hand wrapper")}
  seen[source.ID]=true;entry=entry||source.ID==receipt.RunnableEntrySource
  generated=append(generated,typedIROwnedArchivedRunnableOwnedGenerated{source,selected,actualSource.RustPath,physical[actualSource.RustPath].SHA256})
 }
 for id:=range specs{if !seen[id]{return fail("missing actual selected original source contract")}}
 if !entry||len(generated)==0{return fail("actual generated entry declaration")}
 sort.Slice(manual,func(i,j int)bool{return manual[i].Source.ID<manual[j].Source.ID})
 sort.Slice(generated,func(i,j int)bool{return generated[i].Source.ID<generated[j].Source.ID})
 assets:=[]typedIROwnedArchivedRunnableOwnedAsset{};assetPaths:=map[string]bool{}
 asset:=func(input,module,digest,role string)error{
  path:="src/"+module+".rs"
  if !typedIRManualRelative(input,".rs")||!typedIROwnedLifecycleRustIdent(module)||assetPaths[path]||!exact(path,role,digest){return fail("exact separate user-owned handwritten asset")}
  assetPaths[path]=true;assets=append(assets,typedIROwnedArchivedRunnableOwnedAsset{role,input,module,path,digest,len(out[path])});return nil
 }
 for _,row:=range manifest.HandAssets{if e:=asset(row.RustFile,row.Module,row.RustSHA256,"user_owned_handwritten_source");e!=nil{return e}}
 for _,row:=range r.input.spec.StartupHandModules{
  if raw:=r.input.startupHand[row.RustFile];len(raw)==0||typedIRManualDigest(raw)!=row.RustSHA256||!bytes.Equal(raw,out["src/"+row.Module+".rs"]){return fail("actual explicit startup hand input/output bytes")}
  if e:=asset(row.RustFile,row.Module,row.RustSHA256,"user_owned_explicit_startup_hand_source");e!=nil{return e}
 }
 if len(r.input.startupHand)!=len(r.input.spec.StartupHandModules){return fail("complete explicit startup hand source assets")}
 for path,row:=range physical{if (row.Role=="user_owned_handwritten_source"||row.Role=="user_owned_explicit_startup_hand_source")&&!assetPaths[path]{return fail("unowned hand asset")}}
 sort.Slice(assets,func(i,j int)bool{return assets[i].RustPath<assets[j].RustPath})
 // CPU/other source-bound startup adapters preserve exact original
 // bodyless declaration/object and checked ABI/hand identity independently
 // of current IR/store IDs. Their final execution authority is the
 // separate sealed startup plan, not these source receipts.
 if r.boolStartup==nil||r.boolStartup.sourcePlan==nil||r.boolStartup.sourcePlan.program!=r.source||
 len(r.boolStartup.sourcePlan.Receipts)==0||len(r.boolStartup.Receipts)!=len(r.boolStartup.sourcePlan.Receipts){return fail("actual exact startup adapter source and IR proof roster")}
 startupAdapters:=append([]typedIRArchivedOwnedStartupAdapterReceipt(nil),r.boolStartup.sourcePlan.Receipts...)
 startupAssetsByInput:=map[string]typedIROwnedArchivedRunnableOwnedAsset{}
 for _,a:=range assets{if a.Ownership=="user_owned_explicit_startup_hand_source"{startupAssetsByInput[a.InputRustFile]=a}}
 startupSeen:=map[string]bool{}
 for _,a:=range startupAdapters{
  hand,ok:=startupAssetsByInput[a.Hand.RustFile]
  if a.Source.BodylessID==""||startupSeen[a.Source.BodylessID]||!ok||hand.SHA256!=a.Hand.RustSHA256||
   !typedIROwnedLifecycleRustIdent(a.Hand.RustSymbol){return fail("actual stable source/object/hand startup adapter contract")}
  startupSeen[a.Source.BodylessID]=true
 }
 sort.Slice(startupAdapters,func(i,j int)bool{return startupAdapters[i].Source.BodylessID<startupAdapters[j].Source.BodylessID})
 // Startup rows are current rendered Rust spans; their transient symbol/
 // instance IDs are never a stable reconciliation authority. The exact
 // independent input disposition digest binds all original roots.
 root:=out["src/main.rs"];lastEnd,lastIndex:=-1,-1
 startup:=append([]typedIROwnedArchivedRunnableStartupRustRow(nil),receipt.RunnableStartupRust...)
 if len(startup)==0{return fail("actual runnable startup schedule source spans")}
 for _,row:=range startup{
  if row.NativeIndex<0||row.NativeIndex<lastIndex||row.Package==""||row.Kind==""||row.Start<0||row.Start<lastEnd||row.End<=row.Start||row.End>len(root)||
  typedIRManualDigest(root[row.Start:row.End])!=row.SHA256{return fail("exact actual ordered original runnable startup Rust span")}
  lastEnd=row.End;lastIndex=row.NativeIndex
 }
 environment:=r.source.archiveSource.env
 if !typedIRDependencyCapsuleProfile(environment)||r.program.IntBits!=r.source.IntBits{return fail("actual frozen original checked Go profile")}
 compiler,e:=typedIRMaintenanceCompilerSHA();if e!=nil{return e};if !typedIRManualCanonicalDigest(compiler){return fail("exact running compiler digest")}
 sourceRaw,e:=json.Marshal(sources);if e!=nil{return e}
 archiveRaw,e:=json.Marshal(r.source.archiveSource.pin);if e!=nil{return e}
 proofRaw,e:=json.Marshal(actualStartupProof);if e!=nil{return e}
 nativeRaw,e:=json.Marshal(receipt.ArchiveNativeInputs);if e!=nil{return e};if len(receipt.ArchiveNativeInputs)==0{return fail("complete actual archive native source custody")}
 boolIRRaw,e:=json.Marshal(r.boolStartup.Receipts);if e!=nil{return e}
 ledger:=typedIROwnedArchivedRunnableOwnership{
  Schema:ledgerSchema,Status:ledgerStatus,
  CompilerSHA256:compiler,RequestSHA256:receipt.RequestSHA256,MaterialManifestSHA256:r.input.spec.MaterialManifestSHA256,
  ResourceManifestSHA256:receipt.ResourceManifestSHA256,LibraryManifestSHA256:typedIRManualDigest(library.raw),
  RegistrationManifestSHA256:typedIRManualDigest(r.input.combined.registrationRaw),NilCopyMaximum:receipt.NilCopyMaximum,ActualArchiveNativeInputSHA256:typedIRManualDigest(nativeRaw),StartupDispositionSHA256:r.input.spec.StartupDispositionSHA256,
  ActualStartupProofSHA256:typedIRManualDigest(proofRaw),ActualArchivePinSHA256:typedIRManualDigest(archiveRaw),
  CurrentSourceCensusSHA256:typedIRManualDigest(sourceRaw),SourceMappingSHA256:physical["go2rust-manifest.json"].SHA256,
  CargoManifestSHA256:receipt.CargoManifestSHA256,CargoLockSHA256:receipt.CargoLockSHA256,
  Profile:typedIROwnedArchivedRunnableOwnershipProfile{environment.GOOS,environment.GOARCH,environment.GOAMD64,environment.GOVERSION,environment.CGO_ENABLED,
   environment.GOFLAGS,environment.GOEXPERIMENT,environment.GO111MODULE,environment.GOFIPS140,environment.GODEBUG,r.program.IntBits},
  Resource:manifest.Resource,Child:manifest.Child,ErrorRoots:append([]typedIROwnedV7RootSpec(nil),manifest.ErrorRoots...),
  Hand:manual,Generated:generated,Assets:assets,StartupAdapters:startupAdapters,CurrentStartupBoolIRSHA256:typedIRManualDigest(boolIRRaw),SourceFiles:sources,StartupRust:startup,Entry:receipt.RunnableEntrySource,
  Root:receipt.RootPath,OriginalEntryRustSHA256:physical["src/main.rs"].SHA256,Files:files,
  ExcludedReceiptPaths:[]string{ledgerPath,primaryPath},
  Runnable:true,StartupAuthority:false,RustRuntimeExecuted:false,ImplicitPromotion:false,
 }
 if e:=r.input.recheck();e!=nil{return e}
 if e:=typedIROwnedV11RecheckSourceOnly(r.source.ownedV7,r.source);e!=nil{return e}
 if !typedIROwnedArchivedRunnableIRScope(r,r.program,r.bindings,r.source){return fail("different final actual runnable binding after ownership")}
  currentObserverOwnership:=typedIROwnedArchivedObserverOnlyOwnership{typedIROwnedArchivedRunnableOwnership:ledger,ObserverOnlyExperiment:true,
   ActiveSelectedStartupAuthority:true,OriginalUnenteredStartupExecuted:false,UniversalOriginalStartupEquivalence:false,
   StartupDispositionInputRole:"all_original_root_and_owner_identity_custody_only_unentered_startup_not_executed",
   OriginalSourceRootCount:observerActive+observerUnentered,ActiveSelectedSourceRootCount:observerActive,
   OriginalUnenteredSourceRootCount:observerUnentered,OriginalUnenteredOpaqueOwnerCount:observerOpaque,
   CanonicalActiveStockOperationOwnerCount:observerCanonicalOwners}
  if r.regeneration!=nil{
   if e:=typedIROwnedArchivedObserverOnlyReconcile(r,&currentObserverOwnership,receipt,out,roles);e!=nil{return e}
  }
 var ownership any=currentObserverOwnership
 if projected{
  parent,child,lower:=typedIROwnedArchivedRunnableDeclarationStable(*projection.promote),typedIROwnedArchivedRunnableDeclarationStable(*projection.target),typedIROwnedArchivedRunnableDeclarationStable(*projection.lower)
  if parent.ID!=projection.Promoted||child.ID!=projection.Generated||parent.ID==child.ID||parent.ID==lower.ID||child.ID==lower.ID||
   !typedIROwnedArchivedRunnableStableValid(lower)||seen[lower.ID]||wrappers[lower.ID].Declaration!=""||effectiveHand[lower.ID]!=projection.Lower||
   r.projectedLower.Descriptor!=projection.Lower||typedIROwnedArchivedRunnableDeclarationStable(r.projectedLower.Source)!=lower||
   r.projectedLower.function==nil||r.program.Function(r.projectedLower.function.Symbol)!=r.projectedLower.function||
   r.projectedLower.function.Instance==0||r.bindings.Graph.archiveCutObservation.seen[r.projectedLower.function.Instance]!=lower.ID||
   r.projected.Active.guard.frame==nil||r.projected.Active.projected.frame==nil||
   r.program.Function(r.projected.Active.guard.frame.Symbol)!=r.projected.Active.guard.frame||
   r.program.Function(r.projected.Active.projected.frame.Symbol)!=r.projected.Active.projected.frame||
   receipt.ProjectedOwnerRust.Function!=r.projected.Active.guard.frame.Instance||receipt.ProjectedChildRust.Function!=r.projected.Active.projected.frame.Instance||
   receipt.ProjectedChildRust.Lower!=r.projectedLower.function.Instance||receipt.ProjectedOwnerRust.Delegate!=receipt.ProjectedChildRust.Function||
   r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedOwnerRust.Function]!=""||
   r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedChildRust.Function]!=""{return fail("actual distinct field-only lower checked source and generated owner/child graph")}
  for _,m:=range manual{if effectiveHand[m.Source.ID]!=m.Descriptor{return fail("effective retained hand descriptor changed")}}
  prior,ok:=specs[parent.ID]
  if !ok||!typedIROwnedArchivedRunnableStableMatchesContract(parent,prior)||prior.Mode=="generated_method"||
   effectiveHand[parent.ID].Declaration!=""||effectiveHand[child.ID].Declaration!=""{
   return fail("promoted parent prior source contract is custody only, not executable hand")}
  generatedByID:=map[string]typedIROwnedArchivedRunnableOwnedGenerated{}
  for _,g:=range generated{generatedByID[g.Source.ID]=g}
  ownerRow,childRow:=generatedByID[parent.ID],generatedByID[child.ID]
  if ownerRow.Source!=parent||childRow.Source!=child||ownerRow.SelectedContract!=nil{return fail("actual generated promoted owner and projected child source rows")}
  spanOK:=func(row typedIROwnedArchivedRunnableOwnedGenerated,span *typedIRArchivedProjectedRustSpan,digest string)bool{
   raw:=out[span.Path]
   return span.Path==row.RustPath&&span.Start>=0&&span.End>span.Start&&span.End<=len(raw)&&typedIRManualDigest(raw[span.Start:span.End])==digest
  }
  if !spanOK(ownerRow,receipt.ProjectedOwnerRustSpan,receipt.ProjectedOwnerRust.RustSHA256)||!spanOK(childRow,receipt.ProjectedChildRustSpan,receipt.ProjectedChildRust.RustSHA256){return fail("actual emitted projected renderer byte spans in exact original source counterparts")}
  lowerRow:=sourceByFile[lower.Package+"\x00"+lower.GoFile]
  module:=projection.input.spec.HandProvider.Module
  handPath:="src/"+module+".rs"
  if !typedIROwnedLifecycleRustIdent(module)||lowerRow.RustPath==""||lowerRow.GoSHA256!=lower.GoSHA256||!exact(handPath,"user_owned_handwritten_source",manifest.Resource.RustSHA256){return fail("actual projected lower original counterpart and separate user hand asset")}
  if e:=projection.input.recheckDescriptor();e!=nil{return e}
  currentProjectedOwnership:=typedIROwnedArchivedProjectedMethodsOwnership{currentObserverOwnership,true,receipt.ProjectedOuterRequestSHA256,projection,prior,
   typedIROwnedArchivedProjectedLowerOwnership{lower,projection.Lower,r.projectedLower.Shell,lowerRow.RustPath,physical[lowerRow.RustPath].SHA256,handPath,manifest.Resource.RustSHA256,false},
   receipt.ProjectedOwnerRust,receipt.ProjectedChildRust,receipt.ProjectedOwnerRustSpan,receipt.ProjectedChildRustSpan}
  ownership=currentProjectedOwnership
  if projectedGet{
   getParent,getChild,getLower:=typedIROwnedArchivedRunnableDeclarationStable(*getProjection.promote),typedIROwnedArchivedRunnableDeclarationStable(*getProjection.target),typedIROwnedArchivedRunnableDeclarationStable(*getProjection.lower)
   identities:=map[string]bool{}
   for _,id:=range []string{parent.ID,child.ID,lower.ID,getParent.ID,getChild.ID,getLower.ID}{
    if id==""||identities[id]{return fail("six distinct actual Has/Get projected source declaration identities")};identities[id]=true
   }
   if getParent.ID!=getProjection.Promoted||getChild.ID!=getProjection.Generated||!typedIROwnedArchivedRunnableStableValid(getLower)||
    r.combined.getGuardIR==nil||r.combined.getChildIR==nil||r.combined.getGuardIR.frame==nil||r.combined.getChildIR.frame==nil||
    r.program.Function(r.combined.getGuardIR.frame.Symbol)!=r.combined.getGuardIR.frame||r.program.Function(r.combined.getChildIR.frame.Symbol)!=r.combined.getChildIR.frame||
    receipt.ProjectedGetOwnerRust.Function!=r.combined.getGuardIR.frame.Instance||receipt.ProjectedGetChildRust.Function!=r.combined.getChildIR.frame.Instance||
    receipt.ProjectedGetOwnerRust.Delegate!=receipt.ProjectedGetChildRust.Function||
    r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedGetOwnerRust.Function]!=""||r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedGetChildRust.Function]!=""{
    return fail("actual generated projected Get owner/child source/IR ownership")
   }
   if !projectedGetAppend{
   if getParent.ID!=getProjection.Promoted||getChild.ID!=getProjection.Generated||!typedIROwnedArchivedRunnableStableValid(getLower)||
    seen[getLower.ID]||wrappers[getLower.ID].Declaration!=""||effectiveHand[getLower.ID]!=getProjection.Lower||
    r.projectedGetLower.Descriptor!=getProjection.Lower||typedIROwnedArchivedRunnableDeclarationStable(r.projectedGetLower.Source)!=getLower||
    r.projectedGetLower.function==nil||r.program.Function(r.projectedGetLower.function.Symbol)!=r.projectedGetLower.function||
    r.projectedGetLower.function.Instance==0||r.bindings.Graph.archiveCutObservation.seen[r.projectedGetLower.function.Instance]!=getLower.ID||
    r.combined.getGuardIR==nil||r.combined.getChildIR==nil||r.combined.getGuardIR.frame==nil||r.combined.getChildIR.frame==nil||
    r.program.Function(r.combined.getGuardIR.frame.Symbol)!=r.combined.getGuardIR.frame||r.program.Function(r.combined.getChildIR.frame.Symbol)!=r.combined.getChildIR.frame||
    receipt.ProjectedGetOwnerRust.Function!=r.combined.getGuardIR.frame.Instance||receipt.ProjectedGetChildRust.Function!=r.combined.getChildIR.frame.Instance||
    receipt.ProjectedGetOwnerRust.Delegate!=receipt.ProjectedGetChildRust.Function||receipt.ProjectedGetChildRust.Lower!=r.projectedGetLower.function.Instance||
    r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedGetOwnerRust.Function]!=""||r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedGetChildRust.Function]!=""{
    return fail("actual distinct Get lower checked source and generated owner/child instance ownership")
   }
   }else if !seen[getLower.ID]||wrappers[getLower.ID].Declaration!=""||effectiveHand[getLower.ID].Declaration!=""||r.projectedGetLower!=nil||
    r.combined.getAppendIR==nil||r.combined.getAppendIR.frame==nil||r.combined.getAppendIR.LookupTuple==nil||r.combined.getAppendIR.PointerTail==nil||r.program.Function(r.combined.getAppendIR.frame.Symbol)!=r.combined.getAppendIR.frame||
    receipt.ProjectedGetChildRust.Lower!=r.combined.getAppendIR.frame.Instance||r.bindings.Graph.archiveCutObservation.seen[receipt.ProjectedGetChildRust.Lower]!=""{
    return fail("actual promoted prior nil-only lower now generated exact GetAppend frame")
   }
   priorGet,ok:=specs[getParent.ID]
   if !ok||!typedIROwnedArchivedRunnableStableMatchesContract(getParent,priorGet)||priorGet.Mode=="generated_method"||
    effectiveHand[getParent.ID].Declaration!=""||effectiveHand[getChild.ID].Declaration!=""{
    return fail("promoted Get parent prior source contract is custody only")
   }
   getOwnerRow,getChildRow:=generatedByID[getParent.ID],generatedByID[getChild.ID]
   if getOwnerRow.Source!=getParent||getChildRow.Source!=getChild||getOwnerRow.SelectedContract!=nil||
    !spanOK(getOwnerRow,receipt.ProjectedGetOwnerRustSpan,receipt.ProjectedGetOwnerRust.RustSHA256)||
    !spanOK(getChildRow,receipt.ProjectedGetChildRustSpan,receipt.ProjectedGetChildRust.RustSHA256){
    return fail("actual generated projected Get owner/child source rows and exact rendered fragment spans")
   }
   spans:=[]*typedIRArchivedProjectedRustSpan{receipt.ProjectedOwnerRustSpan,receipt.ProjectedChildRustSpan,receipt.ProjectedGetOwnerRustSpan,receipt.ProjectedGetChildRustSpan}
   for i,x:=range spans{for _,y:=range spans[i+1:]{if x.Path==y.Path&&x.Start<y.End&&y.Start<x.End{return fail("distinct nonoverlapping actual projected method spans")}}}
   if !projectedGetAppend{
   childSpan:=receipt.ProjectedGetChildRustSpan;childBytes:=out[childSpan.Path][childSpan.Start:childSpan.End];renderer:=receipt.ProjectedGetChildRust
   if !typedIROwnedLifecycleRustIdent(renderer.LowerAdapter)||renderer.LowerAdapterRustBytes<=0||renderer.LowerAdapterRustBytes>=len(childBytes)||
    typedIRManualDigest(childBytes[:renderer.LowerAdapterRustBytes])!=renderer.LowerAdapterRustSHA256||
    renderer.ValueMaximum!=getProjection.ValueMaximum||renderer.ValueMaximum<=0||
    !exact("src/go_native_nil_copy_classes.rs","compiler_runtime",renderer.CapacityClassSHA256){
    return fail("actual emitted private nil-only GetAppend adapter prefix and selected byte/capacity proof")
   }
   getLowerRow:=sourceByFile[getLower.Package+"\x00"+getLower.GoFile]
   getModule:=getProjection.input.spec.HandProvider.Module;getHandPath:="src/"+getModule+".rs"
   if !typedIROwnedLifecycleRustIdent(getModule)||getLowerRow.RustPath==""||getLowerRow.GoSHA256!=getLower.GoSHA256||
    !exact(getHandPath,"user_owned_handwritten_source",manifest.Resource.RustSHA256){
    return fail("actual projected Get lower original source counterpart and separate hand asset")
   }
   if e:=getProjection.input.recheckDescriptor();e!=nil{return e}
   ownership=typedIROwnedArchivedProjectedGetOwnership{currentProjectedOwnership,true,receipt.ProjectedGetOuterRequestSHA256,getProjection,priorGet,
    typedIROwnedArchivedProjectedGetLowerOwnership{getLower,getProjection.Lower,r.projectedGetLower.Shell,getLowerRow.RustPath,physical[getLowerRow.RustPath].SHA256,
     getHandPath,manifest.Resource.RustSHA256,false,true,renderer.LowerAdapter,renderer.LowerAdapterRustSHA256,renderer.LowerAdapterRustBytes,
     renderer.ValueMaximum,renderer.CapacityClassSHA256},
    receipt.ProjectedGetOwnerRust,renderer,receipt.ProjectedGetOwnerRustSpan,receipt.ProjectedGetChildRustSpan}
   }else{
    whole:=r.combined.getAppendIR;rendered:=receipt.ProjectedGetAppendRust;getRenderer:=receipt.ProjectedGetChildRust
    appendSource,statsSource,lookupSource,pointerSource:=typedIROwnedArchivedRunnableDeclarationStable(*appendProjection.generated),typedIROwnedArchivedRunnableDeclarationStable(*appendProjection.stats),typedIROwnedArchivedRunnableDeclarationStable(*appendProjection.lookup),typedIROwnedArchivedRunnableDeclarationStable(*appendProjection.pointer)
    if appendSource!=getLower||appendSource.ID!=appendProjection.Generated||statsSource.ID!=appendProjection.Stats||
     lookupSource.ID!=appendProjection.Lookup.Declaration||pointerSource.ID!=appendProjection.Pointer.Declaration||
     appendProjection.PriorLower!=getProjection.Lower||appendProjection.SourceAuthority||whole.SourceAuthority||
     !typedIROwnedArchivedRunnableStableValid(lookupSource)||!typedIROwnedArchivedRunnableStableValid(pointerSource)||
     !typedIROwnedArchivedRunnableStableValid(statsSource)||!seen[statsSource.ID]||wrappers[statsSource.ID].Declaration!=""||effectiveHand[statsSource.ID].Declaration!=""{
     return fail("actual generated GetAppend prior lower custody and exact source lookup/pointer/stats identities")
    }
    for _,id:=range []string{lookupSource.ID,pointerSource.ID,statsSource.ID}{if id==""||identities[id]{return fail("nine distinct actual projected Has/Get/GetAppend declaration identities")};identities[id]=true}
    if !getRenderer.ActualGeneratedLower||getRenderer.LowerAdapter!=""||getRenderer.LowerAdapterRustSHA256!=""||getRenderer.LowerAdapterRustBytes!=0||
     rendered.Function!=whole.frame.Instance||rendered.Function!=getRenderer.Lower||rendered.Stats!=whole.Stats||rendered.Stats==0||
     rendered.Lookup!=whole.LookupTuple.Method.Target||rendered.Pointer!=whole.PointerTail.Method.Target||
     !rendered.WitnessPrivate||rendered.ValueMaximum!=appendProjection.ValueMaximum||rendered.ValueMaximum!=getRenderer.ValueMaximum||
     len(rendered.ResultTypes)!=6||r.bindings.Graph.archiveCutObservation.seen[rendered.Function]!=""||r.bindings.Graph.archiveCutObservation.seen[rendered.Stats]!=""||
     !exact("src/go_native_nil_copy_classes.rs","compiler_runtime",getRenderer.CapacityClassSHA256){
     return fail("actual generated GetAppend renderer and direct generated lower call, no old collapsed adapter")
    }
    appendRow,statsRow:=generatedByID[appendSource.ID],generatedByID[statsSource.ID]
    if appendRow.Source!=appendSource||statsRow.Source!=statsSource||
     !spanOK(appendRow,receipt.ProjectedGetAppendRustSpan,rendered.RustSHA256)||
     !spanOK(statsRow,receipt.ProjectedGetAppendStatsRustSpan,receipt.ProjectedGetAppendStatsRustSHA256){
     return fail("actual generated GetAppend and disabled stats source counterparts and rendered spans")
    }
    spans=append(spans,receipt.ProjectedGetAppendRustSpan,receipt.ProjectedGetAppendStatsRustSpan)
    for i,x:=range spans{for _,y:=range spans[i+1:]{if x.Path==y.Path&&x.Start<y.End&&y.Start<x.End{return fail("distinct nonoverlapping actual generated Has/Get/GetAppend/stats spans")}}}
    getAppendModule:=appendProjection.input.spec.HandProvider.Module;getAppendHandPath:="src/"+getAppendModule+".rs"
    if !typedIROwnedLifecycleRustIdent(getAppendModule)||!exact(getAppendHandPath,"user_owned_handwritten_source",manifest.Resource.RustSHA256){return fail("actual new separate raw GetAppend hand source asset")}
    lowerOwnership:=func(source typedIROwnedArchivedRunnableStableDeclaration,descriptor typedIROwnedArchiveLibraryOperation,bound *typedIROwnedArchiveLibraryBoundHand,target IRInstanceID)(typedIROwnedArchivedProjectedGetAppendLowerOwnership,error){
     row:=sourceByFile[source.Package+"\x00"+source.GoFile]
     if seen[source.ID]||wrappers[source.ID].Declaration!=""||effectiveHand[source.ID]!=descriptor||bound==nil||
      bound.Descriptor!=descriptor||typedIROwnedArchivedRunnableDeclarationStable(bound.Source)!=source||bound.function==nil||
      r.program.Function(bound.function.Symbol)!=bound.function||bound.function.Instance!=target||target==0||
      r.bindings.Graph.archiveCutObservation.seen[target]!=source.ID||row.RustPath==""||row.GoSHA256!=source.GoSHA256{
      return typedIROwnedArchivedProjectedGetAppendLowerOwnership{},fail("actual separate selected raw lower checked source, shell and original counterpart")
     }
     return typedIROwnedArchivedProjectedGetAppendLowerOwnership{source,descriptor,bound.Shell,row.RustPath,physical[row.RustPath].SHA256,getAppendHandPath,manifest.Resource.RustSHA256,false,true},nil
    }
    lookupOwned,e:=lowerOwnership(lookupSource,appendProjection.Lookup,r.projectedGetAppendLookup,rendered.Lookup);if e!=nil{return e}
    var pointerOwned *typedIROwnedArchivedProjectedGetAppendLowerOwnership
    if !projectedPointerAppend{actual,e:=lowerOwnership(pointerSource,appendProjection.Pointer,r.projectedGetAppendPointer,rendered.Pointer);if e!=nil{return e};pointerOwned=&actual}
    if e:=getProjection.input.recheckDescriptor();e!=nil{return e};if e:=appendProjection.input.recheckDescriptor();e!=nil{return e}
    appendOwnership:=typedIROwnedArchivedProjectedGetAppendOwnership{currentProjectedOwnership,true,receipt.ProjectedGetOuterRequestSHA256,getProjection,priorGet,
     receipt.ProjectedGetOwnerRust,getRenderer,receipt.ProjectedGetOwnerRustSpan,receipt.ProjectedGetChildRustSpan,true,receipt.ProjectedGetAppendOuterRequestSHA256,
     appendProjection,appendProjection.PriorLower,lookupOwned,pointerOwned,rendered,receipt.ProjectedGetAppendRustSpan,receipt.ProjectedGetAppendStatsRustSHA256,
     receipt.ProjectedGetAppendStatsRustSpan,getRenderer.CapacityClassSHA256}
    ownership=appendOwnership
    if projectedPointerAppend{
     pointerIR,pointerActive,pointerRust:=r.combined.pointerAppendIR,r.combined.pointerAppendActive,receipt.ProjectedPointerAppendRust
     generatedPointer,providerSource,pointerStats:=typedIROwnedArchivedRunnableDeclarationStable(*pointerProjection.generated),typedIROwnedArchivedRunnableDeclarationStable(*pointerProjection.provider),typedIROwnedArchivedRunnableDeclarationStable(*pointerProjection.stats)
     if generatedPointer!=pointerSource||generatedPointer.ID!=pointerProjection.Generated||providerSource.ID!=pointerProjection.Provider.Declaration||
      pointerStats.ID!=pointerProjection.Stats||pointerProjection.PriorLower!=appendProjection.Pointer||
      !typedIROwnedArchivedRunnableStableValid(providerSource)||!typedIROwnedArchivedRunnableStableValid(pointerStats)||
      !seen[generatedPointer.ID]||!seen[pointerStats.ID]||wrappers[generatedPointer.ID].Declaration!=""||wrappers[pointerStats.ID].Declaration!=""||
      effectiveHand[generatedPointer.ID].Declaration!=""||effectiveHand[pointerStats.ID].Declaration!=""||pointerOwned!=nil{
      return fail("actual generated pointer helper, disabled pointer stats, prior selected lower custody and concrete provider source identities")
     }
     for _,id:=range []string{providerSource.ID,pointerStats.ID}{if id==""||identities[id]{return fail("eleven distinct actual projected Has/Get/GetAppend/pointer declaration identities")};identities[id]=true}
     if !rendered.ActualGeneratedPointerLower||pointerIR.frame==nil||pointerRust.Instance!=pointerIR.frame.Instance||pointerRust.Instance!=rendered.Pointer||
      pointerRust.Stats!=pointerIR.Stats||pointerRust.Stats==0||!pointerRust.WitnessPrivate||!pointerRust.ConditionalOnly||
      pointerIR.SourceAuthority||pointerIR.Facts==nil||pointerIR.Facts.SourceAuthority||!pointerIR.Facts.ConditionalOnly||
      pointerRust.ProviderSymbol!=pointerIR.ProviderSymbol||pointerRust.ProviderSymbol!=pointerActive.InterfaceSymbol||
      !reflect.DeepEqual(pointerRust.ProviderCall,pointerIR.ProviderCall)||!reflect.DeepEqual(pointerRust.ProviderCall,pointerActive.ProviderCall)||
      !reflect.DeepEqual(pointerRust.Reached,pointerIR.Facts.Reachable)||!reflect.DeepEqual(pointerRust.Unsupported,pointerIR.Facts.Infeasible)||
      pointerActive.Caller!=pointerRust.Instance||pointerActive.ConcreteProvider==0||pointerActive.Stats!=pointerRust.Stats||pointerActive.proof!=pointerIR||pointerActive.plan!=pointerProjection||
      r.bindings.Graph.archiveCutObservation.seen[pointerRust.Instance]!=""||r.bindings.Graph.archiveCutObservation.seen[pointerRust.Stats]!=""||
      pointerProjection.ValueMaximum!=rendered.ValueMaximum{
      return fail("actual generated conditional pointer helper renderer and exact active concrete interface target")
     }
     // InactiveCalls includes both alternative dynamic sites and the
     // original disabled statistics calls in those infeasible CFG blocks.
     // Preserve the complete actual checked token, but count only its
     // distinct interface sites for the exact three-alternative proof.
     inactivePoints:=map[typedIRStaticCallablePosition]bool{}
     inactiveDynamic:=0
     for _,point:=range pointerActive.InactiveCalls{
      pos:=typedIRStaticCallablePosition{point.Block,point.Instruction}
      if inactivePoints[pos]||point.Block==0||int(point.Block)>=len(pointerIR.frame.Blocks)||
       point.Instruction<0||point.Instruction>=len(pointerIR.frame.Blocks[point.Block].Instrs){
       return fail("actual unique inactive pointer append call points")
      }
      instr:=pointerIR.frame.Blocks[point.Block].Instrs[point.Instruction]
      if instr.Span!=point.Span||!pointerActive.isInactiveInstruction(pointerIR.frame,point.Block,point.Instruction,instr){
       return fail("actual inactive pointer append instruction/span token")
      }
      if instr.Op==IRCallInterface{
       if instr.Instance!=0||instr.Callee!=0||instr.Symbol==0{return fail("actual inactive interface alternative")}
       inactiveDynamic++
      }else if instr.Op!=IRCall||instr.Instance!=pointerActive.Stats||instr.Symbol!=r.bindings.functions[pointerActive.Stats]||instr.Callee!=0{
       return fail("actual inactive direct original statistics call")
      }
      inactivePoints[pos]=true
     }
     for _,bb:=range pointerIR.frame.Blocks[1:]{for j,instr:=range bb.Instrs{
      if (instr.Op==IRCall||instr.Op==IRCallInterface)&&pointerActive.isInactiveInstruction(pointerIR.frame,bb.ID,j,instr)&&!inactivePoints[typedIRStaticCallablePosition{bb.ID,j}]{
       return fail("complete actual inactive pointer append call token")
      }
     }}
     if inactiveDynamic!=3{return fail("exact three inactive original interface alternative sites")}
     pointerRow,pointerStatsRow:=generatedByID[generatedPointer.ID],generatedByID[pointerStats.ID]
     if pointerRow.Source!=generatedPointer||pointerStatsRow.Source!=pointerStats||
      !spanOK(pointerRow,receipt.ProjectedPointerAppendRustSpan,pointerRust.RustSHA256)||
      !spanOK(pointerStatsRow,receipt.ProjectedPointerAppendStatsRustSpan,receipt.ProjectedPointerAppendStatsRustSHA256){
      return fail("actual generated original pointer helper and disabled stats source counterparts and renderer spans")
     }
     spans=append(spans,receipt.ProjectedPointerAppendRustSpan,receipt.ProjectedPointerAppendStatsRustSpan)
     for i,x:=range spans{for _,y:=range spans[i+1:]{if x.Path==y.Path&&x.Start<y.End&&y.Start<x.End{return fail("distinct nonoverlapping actual generated Has/Get/GetAppend/pointer/stats spans")}}}
     providerOwned,e:=lowerOwnership(providerSource,pointerProjection.Provider,r.projectedPointerAppendProvider,pointerActive.ConcreteProvider);if e!=nil{return e}
     if e:=pointerProjection.input.recheckDescriptor();e!=nil{return e}
     ownership=typedIROwnedArchivedProjectedPointerAppendOwnership{appendOwnership,true,receipt.ProjectedPointerAppendOuterRequestSHA256,pointerProjection,
      pointerProjection.PriorLower,providerOwned,pointerRust,receipt.ProjectedPointerAppendRustSpan,receipt.ProjectedPointerAppendStatsRustSHA256,receipt.ProjectedPointerAppendStatsRustSpan}
    }
   }

  }
 }
 encoded,e:=json.MarshalIndent(ownership,"","  ");if e!=nil{return e}
 out[ledgerPath]=append(encoded,'\n')
 roles[ledgerPath]=ledgerRole
 return nil
}
