package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/types"
	"go/token"
	"go/version"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// A maintenance report is evidence, not admission. Existing v1 source
// pins, canonical checked origin, ABI and final common verification
// remain authoritative. The earlier ordinary output path is unchanged.
type typedIRMaintenanceOptions struct {
	Enabled bool
	DependencyReview bool // explicit ordinary v1 source-only review evidence
	Previous, Candidate string
	PreviousLedgerSHA256 string // explicit trusted prior V10-derived ownership ledger digest
}
const typedIRManualMaintenancePath = "go2rust-manual-maintenance.json"
// The archive lifecycle has the same receiverless v1 body ABI, but
// prior adoption requires the archived source envelope. Explicitly
// distinguish it so an older ordinary reader fails closed on rollback.
const typedIRArchivedMaintenanceSchema = "go2rust-manual-maintenance/archive-v1"

type typedIRManualMaintenanceRow struct {
	typedIRManualContractRow
	Ownership string `json:"ownership"`
	Counterpart string `json:"counterpart"`
	RustInput string `json:"rust_input,omitempty"`
	RustSHA256 string `json:"rust_sha256,omitempty"`
	WrapperPath string `json:"wrapper_path,omitempty"`
	SnapshotPath string `json:"snapshot_path,omitempty"`
}
type typedIRManualMaintenanceReport struct {
	Schema string `json:"schema"`
	EntryPackage string `json:"entry_package"`
	SourceSHA256 string `json:"source_sha256"`
	CompilerSHA256 string `json:"compiler_sha256"`
	ManualManifestSHA256 string `json:"manual_manifest_sha256"`
	CandidateID string `json:"candidate_id"`
	CandidateStatus string `json:"candidate_status,omitempty"`
	CandidateOriginalRust string `json:"candidate_original_rust,omitempty"`
	CandidateOriginalRustSHA256 string `json:"candidate_original_rust_sha256,omitempty"`
	GeneratedBodies int `json:"generated_bodies"`
	ManualBodies int `json:"manual_bodies"`
	Promoted []string `json:"explicitly_promoted"`
	Declarations []typedIRManualMaintenanceRow `json:"declarations"`
	ManualInitializers int `json:"manual_initializers,omitempty"`
	MixedInitializerOwners int `json:"mixed_initializer_owners,omitempty"`
	Initializers []typedIRManualMaintenanceInitializerRow `json:"initializers,omitempty"`
	Omissions []typedIRManualMaintenanceOmissionRow `json:"omissions,omitempty"`
	OmissionReceiptSHA256 string `json:"omission_receipt_sha256,omitempty"`
	DependencyCapsule *typedIRManualMaintenanceCapsuleContext `json:"dependency_capsule,omitempty"`
	dependencyReview *typedIRManualDirectDependencyReport // separate opt-in owned sidecar, not v1 report JSON
}
type typedIRMaintenanceModuleFile struct {
	path string
	absent bool
	raw []byte
}
type typedIRMaintenanceModuleSnapshot struct {
	root string
	files []typedIRMaintenanceModuleFile
}
type typedIRManualMaintenanceTxn struct {
	p *IRProgram
	modules *typedIRMaintenanceModuleSnapshot
	opts typedIRMaintenanceOptions
	out, previous string
	previousFiles map[string][]byte
	prior *typedIRManualMaintenanceReport
	ownedPrior *typedIROwnedMaintenanceReport
	derivedPrior *typedIROwnedDerivedMaintenanceReport
	derivedPriorPhysical *typedIROwnedDerivedPhysicalReceipt
	sourceSHA, compilerSHA, entryPackage string
	original *typedIRManualPlan
	manifestPath, manualSHA string
	candidate *typedIRManualDecl
}

func typedIRMaintenanceDecode(raw []byte) (*typedIRManualMaintenanceReport,error) {
	check:=json.NewDecoder(bytes.NewReader(raw))
	if err:=typedIRManualJSONValue(check);err!=nil{return nil,err}
	if _,err:=check.Token();err!=io.EOF{return nil,fmt.Errorf("trailing maintenance report data")}
	var r typedIRManualMaintenanceReport
	d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
	if err:=d.Decode(&r);err!=nil{return nil,err}
	if (r.Schema!="go2rust-manual-maintenance/v1"&&r.Schema!=typedIRArchivedMaintenanceSchema&&r.Schema!="go2rust-manual-maintenance/v2"&&r.Schema!="go2rust-manual-maintenance/v3"&&r.Schema!="go2rust-manual-maintenance/v4"&&r.Schema!="go2rust-manual-maintenance/v5")||r.EntryPackage==""||!typedIRManualCanonicalDigest(r.SourceSHA256)||
		!typedIRManualCanonicalDigest(r.CompilerSHA256)||r.CandidateID!=""||r.CandidateStatus!=""||
		r.CandidateOriginalRust!=""||r.CandidateOriginalRustSHA256!=""||
		r.ManualManifestSHA256!=""&&!typedIRManualCanonicalDigest(r.ManualManifestSHA256)||
		r.GeneratedBodies<0||r.ManualBodies<0||r.Declarations==nil||r.Promoted==nil{
		return nil,fmt.Errorf("previous output is not an active original maintenance generation")
	}
	// Receiver fields are explicit only in the new method-aware report.
	var rawRows struct{Declarations []map[string]json.RawMessage `json:"declarations"`}
	if err:=json.Unmarshal(raw,&rawRows);err!=nil||len(rawRows.Declarations)!=len(r.Declarations){return nil,fmt.Errorf("different actual prior declaration rows")}
	manual,mediated:=0,0
	for j,a:=range r.Declarations{
		_,hasType:=rawRows.Declarations[j]["receiver_type"];_,hasMode:=rawRows.Declarations[j]["receiver_mode"]
		id:="go.func/v1:"+a.Package+"#"+a.Function
		if hasType||hasMode{
			if (r.Schema!="go2rust-manual-maintenance/v3"&&r.Schema!="go2rust-manual-maintenance/v4")||!hasType||!hasMode||!token.IsIdentifier(a.ReceiverType)||a.ReceiverType=="_"||(a.ReceiverMode!=typedIRManualValueReceiverMode&&(r.Schema!="go2rust-manual-maintenance/v4"||a.ReceiverMode!=typedIRManualPointerReceiverMode)){return nil,fmt.Errorf("different previous explicit method receiver")}
			id="go.method/v1:"+a.Package+"#"+a.ReceiverType+"."+a.Function
		}else if a.ReceiverType!=""||a.ReceiverMode!=""{return nil,fmt.Errorf("different previous explicit method receiver")}
		_,hasResults:=rawRows.Declarations[j]["result_modes"];_,hasResultSemantics:=rawRows.Declarations[j]["checked_result_semantics_sha256"]
		if hasResults||hasResultSemantics{
			if r.Schema!="go2rust-manual-maintenance/v5"||!hasResults||!hasResultSemantics||hasType||hasMode||a.Ownership!="manual"||!typedIRManualFreshBytesErrorModes(a.ResultModes)||!typedIRManualCanonicalDigest(a.CheckedResultSemanticsSHA256){return nil,fmt.Errorf("different previous explicit mediated result ownership or checked semantics")}
			mediated++
		}else if a.ResultModes!=nil||a.CheckedResultSemanticsSHA256!=""{return nil,fmt.Errorf("unexpected previous mediated result fields")}
		if a.ID!=id||a.Package==""||a.Function==""||
			j>0&&r.Declarations[j-1].ID>=a.ID||
			!typedIRManualCanonicalDigest(a.SignatureSHA256)||!typedIRManualCanonicalDigest(a.DeclarationSHA256)||
			!typedIRManualCanonicalDigest(a.BodySHA256)||!typedIRManualCanonicalDigest(a.GoSHA256)||
			!typedIRManualRelative(a.GoFile,".go")||!version.IsValid(a.GoFileVersion)||a.Modes==nil{
			return nil,fmt.Errorf("different previous explicit declaration identity")
		}
		switch a.Ownership{
		case "manual":
			manual++
			if a.RustInput==""||!typedIRManualCanonicalDigest(a.RustSHA256)||a.WrapperPath==""||a.SnapshotPath==""{
				return nil,fmt.Errorf("incomplete previous manual source ownership")
			}
		case "generated":
			if a.RustInput!=""||a.RustSHA256!=""||a.WrapperPath!=""||a.SnapshotPath!=""{
				return nil,fmt.Errorf("generated declaration claims a manual asset")
			}
		default:return nil,fmt.Errorf("different previous declaration ownership")
		}
	}
	if manual!=r.ManualBodies{return nil,fmt.Errorf("different previous manual body census")}
	if (r.Schema=="go2rust-manual-maintenance/v5")!=(mediated>0){return nil,fmt.Errorf("different previous mediated result census")}
	if err:=typedIRMaintenanceValidateExtendedReport(&r);err!=nil{return nil,err}
	// Historical v2 initializer rows predate the checked semantic witness.
	// Read their actual legacy format without treating an explicitly empty
	// or null current witness as authenticated evidence.
	var physical struct{Initializers []map[string]json.RawMessage `json:"initializers"`}
	if err:=json.Unmarshal(raw,&physical);err!=nil||len(physical.Initializers)!=len(r.Initializers){return nil,fmt.Errorf("different previous physical initializer report")}
	for j,row:=range physical.Initializers{
		if _,present:=row["checked_semantics_sha256"];present&&!typedIRManualCanonicalDigest(r.Initializers[j].CheckedSemanticsSHA256){return nil,fmt.Errorf("invalid explicit previous initializer checked semantic witness")}
	}
	return &r,nil
}

