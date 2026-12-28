package compiler

// This report is the source-admission census of one actual selected
// ordinary archive command. It is not a Go typed graph, IR coverage,
// native provider approval, or a set of manual replacement candidates.
// Each source owner is examined at most once in this transaction; a
// failed module blocks its own package-source proof, not other modules
// or selected Go-list metadata. The normal first refusal remains exact.
type typedIRArchiveAdmissionModule struct{
    Path string `json:"path"`
    Version string `json:"version"`
    Language string `json:"language"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    ArchiveH1 string `json:"archive_h1,omitempty"`
    GoModSHA256 string `json:"go_mod_sha256,omitempty"`
    Manifest *typedIRArchiveDonorManifestReceipt `json:"manifest,omitempty"`
}
type typedIRArchiveAdmissionPackage struct{
    Package string `json:"package"`
    Module string `json:"module"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    GoFiles []string `json:"go_files"`
    CompiledGoFiles []string `json:"compiled_go_files"`
    IgnoredGoFiles []string `json:"ignored_go_files"`
    TestGoFiles []string `json:"test_go_files"`
    XTestGoFiles []string `json:"xtest_go_files"`
    Foreign map[string][]string `json:"selected_foreign_metadata,omitempty"`
}
type typedIRArchiveAdmissionReport struct{
    Schema string `json:"schema"`
    Input typedIRArchivedGraphPin `json:"selected_source_input"`
    Modules []typedIRArchiveAdmissionModule `json:"modules"`
    Packages []typedIRArchiveAdmissionPackage `json:"packages"`
    NormalFailure string `json:"normal_failure"`
    Complete bool `json:"source_preflight_complete"`
    ArchiveModuleLimit int `json:"archive_module_limit,omitempty"`
    SelectedPackageRows int `json:"selected_package_rows,omitempty"`
    ExternalModulePins int `json:"external_module_pins,omitempty"`
    ExternalPackageRows int `json:"external_package_rows,omitempty"`
    TypecheckStarted bool `json:"typecheck_started"`
    DiagnosticCensusOnly bool `json:"diagnostic_census_only,omitempty"`
    DiagnosticFocus string `json:"diagnostic_focus,omitempty"`
    DiagnosticFocusCutsOnly bool `json:"diagnostic_focus_cuts_only,omitempty"`
    DiagnosticFocusClosure string `json:"diagnostic_focus_closure,omitempty"`
    DiagnosticFocusClosureLocalIR bool `json:"diagnostic_focus_closure_local_ir,omitempty"`
    DiagnosticFocusClosureFragmentProfile string `json:"diagnostic_focus_closure_fragment_profile,omitempty"`
    DiagnosticFocusCutFragment bool `json:"diagnostic_focus_cut_fragment,omitempty"`
    DiagnosticFocusCutLocalIR bool `json:"diagnostic_focus_cut_local_ir,omitempty"`
    DiagnosticFocusCutsOnlyStop bool `json:"diagnostic_focus_cuts_only_stop,omitempty"`
    DiagnosticLocalBody bool `json:"diagnostic_local_body,omitempty"`
    DiagnosticLocalFragment bool `json:"diagnostic_local_fragment,omitempty"`
    DiagnosticLocalFragmentAppendProfile string `json:"diagnostic_local_fragment_append_profile,omitempty"`
    DiagnosticFragmentOnlyStop bool `json:"diagnostic_fragment_only_stop,omitempty"`
    DiagnosticCheckedSource *typedIRArchiveDiagnosticCheckedSource `json:"diagnostic_checked_source,omitempty"`
    OwnedSourcePolicy string `json:"owned_source_policy,omitempty"`
    OwnedSourceNativeInputs []typedIRArchivedOwnedNativePackage `json:"owned_source_native_inputs,omitempty"`
    OwnedStartupCandidates *typedIRArchivedOwnedStartupCandidateReport `json:"owned_startup_candidates,omitempty"`
    OwnedStartupCandidateFailure string `json:"owned_startup_candidate_failure,omitempty"`
}
func(a *typedIRArchiveAdmissionReport) start(pin typedIRArchivedGraphPin){
    if a==nil{return}
    a.Schema="go2rust-archive-source-admission/v1"
    a.Input=pin
    a.Modules=[]typedIRArchiveAdmissionModule{}
    a.Packages=[]typedIRArchiveAdmissionPackage{}
}
func(a *typedIRArchiveAdmissionReport) module(pin typedIRArchivedModulePin,snapshot *typedIRArchivedModuleSnapshot,err error){
    if a==nil{return}
    row:=typedIRArchiveAdmissionModule{Path:pin.Path,Version:pin.Version,Language:pin.Language,Status:"manifest_authenticated"}
    if snapshot!=nil{
        row.ArchiveH1=snapshot.archiveH1;row.GoModSHA256=snapshot.modSHA;row.Manifest=snapshot.manifest
    }
    if err!=nil{row.Status="refused";row.Failure=err.Error()}
    a.Modules=append(a.Modules,row)
}
func(a *typedIRArchiveAdmissionReport) pkg(row typedIRSelectedListPackage,status string,err error){
    if a==nil{return}
    p:=row.GoPackage
    // These are the actual selected Go driver metadata, not an assertion
    // that a native file or embed payload has passed a source/body gate.
    foreign:=map[string][]string{}
    for _,value:=range []struct{key string; names []string}{
        {"CgoFiles",p.CgoFiles},{"SFiles",p.SFiles},{"CFiles",p.CFiles},{"CXXFiles",p.CXXFiles},
        {"MFiles",p.MFiles},{"HFiles",p.HFiles},{"FFiles",p.FFiles},{"SwigFiles",p.SwigFiles},
        {"SwigCXXFiles",p.SwigCXXFiles},{"SysoFiles",p.SysoFiles},{"EmbedFiles",p.EmbedFiles},
        {"EmbedPatterns",p.EmbedPatterns},{"IgnoredOtherFiles",p.IgnoredOtherFiles},
    }{
        if len(value.names)!=0{foreign[value.key]=append([]string(nil),value.names...)}
    }
    item:=typedIRArchiveAdmissionPackage{Package:p.ImportPath,Module:p.Module.Path,Status:status,
        GoFiles:append([]string{},p.GoFiles...),CompiledGoFiles:append([]string{},row.CompiledGoFiles...),
        IgnoredGoFiles:append([]string{},p.IgnoredGoFiles...),TestGoFiles:append([]string{},p.TestGoFiles...),
        XTestGoFiles:append([]string{},p.XTestGoFiles...),Foreign:foreign}
    if err!=nil{item.Failure=err.Error()}
    a.Packages=append(a.Packages,item)
}

// One explicit internal opt-in route. Omitted route retains the prior
// ordinary checked source census, and the local fragment append profile
// remains independently gated by its existing proof.
type typedIRArchiveFocusRoute struct {
    AppendProfile string
    ClosureOffset string
    ClosureLocalIR bool
    ClosureFragmentProfile string
    closureProfile *typedIRGoEnvironment // actual checked archive environment only
    RootCutsOnly,RootCutLocalIR,RootCutFragment bool
}
func(a *typedIRArchiveAdmissionReport) focusRoute()typedIRArchiveFocusRoute{
    return typedIRArchiveFocusRoute{AppendProfile:a.DiagnosticLocalFragmentAppendProfile,ClosureOffset:a.DiagnosticFocusClosure,ClosureLocalIR:a.DiagnosticFocusClosureLocalIR,ClosureFragmentProfile:a.DiagnosticFocusClosureFragmentProfile,
        RootCutsOnly:a.DiagnosticFocusCutsOnly,RootCutLocalIR:a.DiagnosticFocusCutLocalIR,RootCutFragment:a.DiagnosticFocusCutFragment}
}
