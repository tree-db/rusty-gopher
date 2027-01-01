package compiler

// Opt-in failure inventory. The ordinary translation still executes once
// and owns its original error. Each additional local body probe uses a
// disposable checked graph; no partial program is verified or published.
import (
    "strings"
    "bytes"
    "encoding/json"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "sort"
)

type typedIRDiagnosticOptions struct { Path, Scope string; StartupObligations bool; ArchiveModuleLimit typedIRArchiveModuleLimit; ArchiveCensusOnly bool; ArchiveFocus string; ArchiveLocalBody bool; ArchiveLocalFragment bool; ArchiveLocalFragmentAppendProfile string; ArchiveFocusCutsOnly bool; ArchiveFocusClosure string; ArchiveFocusClosureLocalIR bool; ArchiveFocusClosureFragmentProfile string; ArchiveFocusCutLocalIR bool; ArchiveFocusCutFragment bool }

type typedIRDiagnosticFailure struct {
    Stage string `json:"stage"`
    Reject
    Span IRSpan `json:"span"`
    FrameSpan IRSpan `json:"frame_span"`
}
type typedIRDiagnosticFunctionRow struct {
    typedIRDiagnosticDeclaration
    Reachability string `json:"reachability"`
    Status string `json:"status"`
    Reason string `json:"reason,omitempty"`
    Failure *typedIRDiagnosticFailure `json:"failure,omitempty"`
    Dependencies *typedIRDiagnosticDependencies `json:"dependencies,omitempty"`
    BlockedPaths []typedIRDiagnosticBlockedPath `json:"blocked_paths,omitempty"`
    InstanceDiagnostics []typedIRDiagnosticConcreteResult `json:"instance_diagnostics,omitempty"`
}
type typedIRDiagnosticOverrideCandidate struct {
    ID string `json:"id"`
    Package string `json:"package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Function string `json:"function"`
    Args []typedIRManualArgMode `json:"args"`
    SignatureSHA256 string `json:"signature_sha256"`
    GoFileVersion string `json:"go_file_version"`
    BodySHA256 string `json:"body_sha256"`
}
type typedIRDiagnosticReport struct {
    Schema string `json:"schema"`
    Status string `json:"status"`
    Scope string `json:"scope"`
    Stage string `json:"stage"`
    NormalFailure Reject `json:"normal_failure"`
    GlobalFailure *Reject `json:"global_failure,omitempty"`
    GraphState string `json:"graph_state"`
    Functions []typedIRDiagnosticFunctionRow `json:"functions"`
    OverrideCandidates []typedIRDiagnosticOverrideCandidate `json:"override_candidates"`
    OverrideBatchRisks []typedIRDiagnosticOverrideBatchRisk `json:"override_batch_risks,omitempty"`
    Limits []string `json:"limits"`
    Summary map[string]int `json:"summary"`
    SelectedSourceDispositionInput any `json:"selected_source_disposition_input,omitempty"` // actual checked source custody only, not a completed no-entry proof
    ArchivedSourceInput *typedIRArchivedGraphPin `json:"archived_source_input,omitempty"` // checked source only, not an executable or provider grant
    ArchiveSourceModuleLimit int `json:"archive_source_module_limit,omitempty"` // actual revalidated expanded source profile, default omitted
    ArchiveAdmission *typedIRArchiveAdmissionReport `json:"archive_source_admission,omitempty"` // actual source preflight census, not checked type/IR coverage
    Emission *typedIRDiagnosticEmissionReport `json:"emission,omitempty"` // actual body-local Rust render results, not Cargo results
    InterfaceFmt *typedIRDiagnosticInterfaceFmtReport `json:"interface_fmt,omitempty"` // actual independent checked formatter domain sites, not provider or emission
    StartupObligations *typedIRDiagnosticStartupObligationReport `json:"startup_obligations,omitempty"` // observed source and existing action spans; no provider or emission authority
}
type typedIRDiagnosticTxn struct {
    opts typedIRDiagnosticOptions
    root, sourceArg, out string
    stage string
    program *IRProgram
    maintenanceExpected bool
    maintenancePrevious string
    maintenance *typedIRManualMaintenanceTxn
    archiveCache string
    archivePathUnsafe bool
    archiveAdmission *typedIRArchiveAdmissionReport
    modules typedIRMaintenanceModuleSnapshot
    moduleErr error
    manualReady bool
    graphBound, graphCurrent, inventoryComplete bool
    bindings *typedIRInstanceBindings
    emission *typedIRDiagnosticEmissionReport
    interfaceFmt *typedIRDiagnosticInterfaceFmtReport
    startup *typedIRDiagnosticStartupCapture
    instances map[string][]typedIRDiagnosticInstance
    directManualCandidates map[*types.Func]bool
    manualReferenceOwners map[string][]string
    concreteProbeRoots map[string][]typedIRDiagnosticConcreteRoot
    graphLimits []string
}

// Project an absent source through its nearest existing, resolvable
// ancestor, without creating anything. A dangling or otherwise
// unresolvable symlink remains a safety refusal. The original loader,
// not this path projection, decides whether Go source exists.
func typedIRDiagnosticSourceProjection(abs string)(string,error){
    actual,err:=filepath.EvalSymlinks(abs)
    if err==nil{return actual,nil}
    if !os.IsNotExist(err){return "",err}
    current:=abs
    missing:=[]string{}
    for{
        _,e:=os.Lstat(current)
        if e==nil{
            anchor,e:=filepath.EvalSymlinks(current)
            if e!=nil{return "",e}
            info,e:=os.Stat(anchor)
            if e!=nil||!info.IsDir(){return "",fmt.Errorf("missing source has no resolvable directory ancestor")}
            for j:=len(missing)-1;j>=0;j--{anchor=filepath.Join(anchor,missing[j])}
            return anchor,nil
        }
        if !os.IsNotExist(e){return "",e}
        parent:=filepath.Dir(current)
        if parent==current{return "",err}
        missing=append(missing,filepath.Base(current));current=parent
    }
}

func(t *typedIRDiagnosticTxn) ensureOutput()error{
    if t==nil{return nil}
    parent:=filepath.Dir(t.out)
    actual,err:=filepath.EvalSymlinks(parent)
    if err!=nil||actual!=parent{return fmt.Errorf("diagnostic generated output parent changed")}
    if _,err=os.Lstat(t.out);!os.IsNotExist(err){return fmt.Errorf("diagnostics require a fresh output directory")}
    return nil
}

func prepareTypedIRDiagnostics(src,out string,opts typedIRDiagnosticOptions)(*typedIRDiagnosticTxn,error){
    if _,err:=opts.ArchiveModuleLimit.effective();err!=nil{return nil,err}
    if opts.StartupObligations&&(opts.Path==""||opts.Scope!="selected"||opts.ArchiveModuleLimit!=0||opts.ArchiveCensusOnly||opts.ArchiveFocus!=""||opts.ArchiveLocalBody||opts.ArchiveLocalFragment||opts.ArchiveLocalFragmentAppendProfile!=""||opts.ArchiveFocusCutsOnly||opts.ArchiveFocusClosure!=""||opts.ArchiveFocusClosureLocalIR||opts.ArchiveFocusClosureFragmentProfile!=""||opts.ArchiveFocusCutLocalIR||opts.ArchiveFocusCutFragment){return nil,fmt.Errorf("startup obligations require ordinary selected diagnostic failure reporting")}
    if opts.ArchiveModuleLimit!=0&&(opts.Path==""||opts.Scope!="selected"){return nil,fmt.Errorf("expanded archive source requires selected ordinary diagnostics")}
    if opts.ArchiveCensusOnly&&opts.ArchiveModuleLimit==0{return nil,fmt.Errorf("archive admission census-only reporting requires the explicit expanded selected archive source profile")}
    if opts.ArchiveFocus!=""&&(!opts.ArchiveCensusOnly||!typedIRArchiveDiagnosticFocusID(opts.ArchiveFocus)){return nil,fmt.Errorf("focused archive source calls require census-only reporting and an exact checked declaration ID")}
    if opts.ArchiveFocusClosureLocalIR&&opts.ArchiveFocusClosure==""{return nil,fmt.Errorf("archive selected literal local IR requires explicit lexical source")}
    if opts.ArchiveFocusClosureFragmentProfile!=""&&(!opts.ArchiveFocusClosureLocalIR||opts.ArchiveFocusClosureFragmentProfile!=heapMode){return nil,fmt.Errorf("archive selected literal fragment requires verified leaf IR and exact heap profile")}
    if opts.ArchiveFocusClosure!=""{if _,ok:=typedIRArchiveLiteralOffset(opts.ArchiveFocusClosure);!ok||!opts.ArchiveFocusCutsOnly||opts.ArchiveFocusCutLocalIR||opts.ArchiveFocusCutFragment{return nil,fmt.Errorf("archive focused literal requires exact source offset and cuts-only reporting")}}
    if opts.ArchiveFocusCutFragment&&!opts.ArchiveFocusCutLocalIR{return nil,fmt.Errorf("private root cut fragment requires exact local IR")}
    if (opts.ArchiveFocusCutsOnly||opts.ArchiveFocusCutLocalIR)&&(opts.ArchiveFocus==""||opts.ArchiveLocalBody||opts.ArchiveLocalFragment||opts.ArchiveLocalFragmentAppendProfile!=""||opts.Path==""||(opts.ArchiveFocusCutsOnly&&opts.ArchiveFocusCutLocalIR)){return nil,fmt.Errorf("archive root cuts require exact focus and one report-only mode")}
    if opts.ArchiveLocalBody&&opts.ArchiveFocus==""{return nil,fmt.Errorf("archive local body diagnostics require an exact focused declaration")}
    if opts.ArchiveLocalFragment&&!opts.ArchiveLocalBody{return nil,fmt.Errorf("archive local fragment diagnostics require exact focused local body verification")}
    if opts.ArchiveLocalFragmentAppendProfile!=""&&(!opts.ArchiveLocalFragment||opts.ArchiveLocalFragmentAppendProfile!=heapMode||!strings.HasPrefix(opts.ArchiveFocus,"go.func/v1:")){return nil,fmt.Errorf("archive local fragment append profile requires exact receiverless focused local fragment and %s",heapMode)}
    if opts.Path==""{return nil,nil}
    if opts.Scope!="reachable"&&opts.Scope!="selected"{
        return nil,fmt.Errorf("diagnostic scope must be reachable or selected")
    }
    // Validate the report independently before ordinary source loading.
    // A missing ordinary source should retain its actual loader refusal.
    report,err:=filepath.Abs(opts.Path);if err!=nil{return nil,err}
    parent,err:=filepath.EvalSymlinks(filepath.Dir(report))
    if err!=nil||parent!=filepath.Dir(report){return nil,fmt.Errorf("diagnostic report parent must be canonical")}
    if filepath.Ext(report)!=".json"{return nil,fmt.Errorf("diagnostic report path must end in .json")}
    if _,err=os.Lstat(report);!os.IsNotExist(err){return nil,fmt.Errorf("diagnostic report must be a fresh file")}
    sourceArg,err:=filepath.Abs(src);if err!=nil{return nil,err}
    root,err:=typedIRDiagnosticSourceProjection(sourceArg);if err!=nil{return nil,err}
    dst,err:=filepath.Abs(out);if err!=nil{return nil,err}
    parent,err=filepath.EvalSymlinks(filepath.Dir(dst))
    if err!=nil{return nil,fmt.Errorf("diagnostic output needs an existing resolvable parent: %w",err)}
    // Ordinary publication accepts a symlinked parent. Use its actual
    // canonical directory plus the original basename for both checks
    // and the opt-in ordinary publication transaction.
    dst=filepath.Join(parent,filepath.Base(dst))
    if _,err=os.Lstat(dst);!os.IsNotExist(err){return nil,fmt.Errorf("diagnostics require a fresh output directory")}
    if in(root,report)||in(report,root)||in(dst,report)||in(report,dst){
        return nil,fmt.Errorf("diagnostic report must be outside source and generated output")
    }
    opts.Path=report
    t:=&typedIRDiagnosticTxn{opts:opts,root:root,sourceArg:sourceArg,out:dst,stage:"source"}
    // Do not turn on the maintenance-specific Go profile in diagnostic
    // mode. Capture only the module bytes/absence for this exact ordinary
    // selection and recheck before admitting any diagnostic source rows.
    t.modules,t.moduleErr=typedIRCaptureMaintenanceModules(root)
    return t,nil
}
// Maintenance diagnostics never write into the preceding managed generation.
func(t *typedIRDiagnosticTxn) prepareMaintenance(opts typedIRMaintenanceOptions,out string)error{
    if t==nil||!opts.Enabled{return nil}
    if opts.Candidate!=""{return fmt.Errorf("diagnostic candidate maintenance is not supported")}
    original,err:=filepath.Abs(out);if err!=nil||original!=t.out{return fmt.Errorf("diagnostic maintenance output parent must be canonical")}
    t.maintenanceExpected=true
    if opts.Previous!=""{
        previous,err:=filepath.Abs(opts.Previous);if err!=nil{return err}
        t.maintenancePrevious=previous
        if err=t.checkMaintenancePaths();err!=nil{return err}
    }
    return nil
}
func(t *typedIRDiagnosticTxn) checkMaintenancePaths()error{
    if t.maintenancePrevious==""{return nil}
    previous:=t.maintenancePrevious
    // A missing or non-directory prior is still an ordinary maintenance
    // refusal, not a different diagnostic admission decision. Project
    // its intended canonical physical path without creating it. An
    // unresolved symlink remains an unsafe report-path refusal.
    actual,err:=typedIRDiagnosticSourceProjection(previous)
    if err!=nil||actual!=previous{return fmt.Errorf("diagnostic previous generation must be canonical")}
    if in(previous,t.opts.Path)||in(t.opts.Path,previous){
        return fmt.Errorf("diagnostic report must be outside previous managed generation")
    }
    return nil
}
func(t *typedIRDiagnosticTxn) bindMaintenance(tx *typedIRManualMaintenanceTxn)error{
    if t==nil||!t.maintenanceExpected{return nil}
    if t.program==nil||tx==nil||!tx.opts.Enabled||tx.p!=t.program||tx.out!=t.out||tx.previous!=t.maintenancePrevious||
        tx.opts.Candidate!=""||tx.original!=t.program.manualPlan{
        return fmt.Errorf("maintenance diagnostics require active ordinary v1 generation")
    }
    if err:=t.checkMaintenanceProfile(tx);err!=nil{return err}
    if tx.original!=nil{
        spec,err:=typedIRManualDecode(tx.original.manifest)
        if err!=nil{return err}
        if tx.original.program!=t.program||tx.manualSHA!=typedIRManualDigest(tx.original.manifest)||
            spec.Schema!="go2rust-manual-adapters/v1"||len(spec.Initializers)!=0||len(spec.Omissions)!=0{
            return fmt.Errorf("maintenance diagnostics require original explicit ordinary v1 body selection")
        }
    }else if tx.manualSHA!=""||tx.candidate!=nil{
        return fmt.Errorf("maintenance diagnostics original manual input is incomplete")
    }
    t.maintenance=tx
    return nil
}
// An archive-maintained source and its prior physical generation must
// retain the already admitted archive-v1 lifecycle. Independent failure
// probes get neither new archived source admission nor manual candidate
// authority. Recheck this profile again when a report is formed.
func(t *typedIRDiagnosticTxn) checkMaintenanceProfile(tx *typedIRManualMaintenanceTxn)error{
    if t==nil||t.program==nil||tx==nil||tx.p!=t.program||(tx.previous!="")!=(tx.prior!=nil){return fmt.Errorf("different actual active v1 maintenance diagnostic transaction")}
    want:="go2rust-manual-maintenance/v1"
    if archive:=t.program.archiveSource;archive!=nil{
        if archive.compatibility!=nil||archive.cache==""||archive.cache!=t.archiveCache||archive.graph==nil||archive.graph.checker==nil||archive.graph.checker.c!=t.program.Compiler||archive.root!=t.root{return fmt.Errorf("different actual archived v1 maintenance diagnostic profile")}
        if err:=t.checkArchivePaths();err!=nil{return err}
        receipt,err:=archive.sourceReceipt(t.program);if err!=nil{return err}
        if tx.prior!=nil&&!bytes.Equal(receipt,tx.previousFiles["go2rust-ordinary-archive-source.json"]){return fmt.Errorf("different prior archived v1 maintenance diagnostic receipt")}
        if tx.previous!=""&&(in(archive.cache,tx.previous)||in(tx.previous,archive.cache)){return fmt.Errorf("diagnostic prior must remain outside actual archive cache")}
        want=typedIRArchivedMaintenanceSchema
    }
    if tx.prior!=nil&&tx.prior.Schema!=want{return fmt.Errorf("different actual prior v1 maintenance diagnostic profile")}
    return nil
}
func(t *typedIRDiagnosticTxn) checkMaintenanceSnapshot()error{
    if !t.maintenanceExpected{return nil}
    if t.maintenance==nil{return fmt.Errorf("active ordinary maintenance setup incomplete")}
    if err:=t.checkMaintenancePaths();err!=nil{return err}
    tx:=t.maintenance
    if err:=t.checkMaintenanceProfile(tx);err!=nil{return err}
    if err:=tx.recheck();err!=nil{return err}
    if tx.previous!=""{
        actual,err:=typedIRProjectReadPrevious(tx.previous);if err!=nil{return err}
        if !typedIRRustCheckSame(actual,tx.previousFiles){return fmt.Errorf("previous maintenance generation changed during diagnostic inventory")}
    }
    return nil
}

// Bind the actual checked cache, not an environment guess, before the
// ordinary archive selector reads source metadata. Refuse publication
// on overlap even if the original archive selection later fails.
func(t *typedIRDiagnosticTxn) bindArchiveCache(cache string) error {
    if t==nil{return nil}
    t.archivePathUnsafe=true
    if t.archiveCache!=""||!filepath.IsAbs(cache){return fmt.Errorf("different diagnostic archive cache")}
    t.archiveCache=cache
    if err:=t.checkArchivePaths();err!=nil{return err}
    t.archivePathUnsafe=false
    return nil
}
func(t *typedIRDiagnosticTxn) checkArchivePaths() error {
    if t.archiveCache==""{return nil}
    actual,err:=filepath.EvalSymlinks(t.archiveCache)
    if err!=nil||actual!=t.archiveCache{return fmt.Errorf("diagnostic archive cache path changed")}
    if in(actual,t.opts.Path)||in(t.opts.Path,actual)||in(actual,t.out)||in(t.out,actual){
        return fmt.Errorf("diagnostic report/output must be outside the actual module cache")
    }
    return nil
}

func(t *typedIRDiagnosticTxn) graphPending(){
    if t!=nil{t.graphCurrent=false;if t.opts.StartupObligations{t.startupGraphPending()}}
}
func(t *typedIRDiagnosticTxn) graphReady(b *typedIRInstanceBindings){
    if t==nil{return}
    t.graphCurrent=false
    if b==nil||b.Program!=t.program||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances){
        t.graphLimits=append(t.graphLimits,"actual normal demand graph was not fully expanded")
        return
    }
    t.graphBound=true
    t.graphCurrent=true
    t.bindings=b
    t.inventoryComplete=true
    rows:=map[string][]typedIRDiagnosticInstance{}
    for _,fn:=range t.program.Functions{
        row,err:=typedIRDiagnosticInstanceForFunction(b,fn)
        if err!=nil{
            t.inventoryComplete=false
            t.graphLimits=append(t.graphLimits,"an actual bound function shell has no proved diagnostic identity: "+err.Error())
            continue
        }
        rows[row.DeclarationID]=append(rows[row.DeclarationID],row)
    }
    t.instances=rows
    t.directManualCandidates=typedIRDiagnosticDirectManualCandidates(b)
    t.manualReferenceOwners=nil
    t.concreteProbeRoots=nil
    if t.inventoryComplete{
        t.manualReferenceOwners=typedIRDiagnosticManualReferenceOwners(b)
        t.concreteProbeRoots=typedIRDiagnosticConcreteRoots(b)
    }
}
func(t *typedIRDiagnosticTxn) snapshot()error{
    if t.program==nil||t.program.Compiler==nil||t.program.Compiler.root!=t.root{
        return fmt.Errorf("no complete checked original source selection")
    }
    if t.archivePathUnsafe{return fmt.Errorf("unsafe diagnostic archive cache path")}
    if err:=t.checkArchivePaths();err!=nil{return err}
    if t.program.archiveSource!=nil&&t.program.archiveSource.cache!=t.archiveCache{return fmt.Errorf("different actual diagnostic archive cache identity")}
    if t.moduleErr!=nil{return t.moduleErr}
    if err:=typedIRRecheckMaintenanceModules(t.root,&t.modules);err!=nil{return err}
    if err:=t.program.checkSourceSnapshot();err!=nil{return err}
    if t.program.manualPlan!=nil{if err:=t.program.recheckManualInput();err!=nil{return err}}
    return t.checkMaintenanceSnapshot()
}
func(t *typedIRDiagnosticTxn) probeFailure(d typedIRDiagnosticDeclaration, result typedIRBodyDiagnosticResult)*typedIRDiagnosticFailure{
    var r Reject
    switch x:=result.failure.(type){
    case irLowerFailure:
        pos:=x.source
        path:=pos.Filename
        if rel,err:=filepath.Rel(t.root,path);err==nil&&in(t.root,path){path=filepath.ToSlash(rel)}
        r=Reject{"typed-ir-unsupported",path,pos.Line,pos.Column,x.reason}
    case *irRustError:
        span:=x.span
        if span.File==0||int(span.File)>=len(t.program.Files){return nil}
        file:=t.program.Files[span.File]
        tf:=t.program.Compiler.fs.File(file.AST.Pos())
        if tf==nil||span.Start<0||span.Start>tf.Size(){return nil}
        pos:=tf.PositionFor(tf.Pos(span.Start),false)
        r=Reject{"typed-ir-unsupported",file.Path,pos.Line,pos.Column,x.message}
    default:return nil
    }
    span:=result.span
    if (result.stage!="lower"&&result.stage!="verify")||span.File==0||int(span.File)>=len(t.program.Files)||
        t.program.Files[span.File].Path!=r.Path||r.Line<1||r.Column<1||
        result.frameSpan.File!=span.File||span.Start<result.frameSpan.Start||span.End>result.frameSpan.End||
        span.End<span.Start||r.Path!=d.GoFile{return nil}
    return &typedIRDiagnosticFailure{Stage:result.stage,Reject:r,Span:span,FrameSpan:result.frameSpan}
}
func(t *typedIRDiagnosticTxn) report(normal Reject)typedIRDiagnosticReport{
    r:=typedIRDiagnosticReport{Schema:"go2rust-typed-ir-diagnostics/v1", Status:"failed",Scope:t.opts.Scope,
        Stage:t.stage,NormalFailure:normal,GlobalFailure:&normal,GraphState:"not_built",
        Functions:[]typedIRDiagnosticFunctionRow{},OverrideCandidates:[]typedIRDiagnosticOverrideCandidate{},
        Limits:[]string{"Local IR checks are not successful Rust compilation.",
            "Only independently checked receiverless nongeneric local bodies are probed.",
            "Known dependencies are compile-time local body requirements, not runtime reach or complete dynamic graphs.",
            "Initializer, method, generic, interface/provider, backend and global errors can limit coverage.",
            "Manual override candidates require a separately written implementation, exact Rust source hash and normal full qualification."},
        Summary:map[string]int{"direct_failure":0,"dependency_blocked":0,"local_ir_checked":0,"unprobed":0,"not_selected":0,"manual_selected":0}}
    if t.graphBound{
        r.GraphState="known_graph"
        if !t.graphCurrent||!t.inventoryComplete{r.GraphState="incomplete"}
    }
    r.Limits=append(r.Limits,t.graphLimits...)
    if a:=t.archiveAdmission; a!=nil&&a.Complete&&a.NormalFailure==normal.Detail&&normal.Code=="typed-ir-source"&&
        t.stage=="source"&&t.program==nil&&t.archiveCache!=""&&!t.archivePathUnsafe&&t.moduleErr==nil&&
        t.checkArchivePaths()==nil&&typedIRRecheckMaintenanceModules(t.root,&t.modules)==nil{
        r.ArchiveAdmission=a
        if a.DiagnosticCensusOnly{r.Limits=append(r.Limits,"Explicit archive admission census-only reporting omits optional independent checked-source calls, references and startup roots; it grants no source, IR, provider or emission authority.")}
        if a.DiagnosticFocus!=""{r.Limits=append(r.Limits,"Focused checked-source calls traverse bounded direct checked non-generic bodies only; opaque, dynamic, closure and unavailable targets remain explicit boundaries. No startup or runtime reachability proof.")}
        if a.DiagnosticLocalBody{r.Limits=append(r.Limits,"Explicit focused local body verification uses a disposable checked single-root typed IR graph without startup, provider or emitting authority; local IR verification is not successful Rust emission or execution.")}
        if a.DiagnosticLocalFragment{r.Limits=append(r.Limits,"Explicit local fragment is a separately proved bounded private renderer observation only; no ordinary project, startup or application authority. If normal source preflight is clean, a report-only stop is explicitly identified rather than a normal preflight rejection.")}
        r.Limits=append(r.Limits,"Archive source admission is the independently measured normal preflight of this actual selected module/package roster. Module-blocked owners are not source checked; selected foreign metadata is observation only. Its optional separate diagnostic_checked_source census can identify actual Go-typechecked declarations, not IR or Rust compilation, and does not grant provider or manual authority.")
    }
    if err:=t.snapshot();err!=nil{
        r.Limits=append(r.Limits,"no checked declaration inventory: "+err.Error())
        return r
    }
    if t.opts.StartupObligations{
        if startup,err:=t.startupObligationReport(normal);err!=nil{
            r.Limits=append(r.Limits,"no verified startup obligation observation: "+err.Error())
        }else if startup!=nil{r.StartupObligations=startup}
    }
    if t.emission!=nil&&t.stage=="emit"{
        r.Emission=t.emission
        if first:=t.emission.Original;first!=nil&&first.Failure!=nil&&first.Failure.Reject==normal{
            r.GlobalFailure=nil // first normal refusal has an exact actual emitter body and source owner
        }
    }
    if t.interfaceFmt!=nil&&t.stage=="interface"{
        r.InterfaceFmt=t.interfaceFmt
        if first:=t.interfaceFmt.Original;first!=nil&&first.Failure!=nil&&first.Failure.Reject==normal{
            r.GlobalFailure=nil // exact original formatter-domain source owner and failure
        }
    }
    if p:=t.program;p.selectedSourceDispositions!=nil{
        actual,err:=p.selectedSourceDispositions.receipt()
        if err!=nil{r.Limits=append(r.Limits,"no verified selected source disposition input: "+err.Error());return r}
        r.SelectedSourceDispositionInput=actual
        r.Limits=append(r.Limits,"Explicit source-only bodyless declarations are not override candidates. Actual foreign demand is refused, including initializer demand; a blocked normal graph can limit local scratch probes.")
    }
    if archive:=t.program.archiveSource;archive!=nil{
        // The exact original archive graph was just revalidated. Do not
        // copy provider authority or authorize swapping cache files.
        pin:=archive.pin
        r.ArchivedSourceInput=&pin
        r.ArchiveSourceModuleLimit=int(archive.moduleLimit)
        r.Limits=append(r.Limits,"Archive module source was authenticated by the original checked graph. The cache is read-only custody; manual replacement candidates are not admitted under this profile.")
    }
    declarations,err:=typedIRDiagnosticDeclarations(t.program)
    if err!=nil{
        r.Limits=append(r.Limits,"no complete checked declaration inventory: "+err.Error())
        return r
    }
    failed:=map[string]bool{}
    graph:=map[string]typedIRDiagnosticDependencies{}
    manualProfile:=t.program.archiveSource==nil&&typedIRManualProgramProfile(t.program)&&t.program.Entry!=0&&len(t.program.TestRoots)==0
    if !manualProfile{r.Limits=append(r.Limits,"manual override recommendations require the existing pinned ordinary v1 manual profile; direct body diagnostics remain available") }
    if !t.graphBound||!t.graphCurrent||!t.manualReady{
        r.Limits=append(r.Limits,"the original selected graph or manual setup was not completed; independent bodies remain unprobed")
    }
    if t.graphCurrent&&t.inventoryComplete&&t.manualReady&&len(t.concreteProbeRoots)!=0{
        r.Limits[1]="Ordinary receiverless nongeneric declarations and actual observed portable local concrete method/generic instances may be independently probed; unobserved generic instances are not guessed."
        r.Limits=append(r.Limits,"Concrete instance diagnostics are grouped by original declaration; a checked instance is not coverage of every specialization and does not extend manual override eligibility.")
    }
    for _,d:=range declarations{
        row:=typedIRDiagnosticFunctionRow{typedIRDiagnosticDeclaration:d,Reachability:"unknown",Status:"unprobed"}
        instances:=t.instances[d.ID]
        if len(instances)!=0{row.Reachability="known_reachable"
        }else if t.graphCurrent&&t.inventoryComplete{row.Reachability="not_in_known_graph"}
        actualManual,eligibleInstance:=false,false
        for _,instance:=range instances{
            if instance.Closure!=0||instance.origin!=d.origin{continue}
            if instance.ManualOwned{actualManual=true}
            if instance.ProbeEligible{eligibleInstance=true}
        }
        row.Reason="independent body is not proved in this diagnostic profile"
        var roots []typedIRRoot
        probe:=false
        switch{
        case actualManual:row.Status="manual_selected";row.Reason="existing explicit checked manual body; original body not probed"
        case t.opts.Scope=="reachable"&&row.Reachability=="not_in_known_graph":
            row.Status="not_selected";row.Reason="not in the known original demand graph (use selected scope)"
        case !t.graphBound||!t.graphCurrent||!t.manualReady:
            row.Reason="original graph or manual setup incomplete"
        case !d.ProbeEligible||d.origin==nil:
            row.Reason="method, generic, initializer, test or other non-ordinary body"
            if (d.Role=="method"||d.Role=="generic_template")&&row.Reachability!="known_reachable"{
                row.Reason="no actual observed concrete method/generic instance; no specialization guessed"
            }
            if row.Reachability=="known_reachable"&&t.inventoryComplete&&
                (d.Role=="method"||d.Role=="generic_template"){
                if typedIRDiagnosticGroupConcrete(&row,t.probeConcreteDiagnosticRows(d),normal,t.stage){r.GlobalFailure=nil}
            }
        case row.Reachability=="known_reachable":
            // An independently rebuilt normal graph may not yet contain
            // a receiverless helper discovered by actual interface demand
            // expansion. Seed only this proved original concrete origin.
            if eligibleInstance{roots=[]typedIRRoot{{Func:d.origin}};probe=true}else{row.Reason="no exact eligible original concrete instance"}
        case t.opts.Scope=="selected":
            roots=[]typedIRRoot{{Func:d.origin}};probe=true
        }
        if probe{
            scratch,err:=typedIRNewBodyDiagnosticScratch(t.program,roots)
            if err!=nil{row.Reason="independent graph not formed: "+err.Error()
            }else if result,err:=scratch.probe(d.origin);err!=nil{
                row.Reason="independent body not proved: "+err.Error()
            }else if result.failure!=nil{
                if failure:=t.probeFailure(d,result);failure!=nil{
                    row.Status="direct_failure";row.Reason="";row.Failure=failure;failed[d.ID]=true
                    if failure.Reject==normal&&(t.stage=="lower"||t.stage=="verify"){r.GlobalFailure=nil}
                    // A selected-only dormant refusal is useful diagnosis,
                    // but cannot be an actionable override: normal manual
                    // binding requires an actual reached concrete owner,
                    // the same normal manual profile and a proved census
                    // of only ordinary direct original references.
                    if c:=d.ManualContract;c!=nil&&row.Reachability=="known_reachable"&&eligibleInstance&&t.inventoryComplete&&manualProfile&&t.directManualCandidates[d.origin]{
                        modes:=append([]typedIRManualArgMode{},c.Modes...)
                        r.OverrideCandidates=append(r.OverrideCandidates,typedIRDiagnosticOverrideCandidate{
                            ID:d.ID,Package:d.Package,GoFile:d.GoFile,GoSHA256:d.GoSHA256,Function:d.Function,
                            Args:modes,SignatureSHA256:c.SignatureSHA256,GoFileVersion:d.GoFileVersion,BodySHA256:d.BodySHA256})
                    }
                }else{row.Reason="independent failure has no exact original source-region receipt"}
            }else if result.stage=="local_ir_checked"&&result.function!=nil&&result.bindings!=nil{
                deps:=typedIRDiagnosticDependencies{Known:[]typedIRDiagnosticDependency{},Unresolved:[]typedIRDiagnosticUnresolved{}}
                valid:=true
                instance,err:=typedIRDiagnosticInstanceForFunction(result.bindings,result.function)
                if err!=nil||instance.origin!=d.origin||instance.DeclarationID!=d.ID||!instance.ProbeEligible{valid=false}
                for _,frame:=range result.frames{
                    if !valid{break}
                    frameDeps,err:=typedIRDiagnosticDirectDependencies(result.bindings,frame)
                    if err!=nil{valid=false;break}
                    deps.Known=append(deps.Known,frameDeps.Known...)
                    deps.Unresolved=append(deps.Unresolved,frameDeps.Unresolved...)
                }
                if valid{row.Status="local_ir_checked";row.Reason="";row.Dependencies=&deps;graph[d.ID]=deps
                }else{row.Reason="locally verified body lacks exact independent dependency identity"}
            }else{row.Reason="independent body returned no supported diagnostic result"}
        }
        r.Functions=append(r.Functions,row)
    }
    // A body that checked locally is blocked only by proven dependency
    // paths to independently failed bodies, never by an inferred call.
    for j:=range r.Functions{
        row:=&r.Functions[j]
        if row.Status=="local_ir_checked"{
            paths:=typedIRDiagnosticKnownBlocked(row.ID,graph,failed)
            if len(paths)!=0{row.Status="dependency_blocked";row.BlockedPaths=paths}
        }
    }
    // A source/module edit invalidates all point-in-time body claims.
    if err:=t.snapshot();err!=nil{
        r.Functions=[]typedIRDiagnosticFunctionRow{};r.OverrideCandidates=[]typedIRDiagnosticOverrideCandidate{};r.ArchivedSourceInput=nil;r.Emission=nil;r.InterfaceFmt=nil
        r.GlobalFailure=&normal;r.Limits=append(r.Limits,"diagnostic source changed: "+err.Error())
        return r
    }
    if t.graphCurrent&&t.inventoryComplete&&manualProfile{
        r.OverrideBatchRisks=typedIRDiagnosticOverrideBatchRisks(t.manualReferenceOwners,r.OverrideCandidates)
        if len(r.OverrideBatchRisks)!=0{
            r.Limits=append(r.Limits,"Batch override risks identify currently selected handwritten bodies whose observed references are all in proposed replacement owners; retain hand source and explicitly requalify a new manifest. This is not full transitive reachability or combined-build proof.")
        }
    }
    for _,row:=range r.Functions{r.Summary[row.Status]++}
    return r
}

// Exclusive fresh-file publication. No output directory is created by
// probes. An existing report or a changed path is never overwritten.
func(t *typedIRDiagnosticTxn) write(r typedIRDiagnosticReport)error{
    if err:=t.ensureOutput();err!=nil{return err}
    if t.archivePathUnsafe{return fmt.Errorf("unsafe diagnostic archive cache path")}
    if err:=t.checkArchivePaths();err!=nil{return err}
    if err:=t.checkMaintenancePaths();err!=nil{return err}
    if t.maintenanceExpected&&len(r.Functions)!=0{
        if err:=t.checkMaintenanceSnapshot();err!=nil{return err}
    }
    current,err:=typedIRDiagnosticSourceProjection(t.sourceArg)
    if err!=nil||current!=t.root||t.program!=nil&&t.program.Compiler!=nil&&t.program.Compiler.root!=t.root{return fmt.Errorf("diagnostic source path changed during translation")}
    parent:=filepath.Dir(t.opts.Path)
    actual,err:=filepath.EvalSymlinks(parent)
    if err!=nil||actual!=parent{return fmt.Errorf("diagnostic report parent changed")}
    raw,err:=json.MarshalIndent(r,"","  ");if err!=nil{return err};raw=append(raw,'\n')
    tmp,err:=os.CreateTemp(parent,".go2rust-diagnostics-")
    if err!=nil{return err};name:=tmp.Name();defer os.Remove(name)
    n,err:=tmp.Write(raw);closeErr:=tmp.Close()
    if err!=nil{return err};if closeErr!=nil{return closeErr};if n!=len(raw){return fmt.Errorf("short diagnostic report write")}
    if err=os.Link(name,t.opts.Path);err!=nil{return err}
    fmt.Printf("typed-ir diagnostics: %s scope, %d direct failures, %d dependency-blocked, %d locally checked, %d unprobed, %d not selected, %d manual\n",
        r.Scope,r.Summary["direct_failure"],r.Summary["dependency_blocked"],r.Summary["local_ir_checked"],r.Summary["unprobed"],r.Summary["not_selected"],r.Summary["manual_selected"])
    if r.GlobalFailure!=nil{fmt.Printf("  global or unmatched %s: %s\n",r.Stage,r.GlobalFailure.Detail)}
    if r.Emission!=nil{
        bodies:=r.Emission.Bodies
        if len(bodies)==0&&r.Emission.Original!=nil{bodies=[]typedIRDiagnosticEmissionBody{*r.Emission.Original}}
        failed:=0
        for _,body:=range bodies{if body.Status=="direct_emit_failure"{failed++}}
        fmt.Printf("  Rust body rendering (%s): %d refusals, %d attempted, %d unmapped\n",
            r.Emission.Status,failed,r.Emission.Attempted,r.Emission.Unmapped)
        for _,body:=range bodies{
            if body.Status!="direct_emit_failure"{continue}
            fmt.Printf("    emit_failure %s instance %d closure %d",body.Instance.DeclarationID,body.Instance.Instance,body.Instance.Closure)
            if body.Failure!=nil{
                fmt.Printf(" (%s:%d:%d)",body.Failure.Path,body.Failure.Line,body.Failure.Column)
            }
            fmt.Printf(": %s\n",body.Detail)
        }
    }
    if r.InterfaceFmt!=nil{
        sites:=r.InterfaceFmt.Sites
        if len(sites)==0&&r.InterfaceFmt.Original!=nil{sites=[]typedIRDiagnosticInterfaceFmtSite{*r.InterfaceFmt.Original}}
        failed:=0
        for _,site:=range sites{if site.Status=="direct_fmt_domain_failure"{failed++}}
        fmt.Printf("  Native formatter domains (%s): %d refusals, %d attempted, %d unmapped\n",
            r.InterfaceFmt.Status,failed,r.InterfaceFmt.Attempted,r.InterfaceFmt.Unmapped)
        for _,site:=range sites{
            if site.Status!="direct_fmt_domain_failure"{continue}
            fmt.Printf("    interface_fmt_failure %s instance %d block %d instruction %d",site.Instance.DeclarationID,site.Instance.Instance,site.Block,site.Instruction)
            if site.Failure!=nil{fmt.Printf(" (%s:%d:%d)",site.Failure.Path,site.Failure.Line,site.Failure.Column)}
            fmt.Printf(": %s\n",site.Detail)
        }
    }
    for _,status:=range []string{"direct_failure","dependency_blocked","unprobed","manual_selected","local_ir_checked","not_selected"}{
        for _,row:=range r.Functions{
            if row.Status!=status{continue}
            fmt.Printf("  %s %s (%s:%d:%d)",status,row.ID,row.GoFile,row.Line,row.Column)
            if len(row.InstanceDiagnostics)!=0{fmt.Printf(": %d observed concrete instances",len(row.InstanceDiagnostics))
            }else if row.Failure!=nil{fmt.Printf(": %s:%d:%d: %s",row.Failure.Path,row.Failure.Line,row.Failure.Column,row.Failure.Detail)
            }else if len(row.BlockedPaths)!=0{
                ids:=make([]string,0,len(row.BlockedPaths));for _,p:=range row.BlockedPaths{ids=append(ids,p.FailedDeclarationID)}
                sort.Strings(ids);fmt.Printf(": %v",ids)
            }else if row.Reason!=""{fmt.Printf(": %s",row.Reason)}
            fmt.Println()
            for _,instance:=range row.InstanceDiagnostics{
                fmt.Printf("    concrete instance %d %s %v (%s)",instance.Instance.Instance,instance.Status,instance.Instance.TypeArguments,instance.Instance.Signature)
                if instance.Failure!=nil{
                    fmt.Printf(": %s:%d:%d: %s",instance.Failure.Path,instance.Failure.Line,instance.Failure.Column,instance.Failure.Detail)
                }else if instance.Reason!=""{fmt.Printf(": %s",instance.Reason)}
                fmt.Println()
            }
        }
    }
    for _,risk:=range r.OverrideBatchRisks{
        fmt.Printf("  existing override may become unreachable: %s (all observed references in %v)\n",risk.ExistingOverrideID,risk.ReplacingAllReferenceOwnerIDs)
    }
    fmt.Printf("typed-ir diagnostics report: %s\n",t.opts.Path)
    return nil
}
func(t *typedIRDiagnosticTxn) collectFailure(normal Reject)(err error){
    // A diagnostic internal failure cannot replace the original error
    // or turn an invariant panic into an unsupported user declaration.
    defer func(){if x:=recover();x!=nil{err=fmt.Errorf("diagnostic inventory stopped: %v",x)}}()
    return t.write(t.report(normal))
}
func(t *typedIRDiagnosticTxn) finishFailure(){
    x:=recover()
    if x==nil{return}
    if normal,ok:=x.(Reject);ok{
        if err:=t.collectFailure(normal);err!=nil{fmt.Printf("typed-ir diagnostics unavailable: %s\n",err)}
    }
    panic(x) // original CLI Reject/exit is unchanged
}