// Bind the actual module configuration before the source-selection Go
// command. Distinguish an absent go.sum from an empty regular file and
// never follow a replacement/symlink. The same bytes are verified after
// the metadata command and again immediately before publication.
func typedIRCaptureMaintenanceModules(root string)(typedIRMaintenanceModuleSnapshot,error){
	m:=typedIRMaintenanceModuleSnapshot{root:root}
	for _,name:=range []string{"go.mod","go.sum"}{
		physical:=filepath.Join(root,name)
		info,err:=os.Lstat(physical)
		if os.IsNotExist(err)&&name=="go.sum"{
			m.files=append(m.files,typedIRMaintenanceModuleFile{path:name,absent:true});continue
		}
		if err!=nil{return m,err}
		actual,err:=filepath.EvalSymlinks(physical)
		if err!=nil||actual!=physical||!info.Mode().IsRegular(){return m,fmt.Errorf("noncanonical maintenance module input %s",name)}
		f,err:=os.Open(physical);if err!=nil{return m,err}
		opened,statErr:=f.Stat()
		if statErr!=nil||!opened.Mode().IsRegular()||!os.SameFile(info,opened){
			_ = f.Close();return m,fmt.Errorf("different maintenance module input while opening %s",name)
		}
		raw,readErr:=io.ReadAll(f)
		after,statErr:=f.Stat()
		closeErr:=f.Close()
		current,pathErr:=os.Lstat(physical)
		if readErr!=nil||statErr!=nil||closeErr!=nil||pathErr!=nil||!current.Mode().IsRegular()||
			!os.SameFile(opened,after)||!os.SameFile(opened,current)||opened.Size()!=int64(len(raw))||
			after.Size()!=opened.Size()||current.Size()!=opened.Size()||
			!info.ModTime().Equal(opened.ModTime())||!after.ModTime().Equal(opened.ModTime())||!current.ModTime().Equal(opened.ModTime()){
			return m,fmt.Errorf("maintenance module input changed while read: %s",name)
		}
		m.files=append(m.files,typedIRMaintenanceModuleFile{path:name,raw:raw})
	}
	return m,nil
}
func typedIRRecheckMaintenanceModules(root string,m *typedIRMaintenanceModuleSnapshot)error{
	if m==nil||m.root!=root||len(m.files)!=2{return fmt.Errorf("missing selected maintenance module input snapshot")}
	now,err:=typedIRCaptureMaintenanceModules(root)
	if err!=nil{return err}
	for j,old:=range m.files{
		current:=now.files[j]
		if current.path!=old.path||current.absent!=old.absent||!bytes.Equal(current.raw,old.raw){
			return fmt.Errorf("maintenance module input changed during translation: %s",old.path)
		}
	}
	return nil
}

// Selected physical Go bytes and the before-selection module snapshot,
// independent of output/cache locations and ephemeral IR IDs.
func typedIRMaintenanceSourceSHA(p *IRProgram, modules *typedIRMaintenanceModuleSnapshot)(string,error){
	if p==nil||p.Compiler==nil||p.StockProfile==nil{return "",fmt.Errorf("missing maintenance source owner")}
	if err:=typedIRRecheckMaintenanceModules(p.Compiler.root,modules);err!=nil{return "",err}
	type item struct{Path,SHA256 string}
	files:=[]item{}
	for _,f:=range p.Files[1:]{
		if f.Path==""||f.Source==nil{return "",fmt.Errorf("missing maintenance selected source")}
		files=append(files,item{f.Path,typedIRManualDigest(f.Source)})
	}
	for _,input:=range modules.files{
		digest:="absent";if !input.absent{digest=typedIRManualDigest(input.raw)}
		files=append(files,item{input.path,digest})
	}
	sort.Slice(files,func(i,j int)bool{return files[i].Path<files[j].Path})
	for j:=1;j<len(files);j++{if files[j-1].Path==files[j].Path{return "",fmt.Errorf("duplicate maintenance source path")}}
	q:=p.StockProfile
	raw,err:=json.Marshal(struct{
		Files []item
		GoVersion,GoOS,GoArch,GoFlags string
		IntBits int
	}{files,q.GoVersion,q.GoOS,q.GoArch,q.GoFlags,p.IntBits})
	if err!=nil{return "",err};return typedIRManualDigest(raw),nil
}

