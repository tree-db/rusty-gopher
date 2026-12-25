package compiler

// Held explicit bounded language-runtime bootstrap replacement contract.
// This is not Go runtime equivalence: exact original native language
// runtime owner/dependency closure, retained physical source/export and
// known closed process profile, no actual entered generated observer of
// replaced runtime state, exact current compiled Rust support and hand
// ABI/assets. Arbitrary library/host initialization effects remain
// separate original rows. Actual final Go-free runtime parity is
// required by the independent host, not inferred from this contract.
import(
    "encoding/json"
    "bytes"
    "io"
    "fmt"
    "path/filepath"
    "reflect"
    "sort"
)

const typedIROwnedArchivedLanguageRuntimeProfileSchema="go2rust-bounded-language-runtime-bootstrap-profile/v1"
type typedIROwnedArchivedLanguageRuntimeProfileSpec struct{
    Schema string `json:"schema"`
    NativeResultFile string `json:"native_reference_result_file"`
    NativeResultSHA string `json:"native_reference_result_sha256"`
    NativeProcessReceiptFile string `json:"native_reference_process_receipt_file"`
    NativeProcessReceiptSHA string `json:"native_reference_process_receipt_sha256"`
    RustProcessEnvironmentPolicy string `json:"rust_process_environment_policy"`
}
type typedIROwnedArchivedLanguageRuntimeNativeRecord struct{
    Path string `json:"path"`
    Bytes int64 `json:"bytes"`
    SHA string `json:"sha256"`
}
type typedIROwnedArchivedLanguageRuntimeClosureOwner struct{
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    NativeExportSHA string `json:"actual_retained_selected_export_sha256,omitempty"`
    PhysicalSourceFiles []typedIROwnedArchivedRetainedStockSnapshotFile `json:"actual_retained_physical_source_files"`
    DirectDependencies []string `json:"actual_selected_original_direct_dependencies"`
}
type typedIROwnedArchivedLanguageRuntimeBootstrapContract struct{
    Schema string `json:"schema"`
    Scope string `json:"scope"`
    NativeResultSHA string `json:"native_result_sha256"`
    NativeProcessReceiptSHA string `json:"native_process_receipt_sha256"`
    NativeSourceSnapshotSHA string `json:"native_source_snapshot_sha256"`
    NativeBinary typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"native_binary"`
    NativeStdout typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"native_stdout"`
    NativeStderr typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"native_stderr"`
    NativeEffectiveGoProfile map[string]string `json:"actual_native_effective_go_profile"`
    NativeProcessEnvironment map[string]string `json:"actual_native_closed_process_environment"`
    RustProcessEnvironmentPolicy string `json:"rust_process_environment_policy"`
    CompilerSHA string `json:"actual_compiler_with_generated_rust_runtime_sha256"`
    ActualRuntimeOwner string `json:"actual_language_runtime_owner"`
    Closure []typedIROwnedArchivedLanguageRuntimeClosureOwner `json:"actual_original_runtime_dependency_first_owners"`
    ScopeRequiresActualRuntimeAcceptance bool `json:"actual_runtime_acceptance_required"`
}
func typedIROwnedArchivedLanguageRuntimeBootstrapFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    inputs *typedIROwnedArchiveRunnableInputs,spec *typedIROwnedArchivedLanguageRuntimeProfileSpec,
    active *typedIROwnedArchivedRunnableActiveOpaqueObservers,externalOwners map[string]bool)(*typedIROwnedArchivedLanguageRuntimeBootstrapContract,error){
    fail:=func(reason string)(*typedIROwnedArchivedLanguageRuntimeBootstrapContract,error){return nil,fmt.Errorf("unproved bounded language runtime bootstrap ownership: %s",reason)}
    if source==nil||observed==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.candidate==nil||
        observed.OpaqueSource==nil||inputs==nil||inputs.combined==nil||inputs.combined.spec==nil||spec==nil||active==nil||
        spec.Schema!=typedIROwnedArchivedLanguageRuntimeProfileSchema||spec.RustProcessEnvironmentPolicy!="closed-go-free-path-empty-isolated-home-tmp-c-utc/v1"||
        !typedIRManualRelative(spec.NativeResultFile,".json")||filepath.Base(spec.NativeResultFile)!=spec.NativeResultFile||
        !typedIRManualRelative(spec.NativeProcessReceiptFile,".json")||filepath.Base(spec.NativeProcessReceiptFile)!=spec.NativeProcessReceiptFile||
        spec.NativeResultFile==spec.NativeProcessReceiptFile||!typedIRManualCanonicalDigest(spec.NativeResultSHA)||
        !typedIRManualCanonicalDigest(spec.NativeProcessReceiptSHA){return fail("explicit exact native and current runtime process profile")}
    p,b,q:=observed.Dynamic.IR.scratch,observed.Dynamic.IR.bindings,observed.Dynamic.planner
    if p==nil||b==nil||q==nil||typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=q||p.StockProfile==nil||
        p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
        observed.candidate.program!=p||observed.candidate.source!=source||observed.candidate.bindings!=b{return fail("actual exact combined generated/retained registry and Go host source profile")}
    if err:=inputs.recheck();err!=nil{return nil,err}
    resultRaw,resultPath,err:=typedIROwnedArchiveLibraryReadFile(inputs.root,spec.NativeResultFile,spec.NativeResultSHA);if err!=nil{return nil,err}
    receiptRaw,receiptPath,err:=typedIROwnedArchiveLibraryReadFile(inputs.root,spec.NativeProcessReceiptFile,spec.NativeProcessReceiptSHA);if err!=nil{return nil,err}
    if !bytes.Equal(resultRaw,inputs.runtimeResult)||!bytes.Equal(receiptRaw,inputs.runtimeReceipt)||
        resultPath!=inputs.runtimeResultPath||receiptPath!=inputs.runtimeReceiptPath{return fail("same exact captured physical runtime profile inputs")}
    // Decode exact original retained process receipt fields and native
    // summary. Their bytes are independently authenticated as the
    // historical artifact by the host; a caller-supplied digest alone
    // cannot qualify actual original native execution.
    var native struct{
        Schema string `json:"schema"`
        Status string `json:"status"`
        NativeReference typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"native_reference"`
        SourceSnapshot typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"source_snapshot"`
        NativeStdout typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"native_stdout"`
        NativeStderr typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"native_stderr"`
        NativeRuns int `json:"actual_native_full_reader_run_count"`
        DatabaseOpen bool `json:"actual_database_open"`
        PriorNativeReplay bool `json:"prior_native_reexecution"`
        RustTranslation bool `json:"rust_translation"`
    }
    var process struct{
        Schema string `json:"schema"`
        Binary typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"binary"`
        Root string `json:"root"`
        Cwd string `json:"process_cwd"`
        EffectiveGoProfile map[string]string `json:"effective_go_profile"`
        Environment map[string]string `json:"process_environment"`
        Stdout typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"stdout"`
        Stderr typedIROwnedArchivedLanguageRuntimeNativeRecord `json:"stderr"`
        Exit *int `json:"exit"`
    }
    for _,raw:=range [][]byte{resultRaw,receiptRaw}{d:=json.NewDecoder(bytes.NewReader(raw));if err:=typedIRManualJSONValue(d);err!=nil{return nil,err};if _,err:=d.Token();err!=io.EOF{return fail("closed exact retained native JSON")}}
    if _,err:=typedIRDependencyCapsuleKeys(resultRaw,"schema","status","original_commit","original_tree","writer_artifact","input_freeze",
        "native_reference","native_manifest","source_snapshot","linked_metadata","source_candidates","actual_selected_packages","actual_source_content_objects",
        "native_stdout","native_stderr","independent_transcript","native_build_elapsed_ns","actual_native_process_elapsed_ns","actual_native_full_reader_run_count",
        "actual_database_open","native_writer_reexecution","prior_native_reexecution","new_original_checkout","new_module_acquisition","source_effect_authority",
        "provider_grant","rust_translation");err!=nil{return nil,err}
    if _,err:=typedIRDependencyCapsuleKeys(receiptRaw,"schema","binary","root","process_cwd","effective_go_profile","process_environment","input_freeze",
        "process_request","process_status","stdout","stderr","source_census","exit","elapsed_ns");err!=nil{return nil,err}
    if err:=json.Unmarshal(resultRaw,&native);err!=nil{return nil,err}
    if err:=json.Unmarshal(receiptRaw,&process);err!=nil{return nil,err}
    equalContent:=func(a,b typedIROwnedArchivedLanguageRuntimeNativeRecord)bool{
        return a.Bytes>=0&&a.Bytes==b.Bytes&&typedIRManualCanonicalDigest(a.SHA)&&a.SHA==b.SHA&&
            filepath.IsAbs(a.Path)&&filepath.IsAbs(b.Path)
    }
    if native.Schema!="treedb-original597-full-local-native-reference/v1"||native.Status!="PASS"||native.NativeRuns!=1||
        !native.DatabaseOpen||native.PriorNativeReplay||native.RustTranslation||
        process.Schema!="treedb-original597-full-local-native-process/v1"||process.Exit==nil||*process.Exit!=0||
        process.Root!=source.Compiler.root||!filepath.IsAbs(process.Cwd)||native.NativeReference!=process.Binary||native.NativeReference.Bytes<=0||!typedIRManualCanonicalDigest(native.NativeReference.SHA)||!filepath.IsAbs(native.NativeReference.Path)||
        !equalContent(native.NativeStdout,process.Stdout)||!equalContent(native.NativeStderr,process.Stderr)||
        native.SourceSnapshot.SHA!=observed.OpaqueSource.RetainedSnapshotSHA||
        native.SourceSnapshot.SHA!=inputs.combined.spec.OpaqueSourceSnapshotSHA256||
        native.SourceSnapshot.Bytes!=int64(len(inputs.combined.opaqueSnapshotRaw)){
        return fail("same exact retained native reference/process/source/content")
    }
    env:=process.Environment;goenv:=process.EffectiveGoProfile
    if len(env)!=5||env["PATH"]!="/usr/bin:/bin"||env["LC_ALL"]!="C"||env["TZ"]!="UTC"||
        !filepath.IsAbs(env["HOME"])||!filepath.IsAbs(env["TMPDIR"])||env["HOME"]==env["TMPDIR"]||
        goenv["GOVERSION"]!="go1.26.3"||goenv["GOOS"]!="linux"||goenv["GOARCH"]!="amd64"||
        goenv["GOROOT"]!=p.StockProfile.GoRoot||goenv["GOENV"]!=""||goenv["CGO_ENABLED"]!="0"||goenv["GOAMD64"]!="v1"||
        goenv["GOFIPS140"]!="off"||goenv["GOTOOLCHAIN"]!="local"||goenv["GOWORK"]!="off"||goenv["GODEBUG"]!=""||goenv["GOFLAGS"]!=""||goenv["GOEXPERIMENT"]!=""{
        return fail("actual closed native language process profile, no inherited Go runtime environment knobs")
    }
    snapshot,err:=typedIROwnedArchivedRetainedStockSnapshotDecode(inputs.combined.opaqueSnapshotRaw,inputs.combined.spec.OpaqueSourceSnapshotSHA256)
    if err!=nil{return nil,err}
    original:=map[string]typedIROwnedArchivedRetainedStockSnapshotPackage{}
    for _,row:=range snapshot.Packages{if row.Path==""||original[row.Path].Path!=""{return fail("unique actual retained native selected owner")};original[row.Path]=row}
    opaque:=map[string]typedIROwnedArchivedStockLocalSourceReceipt{}
    for _,row:=range observed.OpaqueSource.Rows{if opaque[row.Original.Package].Original.Package!=""{return fail("unique actual opaque owner")};opaque[row.Original.Package]=row}
    // The actual selected original command must contain the canonical
    // Go language runtime link dependency. Follow its original native
    // direct-dependency graph; never classify by an internal-name prefix.
    mainFound:=false
    for _,row:=range source.archiveSource.rows{
        if row.ImportPath!=source.archiveSource.graph.main{continue}
        if mainFound||row.DepOnly{return fail("unique actual command native selection")}
        for _,dep:=range row.Deps{if dep=="runtime"{mainFound=true}}
    }
    runtimeOwner,ok:=opaque["runtime"]
    if !mainFound||!ok||!runtimeOwner.Original.Standard||!runtimeOwner.Original.GORoot||
        !runtimeOwner.PhysicalSourceAuthenticated||runtimeOwner.NativeExportSHA==""||!source.StockPaths["runtime"]{
        return fail("actual canonical language runtime native root")
    }
    if source.Compiler.ext==nil{return fail("actual canonical stock importer")}
    canonical,err:=source.Compiler.ext.Import("runtime");if err!=nil||canonical==nil||!canonical.Complete()||canonical.Path()!="runtime"||
        canonical.Name()!="runtime"||p.packageIDs[canonical]!=0{return fail("actual canonical selected runtime owner identity")}
    out:=&typedIROwnedArchivedLanguageRuntimeBootstrapContract{Schema:"go2rust-bounded-language-runtime-bootstrap-contract/v1",
        Scope:"known Go language runtime bootstrap and exact native runtime dependencies replaced by current Rust language/runtime support; original private GC, scheduler, CPU/cgroup and process bootstrap internals not universally equivalent; no active generated/retained original runtime observer; bounded closed process environment and actual full observer parity independently required",
        NativeResultSHA:spec.NativeResultSHA,NativeProcessReceiptSHA:spec.NativeProcessReceiptSHA,
        NativeSourceSnapshotSHA:native.SourceSnapshot.SHA,NativeBinary:native.NativeReference,NativeStdout:native.NativeStdout,NativeStderr:native.NativeStderr,
        NativeEffectiveGoProfile:goenv,NativeProcessEnvironment:env,RustProcessEnvironmentPolicy:spec.RustProcessEnvironmentPolicy,
        ActualRuntimeOwner:"runtime",ScopeRequiresActualRuntimeAcceptance:true}
    out.CompilerSHA,err=typedIRMaintenanceCompilerSHA();if err!=nil{return nil,err}
    seen:=map[string]bool{}
    var walk func(string,int)error
    walk=func(name string,depth int)error{
        if depth>64{return fmt.Errorf("bounded actual runtime dependency closure")}
        if seen[name]{return nil}
        row,ok:=opaque[name];old,known:=original[name]
        if !ok||!known||!row.Original.Standard||!row.Original.GORoot||!row.PhysicalSourceAuthenticated||
            row.NativeExportSHA!=old.ExportSHA||!reflect.DeepEqual(row.PhysicalSourceFiles,old.Files)||
            active.References[name]||active.Calls[name]||externalOwners[name]{
            return fmt.Errorf("unproved inactive original runtime dependency owner %s",name)
        }
        seen[name]=true
        if len(seen)>128{return fmt.Errorf("bounded actual native runtime closure")}
        for _,dep:=range old.Imports{
            child,ok:=opaque[dep];if !ok||child.Original.NativePackageIndex>=row.Original.NativePackageIndex{
                return fmt.Errorf("different actual native runtime dependency order %s -> %s",name,dep)
            }
            if err:=walk(dep,depth+1);err!=nil{return err}
        }
        out.Closure=append(out.Closure,typedIROwnedArchivedLanguageRuntimeClosureOwner{name,row.Original.NativePackageIndex,
            row.NativeExportSHA,append([]typedIROwnedArchivedRetainedStockSnapshotFile(nil),row.PhysicalSourceFiles...),
            append([]string(nil),old.Imports...)})
        return nil
    }
    if err:=walk("runtime",0);err!=nil{return nil,err}
    sort.Slice(out.Closure,func(i,j int)bool{return out.Closure[i].NativePackageIndex<out.Closure[j].NativePackageIndex})
    if len(out.Closure)==0||out.Closure[len(out.Closure)-1].Package!="runtime"{return fail("exact actual dependency-first language runtime closure")}
    return out,nil
}
