package compiler

// Original startup identity custody for the explicit observer-only
// archived experiment. Historical v1/v2 descriptor bytes remain
// accepted only as exact root/opaque identities and prior input
// metadata. This file has NO strict startup binder, effect contractor,
// provider preparation, or executable proof seal. The public strict
// runnable request is not admitted on this integrated route.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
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
    OwnershipContract json.RawMessage `json:"checked_explicit_ownership_contract,omitempty"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
}
type typedIROwnedArchivedRunnableOpaqueReceipt struct {
    Spec typedIROwnedArchivedRunnableOpaqueSpec `json:"opaque_owner_disposition"`
    LocalSource typedIROwnedArchivedStockLocalSourceReceipt `json:"actual_local_source_evidence"`
    OwnershipContract json.RawMessage `json:"checked_explicit_ownership_contract,omitempty"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
}

// Historical runtime process profile fields are retained solely for
// exact prior physical descriptor/file custody. They provide no
// language-runtime startup ownership or effect/operation grant.
const typedIROwnedArchivedLanguageRuntimeProfileSchema="go2rust-bounded-language-runtime-bootstrap-profile/v1"
type typedIROwnedArchivedLanguageRuntimeProfileSpec struct{
    Schema string `json:"schema"`
    NativeResultFile string `json:"native_reference_result_file"`
    NativeResultSHA string `json:"native_reference_result_sha256"`
    NativeProcessReceiptFile string `json:"native_reference_process_receipt_file"`
    NativeProcessReceiptSHA string `json:"native_reference_process_receipt_sha256"`
    RustProcessEnvironmentPolicy string `json:"rust_process_environment_policy"`
}

// The optional older primary-receipt field can be decoded solely to
// reject its presence in an observer-only prior receipt. No active
// code constructs or seals this historical strict ownership shape.
// The RawMessage ownership fields above are always nil in a newly
// emitted observer-only receipt; any supplied nonnil historical
// contract is rejected by the observer-only prior reader.
type typedIROwnedArchivedRunnableStartupDispositionPlan struct {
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