func typedIRMaintenanceOrigin(p *IRProgram,row typedIRManualContractRow)(*types.Func,error){
	if row.ReceiverType!=""{return typedIRManualMethodOrigin(p,row.Package,row.ReceiverType,row.Function,row.ReceiverMode)}
	var found *types.Func
	for _,f:=range p.Files[1:]{
		q:=p.SourcePackage(f.Package)
		if q==nil||q.Type==nil||q.Type.Path()!=row.Package{continue}
		o,_:=q.Type.Scope().Lookup(row.Function).(*types.Func)
		if o==nil||o.Origin()!=o||found!=nil&&found!=o{return nil,fmt.Errorf("different maintained declaration %s",row.ID)}
		found=o
	}
	if found==nil{return nil,fmt.Errorf("missing actual maintained declaration %s",row.ID)}
	return found,nil
}
func typedIRMaintenanceStale(old,now typedIRManualContractRow)error{
	if old.GoFileVersion!=now.GoFileVersion{
		return fmt.Errorf("stale manual contract %s: effective Go file language version changed",old.ID)
	}
	if old.ID!=now.ID||old.ReceiverType!=now.ReceiverType||old.ReceiverMode!=now.ReceiverMode||old.SignatureSHA256!=now.SignatureSHA256{
		return fmt.Errorf("stale manual contract %s: signature changed",old.ID)
	}
	if (old.ResultModes==nil)!=(now.ResultModes==nil){return fmt.Errorf("stale manual contract %s: explicit result ownership changed",old.ID)}
	if old.ResultModes!=nil&&(!typedIRManualFreshBytesErrorModes(old.ResultModes)||!typedIRManualFreshBytesErrorModes(now.ResultModes)||!typedIRManualCanonicalDigest(old.CheckedResultSemanticsSHA256)||old.CheckedResultSemanticsSHA256!=now.CheckedResultSemanticsSHA256){return fmt.Errorf("stale manual contract %s: checked result semantics changed",old.ID)}
	if old.DeclarationSHA256!=now.DeclarationSHA256||old.BodySHA256!=now.BodySHA256{
		return fmt.Errorf("stale manual contract %s: declaration/body changed",old.ID)
	}
	return nil
}

// The fixed maintenance host is Linux. Hash the actually executing
// compiler through its opened proc executable handle, not a pathname
// that another build or rename might replace.
func typedIRMaintenanceCompilerSHA()(string,error){
	f,err:=os.Open("/proc/self/exe");if err!=nil{return "",fmt.Errorf("missing actual running maintenance compiler: %w",err)}
	before,err:=f.Stat()
	if err!=nil||!before.Mode().IsRegular(){_ = f.Close();return "",fmt.Errorf("missing actual regular running maintenance compiler")}
	raw,readErr:=io.ReadAll(f)
	after,statErr:=f.Stat()
	closeErr:=f.Close()
	if readErr!=nil||statErr!=nil||closeErr!=nil||!after.Mode().IsRegular()||
		!os.SameFile(before,after)||before.Size()!=int64(len(raw))||after.Size()!=before.Size()||
		!before.ModTime().Equal(after.ModTime())||len(raw)==0{
		return "",fmt.Errorf("actual running maintenance compiler changed while read")
	}
	return typedIRManualDigest(raw),nil
}

func typedIRMaintenanceEntryPackage(p *IRProgram)(string,error){
	if p==nil||p.Compiler==nil||p.Entry==0||int(p.Entry)>=len(p.Symbols)||len(p.TestRoots)!=0{return "",fmt.Errorf("maintenance requires an ordinary typed-ir command")}
	source:=p.SourcePackage(p.Symbols[p.Entry].Package)
	if source==nil||source.Type==nil||source.Type.Name()!="main"||source.Type.Path()==""{return "",fmt.Errorf("missing actual maintenance command owner")}
	return source.Type.Path(),nil
}

func prepareTypedIRManualMaintenance(p *IRProgram,opts typedIRMaintenanceOptions,out string,modules *typedIRMaintenanceModuleSnapshot)(*typedIRManualMaintenanceTxn,error){
	if !opts.Enabled{if opts.DependencyReview{return nil,fmt.Errorf("direct dependency review requires explicit ordinary active v1 maintenance")};if opts.PreviousLedgerSHA256!=""{return nil,fmt.Errorf("trusted previous ledger digest requires explicit V10-derived maintenance")};return nil,nil}
	if opts.DependencyReview&&(p==nil||p.archiveSource!=nil||p.ownedV7!=nil||p.externalPlan!=nil||p.externalValueStartup!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceModules!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||opts.Candidate!=""||opts.PreviousLedgerSHA256!=""){return nil,fmt.Errorf("direct dependency review requires actual ordinary active v1 manual body maintenance")}
	derived:=p!=nil&&p.ownedV7!=nil&&p.ownedV7.manifest.Schema==typedIROwnedV10Schema
	if derived&&opts.Previous!=""&&!typedIRManualCanonicalDigest(opts.PreviousLedgerSHA256){return nil,fmt.Errorf("V10-derived previous generation requires explicit trusted previous ownership ledger SHA256")}
	if opts.PreviousLedgerSHA256!=""&&(!derived||opts.Previous==""){return nil,fmt.Errorf("trusted previous ledger digest is only for V10-derived previous generation")}
	entryPackage,err:=typedIRMaintenanceEntryPackage(p);if err!=nil{return nil,err}
	dst,err:=filepath.Abs(out);if err!=nil{return nil,err}
	parent,err:=filepath.EvalSymlinks(filepath.Dir(dst));if err!=nil||parent!=filepath.Dir(dst){return nil,fmt.Errorf("maintenance output parent must be canonical")}
	if _,err=os.Lstat(dst);!os.IsNotExist(err){return nil,fmt.Errorf("maintenance output must be a new directory")}
	if in(dst,p.Compiler.root)||in(p.Compiler.root,dst){return nil,fmt.Errorf("maintenance generated output must be separate from original source")}
	var archiveReceipt []byte
	if archive:=p.archiveSource;archive!=nil{
		if archive.compatibility!=nil{return nil,fmt.Errorf("archived v1 maintenance requires current runtime defaults")}
		checked,err:=archive.output(dst);if err!=nil||checked!=dst{return nil,fmt.Errorf("different archived maintenance output custody")}
		archiveReceipt,err=archive.sourceReceipt(p);if err!=nil{return nil,err}
	}
	source,err:=typedIRMaintenanceSourceSHA(p,modules);if err!=nil{return nil,err}
	compilerSHA,err:=typedIRMaintenanceCompilerSHA();if err!=nil{return nil,err}
	t:=&typedIRManualMaintenanceTxn{p:p,modules:modules,opts:opts,out:dst,sourceSHA:source,compilerSHA:compilerSHA,entryPackage:entryPackage}
	if p.ownedV7!=nil&&(!typedIROwnedMaintenanceSchemaSupported(p.ownedV7.manifest.Schema)||opts.Candidate!=""){return nil,fmt.Errorf("owned resource maintenance requires explicit v7 or V10-derived regeneration only")}
	if opts.Previous!=""{
		t.previous,err=filepath.Abs(opts.Previous);if err!=nil{return nil,err}
		if in(t.previous,dst)||in(dst,t.previous)||in(t.previous,p.Compiler.root)||in(p.Compiler.root,t.previous){return nil,fmt.Errorf("maintenance original source, output and previous generation must be disjoint")}
		if archive:=p.archiveSource;archive!=nil{
			actual,e:=filepath.EvalSymlinks(t.previous)
			if e!=nil||actual!=t.previous||in(archive.cache,t.previous)||in(t.previous,archive.cache){
				return nil,fmt.Errorf("archived maintenance previous generation must be canonical and outside the original module cache")
			}
		}
		if p.ownedV7!=nil{
			if p.ownedV7.manifest.Schema==typedIROwnedV10Schema{err=t.readDerivedPrior()}else{err=t.readOwnedPrior()};if err!=nil{return nil,err};return t,nil
		}
		t.previousFiles,err=typedIRProjectReadPrevious(t.previous);if err!=nil{return nil,err}
		t.prior,err=typedIRMaintenanceDecode(t.previousFiles[typedIRManualMaintenancePath]);if err!=nil{return nil,err}
		// In the first archived lifecycle, the selected module archive
		// closure is held fixed. Local caller-only source edits remain
		// permitted. Never silently cross the local/archive profile or
		// upgrade a previous archived body to a different module version.
		priorArchive,hasArchive:=t.previousFiles["go2rust-ordinary-archive-source.json"]
		if p.archiveSource!=nil{
			if t.prior.Schema!=typedIRArchivedMaintenanceSchema||!hasArchive||!bytes.Equal(priorArchive,archiveReceipt){
				return nil,fmt.Errorf("archived v1 maintenance requires the same actual archive source receipt as the previous active generation")
			}
		}else if hasArchive||t.prior.Schema==typedIRArchivedMaintenanceSchema{return nil,fmt.Errorf("previous archived maintenance requires the actual same archive command profile")}
		if t.prior.EntryPackage!=t.entryPackage{return nil,fmt.Errorf("previous maintenance command package changed")}
		// Prior rows compare actual source, never grant a new owner.
		for _,previous:=range t.prior.Declarations{
			if previous.Ownership!="manual"{continue}
			o,err:=typedIRMaintenanceOrigin(p,previous.typedIRManualContractRow)
			if err!=nil{return nil,fmt.Errorf("stale manual contract %s: declaration missing or changed",previous.ID)}
			var now typedIRManualContractRow
			if previous.ResultModes!=nil{now,err=typedIRManualFreshResultMaintenanceContractForOrigin(p,o,previous.Modes,previous.ResultModes)}else if previous.ReceiverMode==typedIRManualPointerReceiverMode{now,err=typedIRManualPointerMethodMaintenanceContractForOrigin(p,o,previous.Modes)}else{now,err=typedIRManualMaintenanceContractForOrigin(p,o,previous.Modes)}
			if err!=nil{return nil,fmt.Errorf("stale manual contract %s: signature changed (%s)",previous.ID,err)}
			if err=typedIRMaintenanceStale(previous.typedIRManualContractRow,now);err!=nil{return nil,err}
		}
		if err=t.checkPriorInitializers();err!=nil{return nil,err}
	}
	candidateSchema:="go2rust-manual-maintenance/v1"
	if p.archiveSource!=nil{candidateSchema=typedIRArchivedMaintenanceSchema}
	if opts.Candidate!=""&&(t.prior==nil||t.prior.Schema!=candidateSchema){
		return nil,fmt.Errorf("manual candidate requires a verified previous active v1 generation")
	}
	return t,nil
}

// Validate the actual existing v1 plan first, then remove only one original
// body in the separate candidate graph. The original plan and on-disk
// manifest are retained and rechecked even if no manual body remains.
func(t *typedIRManualMaintenanceTxn) attach()error{
	if t==nil{return nil}
	p:=t.p
	if p.ownedV7!=nil{if p.ownedV7.manifest.Schema==typedIROwnedV10Schema{return t.attachDerived()};return t.attachOwned()}
	methodProfile:=""
	if t.opts.DependencyReview&&p.manualPlan==nil{return fmt.Errorf("direct dependency review requires actual ordinary active v1 manual body ownership")}
	if p.manualPlan!=nil{
		m,err:=typedIRManualDecode(p.manualPlan.manifest);if err!=nil{return err}
		if t.opts.DependencyReview&&(m.Schema!="go2rust-manual-adapters/v1"||len(p.manualPlan.decls)==0||len(m.Initializers)!=0||len(m.Omissions)!=0||p.manualPlan.bodylessOnly){return fmt.Errorf("direct dependency review requires actual ordinary active v1 manual body ownership")}
		if m.Schema=="go2rust-manual-adapters/v4"{methodProfile="go2rust-manual-maintenance/v3"}
		if m.Schema=="go2rust-manual-adapters/v5"{methodProfile="go2rust-manual-maintenance/v4"}
		if m.Schema=="go2rust-manual-adapters/v6"{methodProfile="go2rust-manual-maintenance/v5"}
		if t.opts.Candidate!=""&&(m.Schema!="go2rust-manual-adapters/v1"||len(m.Initializers)!=0||len(m.Omissions)!=0){
			return fmt.Errorf("candidate selection currently supports ordinary manual v1 function bodies only")
		}
		t.original=p.manualPlan;t.manifestPath=p.manualManifestPath
		t.manualSHA=typedIRManualDigest(t.original.manifest)
		if in(t.original.root,t.out)||in(t.out,t.original.root)||t.previous!=""&&(in(t.original.root,t.previous)||in(t.previous,t.original.root)){
			return fmt.Errorf("manual overlay must be separate from generated outputs")
		}
		for _,d:=range t.original.decls{
			if in(t.out,d.physicalRust)||in(t.out,t.manifestPath)||
				t.previous!=""&&(in(t.previous,d.physicalRust)||in(t.previous,t.manifestPath)){
				return fmt.Errorf("user-owned manual input cannot be inside a generated output")
			}
		}
		for _,d:=range t.original.initializers{
			if in(t.out,d.physicalRust)||in(t.out,t.manifestPath)||
				t.previous!=""&&(in(t.previous,d.physicalRust)||in(t.previous,t.manifestPath)){
				return fmt.Errorf("user-owned manual initializer input cannot be inside a generated output")
			}
		}
	}
	if t.prior!=nil{
		if t.prior.Schema=="go2rust-manual-maintenance/v5"||methodProfile=="go2rust-manual-maintenance/v5"{if t.prior.Schema!=methodProfile{return fmt.Errorf("mediated result maintenance requires a separate reviewed new baseline")}}
		priorMethod:=t.prior.Schema=="go2rust-manual-maintenance/v3"||t.prior.Schema=="go2rust-manual-maintenance/v4"||t.prior.Schema=="go2rust-manual-maintenance/v5"
		if priorMethod||methodProfile!=""{if t.prior.Schema!=methodProfile{return fmt.Errorf("method maintenance selection requires a separate reviewed new baseline")}}
	}
	if methodProfile=="go2rust-manual-maintenance/v5"&&t.opts.Candidate!=""{return fmt.Errorf("mediated result maintenance is report/regeneration only")}
	if methodProfile!=""&&t.opts.Candidate!=""{return fmt.Errorf("method maintenance is report/regeneration only")}
	if t.opts.Candidate==""{return nil}
	if t.original==nil||t.prior==nil||t.prior.SourceSHA256!=t.sourceSHA||t.prior.ManualManifestSHA256!=t.manualSHA||t.prior.ManualBodies!=len(t.original.decls){
		return fmt.Errorf("candidate requires the same original source and active manual manifest as its previous generation")
	}
	for _,d:=range t.original.decls{
		row,err:=typedIRManualMaintenanceContract(d);if err!=nil{return err}
		observed:=false
		for _,old:=range t.prior.Declarations{if old.ID==row.ID&&old.Ownership=="manual"{
			if err=typedIRMaintenanceStale(old.typedIRManualContractRow,row);err!=nil{return err}
			if old.RustSHA256!=d.spec.RustSHA256{return fmt.Errorf("candidate manual source differs from previous active generation")}
			observed=true
		}}
		if !observed{return fmt.Errorf("candidate active manual set differs from previous generation")}
		if row.ID==t.opts.Candidate{
			if t.candidate!=nil{return fmt.Errorf("duplicate actual maintenance candidate")}
			t.candidate=d
		}
	}
	if t.candidate==nil{return fmt.Errorf("unknown explicit manual candidate %s",t.opts.Candidate)}
	remaining,err:=typedIRMaintenanceWithoutCandidate(t.original,t.candidate)
	if err!=nil{return err}
	if len(remaining.decls)==0{
		p.manualPlan=nil;p.manualManifestPath="";p.manualBodies=nil
	}else{p.manualPlan=remaining}
	return nil
}

// The active plan is an independent candidate graph. Existing graph and
// ABI checks require exactly dense physical adapter IDs, not the old
// plan's positions after removing a preceding declaration. Neither the
// retained original plan nor either of its declaration maps is mutated.
func typedIRMaintenanceWithoutCandidate(original *typedIRManualPlan,removed *typedIRManualDecl)(*typedIRManualPlan,error){
	if original==nil||removed==nil||removed.origin==nil||original.byOrigin[removed.origin]!=removed||
		len(original.decls)!=len(original.byOrigin)||len(original.initializers)!=0||len(original.omissions)!=0{
		return nil,fmt.Errorf("different original manual candidate plan")
	}
	remaining:=*original
	remaining.manifest=append([]byte(nil),original.manifest...)
	remaining.decls=nil
	remaining.byOrigin=map[*types.Func]*typedIRManualDecl{}
	remaining.byInitializer=map[*types.Initializer]*typedIRManualInitializerDecl{}
	found:=false
	for j,d:=range original.decls{
		if d==nil||d.origin==nil||d.program!=original.program||d.id!=j+1||original.byOrigin[d.origin]!=d{
			return nil,fmt.Errorf("different actual original candidate declaration order")
		}
		if d==removed{found=true;continue}
		copyDecl:=*d
		copyDecl.id=len(remaining.decls)+1
		copyDecl.spec.Args=append([]typedIRManualArgMode{},d.spec.Args...)
		copyDecl.rust=append([]byte(nil),d.rust...)
		remaining.decls=append(remaining.decls,&copyDecl)
		remaining.byOrigin[d.origin]=&copyDecl
	}
	if !found||len(remaining.decls)!=len(original.decls)-1{
		return nil,fmt.Errorf("missing actual candidate declaration")
	}
	return &remaining,nil
}
func(t *typedIRManualMaintenanceTxn) recheck()error{
	if t==nil{return nil}
	entry,err:=typedIRMaintenanceEntryPackage(t.p);if err!=nil{return err}
	if entry!=t.entryPackage{return fmt.Errorf("maintenance command package changed during translation")}
	sha,err:=typedIRMaintenanceSourceSHA(t.p,t.modules);if err!=nil{return err}
	if sha!=t.sourceSHA{return fmt.Errorf("maintenance source changed during translation")}
	if t.original==nil{return nil}
	actual,raw,err:=typedIRManualInputBytes(t.p,t.manifestPath);if err!=nil{return err}
	if actual!=t.manifestPath||!bytes.Equal(raw,t.original.manifest){return fmt.Errorf("manual maintenance input manifest changed during translation")}
	return t.original.recheckSources()
}

func typedIRMaintenanceGenerated(p *IRProgram,b *typedIRInstanceBindings,o *types.Func)(*IRFunction,error){
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||o==nil{return nil,fmt.Errorf("missing actual generated declaration owner")}
	i,ok:=b.Graph.concreteOrigin(o,nil);sym:=b.functions[i]
	if !ok||sym==0||int(sym)>=len(p.Symbols){return nil,fmt.Errorf("manual candidate not actually reached")}
	f:=p.Function(sym)
	if f==nil||f.ManualAdapter!=0||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||
		p.manualBodies[sym]!=nil||p.Symbols[sym].Object!=o{
		return nil,fmt.Errorf("manual candidate does not have an actual reached generated body")
	}
	for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRManualInvoke{
		return nil,fmt.Errorf("candidate generated body includes a manual invocation")
	}}}
	return f,nil
}
func typedIRMaintenanceCounterpart(p *IRProgram,f *IRFunction,goFile string)(string,error){
	if f==nil||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Path!=goFile{return "",fmt.Errorf("different maintained declaration counterpart")}
	for _,entry:=range p.Compiler.manifest{if entry.Go==goFile{
		if len(p.Compiler.files[entry.Rust])==0{return "",fmt.Errorf("missing actual maintained Rust counterpart")}
		return entry.Rust,nil
	}}
	return "",fmt.Errorf("missing actual maintained source counterpart")
}

func(t *typedIRManualMaintenanceTxn) finish(b *typedIRInstanceBindings,maps ...*typedIRRustSourceMapCapture)(*typedIRManualMaintenanceReport,[]typedIRProjectChange,error){
	if len(maps)>1{return nil,nil,fmt.Errorf("duplicate maintenance Rust source-map capture")}
	var capture *typedIRRustSourceMapCapture
	if len(maps)==1{capture=maps[0]}
	if t==nil{
		if capture!=nil{return nil,nil,fmt.Errorf("deferred Rust source map has no maintenance owner")}
		return nil,nil,nil
	}
	if capture!=nil&&(capture.maintenance!=t||capture.p!=t.p||capture.b!=b||capture.finished){
		return nil,nil,fmt.Errorf("different actual deferred maintenance Rust source-map capture")
	}
	if err:=t.recheck();err!=nil{return nil,nil,err}
	p:=t.p;files:=p.Compiler.files
	if p.ownedV7!=nil{if capture!=nil{return nil,nil,fmt.Errorf("owned resource maintenance does not admit Rust source-map profile")};if p.ownedV7.manifest.Schema==typedIROwnedV10Schema{return t.finishDerived(b)};return t.finishOwned(b)}
	if archive:=p.archiveSource;archive!=nil{
		if archive.compatibility!=nil{return nil,nil,fmt.Errorf("different archived v1 maintenance output profile")}
		expected,err:=archive.sourceReceipt(p)
		if err!=nil||!bytes.Equal(files["go2rust-ordinary-archive-source.json"],expected){return nil,nil,fmt.Errorf("missing exact actual archived maintenance source receipt before ownership")}
	}
	r:=&typedIRManualMaintenanceReport{Schema:"go2rust-manual-maintenance/v1",EntryPackage:t.entryPackage,SourceSHA256:t.sourceSHA,
		CompilerSHA256:t.compilerSHA,ManualManifestSHA256:t.manualSHA,CandidateID:t.opts.Candidate,
		Promoted:[]string{},Declarations:[]typedIRManualMaintenanceRow{}}
	if p.archiveSource!=nil{r.Schema=typedIRArchivedMaintenanceSchema}
	rows:=map[string]typedIRManualMaintenanceRow{}
	extras:=[]typedIRProjectArtifactOrigin{}
	if p.manualPlan!=nil{
		var receipt typedIRManualAssetReceipt
		if err:=json.Unmarshal(files["go2rust-manual-adapters.json"],&receipt);err!=nil{return nil,nil,err}
		wantSchema:="go2rust-manual-adapters/receipt-v1"
		if len(p.manualPlan.initializers)!=0{wantSchema="go2rust-manual-adapters/receipt-v2"}
		manifest,err:=typedIRManualDecode(p.manualPlan.manifest);if err!=nil{return nil,nil,err}
		if manifest.Schema=="go2rust-manual-adapters/v4"{wantSchema="go2rust-manual-adapters/receipt-v3";r.Schema="go2rust-manual-maintenance/v3"}
		if manifest.Schema=="go2rust-manual-adapters/v5"{wantSchema="go2rust-manual-adapters/receipt-v4";r.Schema="go2rust-manual-maintenance/v4"}
		if manifest.Schema=="go2rust-manual-adapters/v6"{wantSchema="go2rust-manual-adapters/receipt-v5";r.Schema="go2rust-manual-maintenance/v5"}
		if receipt.Schema!=wantSchema||receipt.ManifestSHA256!=t.manualSHA||
			len(receipt.Adapters)!=len(p.manualPlan.decls){return nil,nil,fmt.Errorf("different actual manual emission receipt")}
		borrow,mediated:=false,false
		for _,d:=range p.manualPlan.decls{borrow=borrow||d.spec.ReceiverMode==typedIRManualPointerReceiverMode;mediated=mediated||d.spec.Results!=nil}
		if mediated{
			if receipt.ResultRuntimePath!="src/go_manual_results.rs"||receipt.ResultRuntimeSHA256!=typedIRManualDigest(typedIRManualResultRuntime)||typedIRManualDigest(files[receipt.ResultRuntimePath])!=receipt.ResultRuntimeSHA256{return nil,nil,fmt.Errorf("different actual mediated result runtime receipt")}
		}else if receipt.ResultRuntimePath!=""||receipt.ResultRuntimeSHA256!=""{return nil,nil,fmt.Errorf("unexpected mediated result runtime receipt")}
		if borrow{
			if receipt.ReceiverRuntimePath!="src/go_manual_receiver.rs"||receipt.ReceiverRuntimeSHA256!=typedIRManualDigest(typedIRManualReceiverRuntime)||
				typedIRManualDigest(files[receipt.ReceiverRuntimePath])!=receipt.ReceiverRuntimeSHA256{return nil,nil,fmt.Errorf("different actual scoped receiver runtime receipt")}
		}else if receipt.ReceiverRuntimePath!=""||receipt.ReceiverRuntimeSHA256!=""{return nil,nil,fmt.Errorf("unexpected scoped receiver runtime receipt")}
		for _,d:=range p.manualPlan.decls{
			contract,err:=typedIRManualMaintenanceContract(d);if err!=nil{return nil,nil,err}
			var actual *typedIRManualArtifact
			for _,a:=range receipt.Adapters{if a!=nil&&a.GoPackage==contract.Package&&a.Function==contract.Function&&a.ReceiverType==contract.ReceiverType&&a.ReceiverMode==contract.ReceiverMode{
				if actual!=nil{return nil,nil,fmt.Errorf("duplicate actual manual asset receipt")};actual=a
			}}
			if actual==nil||actual.GoFile!=contract.GoFile||actual.GoSHA256!=contract.GoSHA256||
				actual.RustSHA256!=d.spec.RustSHA256||actual.Role!="manual"||
				typedIRManualDigest(files[actual.SourcePath])!=actual.RustSHA256||
				typedIRManualDigest(files[actual.WrapperPath])!=actual.WrapperSHA256{
				return nil,nil,fmt.Errorf("different actual manual source ownership")
			}
			if (actual.ResultModes==nil)!=(d.spec.Results==nil)||(actual.FreshResultSource==nil)!=(d.spec.Results==nil)||(actual.FreshResultErrorBridge==nil)!=(d.spec.Results==nil){return nil,nil,fmt.Errorf("different exact emitted mediated result source receipt")}
			if d.spec.Results!=nil{
				if !typedIRManualFreshBytesErrorModes(actual.ResultModes)||actual.FreshResultSource.ID!=contract.ID||actual.FreshResultSource.CheckedResultSemanticsSHA256!=contract.CheckedResultSemanticsSHA256{return nil,nil,fmt.Errorf("different actual mediated result ownership contract")}
				source,err:=d.freshResult.receipt();if err!=nil{return nil,nil,err}
				before,err:=json.Marshal(source);if err!=nil{return nil,nil,err}
				after,err:=json.Marshal(actual.FreshResultSource);if err!=nil{return nil,nil,err}
				if !bytes.Equal(before,after){return nil,nil,fmt.Errorf("different exact actual original mediated result source receipt")}
				bridge:=actual.FreshResultErrorBridge
				if bridge.Schema!="go2rust-manual-fresh-result-error-bridge/v1"||bridge.ID!=contract.ID||bridge.ExistingNewSites==nil||
					source.FreshTextError&&(bridge.Family!="canonical_fresh_text"||bridge.ErrorMethod==0||len(bridge.ExistingNewSites)==0)||
					!source.FreshTextError&&(bridge.Family!="nil_only"||bridge.ErrorMethod!=0||len(bridge.ExistingNewSites)!=0){return nil,nil,fmt.Errorf("different actual mediated result error family receipt")}
			}
			bound:=p.manualBodies[actual.Symbol]
			if bound==nil||bound.decl!=d||bound.function==nil||bound.function.Instance!=actual.Instance||bound.bindings!=b||actual.NeedsReceiverBorrow!=(d.spec.ReceiverMode==typedIRManualPointerReceiverMode){
				return nil,nil,fmt.Errorf("different actual manual source binding")
			}
			cp,err:=typedIRMaintenanceCounterpart(p,bound.function,contract.GoFile);if err!=nil{return nil,nil,err}
			if cp!=actual.OriginalRust{return nil,nil,fmt.Errorf("different manual counterpart")}
			input,err:=filepath.Rel(p.Compiler.root,d.physicalRust);if err!=nil||!in(p.Compiler.root,d.physicalRust){return nil,nil,fmt.Errorf("different actual manual input path")}
			input=filepath.ToSlash(input)
			rows[contract.ID]=typedIRManualMaintenanceRow{typedIRManualContractRow:contract,
				Ownership:"manual",Counterpart:cp,RustInput:input,RustSHA256:actual.RustSHA256,
				WrapperPath:actual.WrapperPath,SnapshotPath:actual.SourcePath}
			extras=append(extras,typedIRProjectArtifactOrigin{Path:actual.WrapperPath,Role:"manual_wrapper",Owner:contract.ID,Input:input},
				typedIRProjectArtifactOrigin{Path:actual.SourcePath,Role:"manual_snapshot",Owner:contract.ID,Input:input})
		}
	}
	// Report actual generated bodies. Only ordinary source functions in
	// the existing manual ABI have stable contract rows; other generated
	// concrete bodies are counted without implying manual support.
	for _,f:=range p.Functions{
		if f.ManualAdapter!=0{r.ManualBodies++;continue}
		r.GeneratedBodies++
		if f.Symbol==p.Entry||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||f.InitOwner||f.Closure!=0||f.Decl==nil{continue}
		o,_:=p.Symbols[f.Symbol].Object.(*types.Func)
		if o==nil||o.Origin()!=o{continue}
		sig,_:=o.Type().(*types.Signature)
		if sig==nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Recv()!=nil&&r.Schema!="go2rust-manual-maintenance/v3"&&r.Schema!="go2rust-manual-maintenance/v4"{continue}
		modes:=make([]typedIRManualArgMode,sig.Params().Len())
		for j:=range modes{if typedIRManualVisibleBytes(sig.Params().At(j).Type()){modes[j]=typedIRManualVisibleBytesArg}else{modes[j]=typedIRManualValueArg}}
		pointerMethod:=false
		if sig.Recv()==nil{
			if err:=typedIRManualSignature(sig,modes);err!=nil{continue}
		}else if pointer,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);ok{
			if r.Schema!="go2rust-manual-maintenance/v4"{continue}
			receiver,_:=types.Unalias(pointer.Elem()).(*types.Named)
			if err:=typedIRManualPointerMethodSignature(sig,receiver,modes);err!=nil{continue}
			pointerMethod=true
		}else{
			receiver,_:=types.Unalias(sig.Recv().Type()).(*types.Named)
			if err:=typedIRManualValueMethodSignature(sig,receiver,modes);err!=nil{continue}
		}
		var contract typedIRManualContractRow
		var err error
		if pointerMethod{contract,err=typedIRManualPointerMethodMaintenanceContractForOrigin(p,o,modes)}else{contract,err=typedIRManualMaintenanceContractForOrigin(p,o,modes)}
		if err!=nil{continue} // generated but not a reported local ABI contract
		if _,exists:=rows[contract.ID];exists{return nil,nil,fmt.Errorf("duplicate maintained body identity")}
		if _,err=typedIRMaintenanceGenerated(p,b,o);err!=nil{return nil,nil,err}
		cp,err:=typedIRMaintenanceCounterpart(p,f,contract.GoFile);if err!=nil{return nil,nil,err}
		rows[contract.ID]=typedIRManualMaintenanceRow{typedIRManualContractRow:contract,Ownership:"generated",Counterpart:cp}
	}
	if t.candidate!=nil{
		actual,err:=typedIRMaintenanceGenerated(p,b,t.candidate.origin);if err!=nil{return nil,nil,err}
		if actual.Decl!=t.candidate.decl||actual.Body!=t.candidate.decl.Body{return nil,nil,fmt.Errorf("different candidate original generated body")}
		row,ok:=rows[t.opts.Candidate]
		if !ok||row.Ownership!="generated"{return nil,nil,fmt.Errorf("candidate is not an actual generated declaration")}
		before,err:=typedIRManualMaintenanceContract(t.candidate);if err!=nil{return nil,nil,err}
		if err=typedIRMaintenanceStale(before,row.typedIRManualContractRow);err!=nil{return nil,nil,err}
		r.CandidateStatus="compiler_generated_candidate_not_promoted"
		r.CandidateOriginalRust,err=filepath.Rel(p.Compiler.root,t.candidate.physicalRust);if err!=nil{return nil,nil,err}
		r.CandidateOriginalRust=filepath.ToSlash(r.CandidateOriginalRust)
		r.CandidateOriginalRustSHA256=t.candidate.spec.RustSHA256
	}
	if t.prior!=nil{
		if r.Schema=="go2rust-manual-maintenance/v5"&&r.ManualBodies!=t.prior.ManualBodies{return nil,nil,fmt.Errorf("mediated result maintenance ownership changed; explicit reviewed new baseline required")}
		if (r.Schema=="go2rust-manual-maintenance/v3"||r.Schema=="go2rust-manual-maintenance/v4")&&r.ManualBodies!=t.prior.ManualBodies{return nil,nil,fmt.Errorf("method maintenance ownership changed; explicit reviewed new baseline required")}
		for _,old:=range t.prior.Declarations{
			if old.Ownership!="manual"{continue}
			now,ok:=rows[old.ID];if !ok{return nil,nil,fmt.Errorf("previously manual declaration not reached: %s",old.ID)}
			if err:=typedIRMaintenanceStale(old.typedIRManualContractRow,now.typedIRManualContractRow);err!=nil{return nil,nil,err}
			if now.Ownership=="generated"{
				if r.Schema=="go2rust-manual-maintenance/v5"{return nil,nil,fmt.Errorf("mediated result maintenance promotion is not supported; explicit reviewed new baseline required: %s",old.ID)}
				if r.Schema=="go2rust-manual-maintenance/v3"||r.Schema=="go2rust-manual-maintenance/v4"{return nil,nil,fmt.Errorf("method maintenance promotion is not supported; explicit reviewed new baseline required: %s",old.ID)}
				if t.candidate!=nil&&old.ID!=t.opts.Candidate{return nil,nil,fmt.Errorf("candidate changed another manual owner")}
				if t.candidate==nil{
					physical,rust,err:=typedIRManualRustBytes(p.Compiler.root,old.RustInput)
					if err!=nil||typedIRManualDigest(rust)!=old.RustSHA256||in(t.out,physical)||in(t.previous,physical){
						return nil,nil,fmt.Errorf("explicit promotion must retain the previous user-owned Rust input: %s",old.ID)
					}
					r.Promoted=append(r.Promoted,old.ID)
				}
			}
		}
	}
	for _,row:=range rows{r.Declarations=append(r.Declarations,row)}
	sort.Slice(r.Declarations,func(i,j int)bool{return r.Declarations[i].ID<r.Declarations[j].ID})
	sort.Strings(r.Promoted)
	if err:=t.finishExtended(b,r,&extras);err!=nil{return nil,nil,err}
	if t.opts.DependencyReview{
		if capture!=nil{return nil,nil,fmt.Errorf("direct dependency review does not admit physical Rust source-map profile")}
		review,err:=t.directDependencyReview(r);if err!=nil{return nil,nil,err}
		if _,exists:=files[typedIRManualDirectDependencyReviewPath];exists{return nil,nil,fmt.Errorf("duplicate direct dependency review report")}
		raw,err:=json.MarshalIndent(review,"","  ");if err!=nil{return nil,nil,err}
		files[typedIRManualDirectDependencyReviewPath]=append(raw,'\n')
		r.dependencyReview=review
	}
	if p.archiveSource!=nil&&r.Schema!=typedIRArchivedMaintenanceSchema{return nil,nil,fmt.Errorf("different archived manual maintenance schema")}
	if _,exists:=files[typedIRManualMaintenancePath];exists{return nil,nil,fmt.Errorf("duplicate maintenance report")}
	raw,err:=json.MarshalIndent(r,"","  ");if err!=nil{return nil,nil,err}
	files[typedIRManualMaintenancePath]=append(raw,'\n')
	if capture!=nil{
		wantSchema:="go2rust-manual-maintenance/v1"
		if p.archiveSource!=nil{wantSchema=typedIRArchivedMaintenanceSchema}
		if r.Schema!=wantSchema{return nil,nil,fmt.Errorf("Rust source mapping requires the actual v1 maintenance output profile")}
		if err=capture.finish(files,p.Compiler.manifest);err!=nil{return nil,nil,err}
	}
	ownership,err:=typedIRProjectBuildOwnership(files,p.Compiler.manifest,extras);if err!=nil{return nil,nil,err}
	if capture!=nil{
		mapRaw:=files[typedIRRustSourceMapPath]
		actual,err:=typedIRRustSourceMapDecode(mapRaw);if err!=nil{return nil,nil,err}
		expected,err:=typedIRRustSourceMapMaintenanceOwnership(actual,mapRaw)
		if err!=nil||!bytes.Equal(expected,ownership){return nil,nil,fmt.Errorf("different independent maintenance source-map ownership envelopes")}
	}
	var changes []typedIRProjectChange
	if t.prior!=nil{
		current,err:=typedIRProjectReadPrevious(t.previous);if err!=nil{return nil,nil,err}
		if len(current)!=len(t.previousFiles){return nil,nil,fmt.Errorf("previous generation changed during translation")}
		for k,v:=range current{if old,ok:=t.previousFiles[k];!ok||!bytes.Equal(old,v){return nil,nil,fmt.Errorf("previous generation changed during translation: %s",k)}}
		changes,err=typedIRProjectCompareOwnership(t.previousFiles[typedIRProjectOwnershipPath],current,ownership)
		if err!=nil{return nil,nil,err}
	}
	files[typedIRProjectOwnershipPath]=ownership
	return r,changes,nil
}

func typedIRPrintManualMaintenance(r *typedIRManualMaintenanceReport,changes []typedIRProjectChange){
	if r==nil{return}
	if r.Schema=="go2rust-manual-maintenance/v2"{
		fmt.Printf("manual-maintenance: %d generated body owners, %d manually owned bodies, %d manually owned initializer values (%d mixed initializer owners)\n",
			r.GeneratedBodies,r.ManualBodies,r.ManualInitializers,r.MixedInitializerOwners)
	}else{fmt.Printf("manual-maintenance: %d generated bodies, %d manually owned bodies\n",r.GeneratedBodies,r.ManualBodies)}
	for _,row:=range r.Declarations{fmt.Printf("  %s %s\n",row.Ownership,row.ID)}
	for _,row:=range r.Initializers{fmt.Printf("  manual_initializer %s (InitOrder %d)\n",row.ID,row.InitOrdinal)}
	for _,row:=range r.Omissions{fmt.Printf("  omitted_unreached %s\n",row.ID)}
	if r.DependencyCapsule!=nil{fmt.Println("  fixed dependency capsule: existing explicit source/effect/provider authority retained")}
	if r.dependencyReview!=nil{
		changes,unknown:=0,0
		for _,owner:=range r.dependencyReview.Owners{changes+=len(owner.Changes);unknown+=len(owner.UnknownSites)}
		fmt.Printf("manual-dependency-review: %d direct declaration changes, %d unknown sites; %s; transitive dependencies not analyzed\n",changes,unknown,r.dependencyReview.PreviousObservation)
	}
	if r.CandidateID!=""{fmt.Printf("candidate %s: generated by this compiler; not promoted or behavior-qualified\n",r.CandidateID)}
	for _,id:=range r.Promoted{fmt.Printf("explicit generated ownership: %s (qualification still required)\n",id)}
	if changes!=nil{
		counts:=map[string]int{}
		for _,c:=range changes{counts[c.Status]++;if c.Status!="unchanged"{fmt.Printf("  %s %s\n",c.Status,c.Path)}}
		fmt.Printf("fresh regeneration: %d unchanged, %d changed, %d added, %d removed in new output; previous output retained\n",
			counts["unchanged"],counts["changed"],counts["added"],counts["removed"])
	}
}
