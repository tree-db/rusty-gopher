package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/types"
	"go/version"
	"path/filepath"
	"reflect"
	"sort"
)

// The first extended maintenance profile reports and regenerates existing
// v2/v3 selections. It does not introduce an initializer/provider/omission
// candidate, alter original startup order, or relax any existing source or
// dependency capsule proof.
type typedIRManualMaintenanceInitializerRow struct {
	typedIRManualInitializerContractRow
	Ownership string `json:"ownership"`
	Counterpart string `json:"counterpart"`
	InitOwnerCounterpart string `json:"init_owner_counterpart"`
	RustInput string `json:"rust_input"`
	RustSHA256 string `json:"rust_sha256"`
	WrapperPath string `json:"wrapper_path"`
	SnapshotPath string `json:"snapshot_path"`
}
type typedIRManualMaintenanceOmissionRow struct {
	ID string `json:"id"`
	Package string `json:"package"`
	Function string `json:"function"`
	ReceiverType string `json:"receiver_type"`
	Pointer bool `json:"pointer"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	GoFileVersion string `json:"go_file_version"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	BodySHA256 string `json:"body_sha256"`
	GoSignature string `json:"go_signature"`
	Ownership string `json:"ownership"`
}
type typedIRManualMaintenanceCapsuleContext struct {
	ManifestSHA256 string `json:"manifest_sha256"`
	NativeReceiptSHA256 string `json:"native_receipt_sha256"`
	NativeBinarySHA256 string `json:"native_binary_sha256"`
	SourceSnapshotSHA256 string `json:"source_snapshot_sha256"`
	ReceiptSHA256 string `json:"receipt_sha256"`
}

func typedIRMaintenanceOmissionID(pkg,receiver,name string)string{
	if receiver==""{return "go.func/v1:"+pkg+"#"+name}
	return "go.method/v1:"+pkg+"#"+receiver+"."+name
}
func typedIRMaintenanceValidateExtendedReport(r *typedIRManualMaintenanceReport)error{
	extended:=r.ManualInitializers!=0||r.MixedInitializerOwners!=0||len(r.Initializers)!=0||
		len(r.Omissions)!=0||r.OmissionReceiptSHA256!=""||r.DependencyCapsule!=nil
	if r.Schema=="go2rust-manual-maintenance/v1"||r.Schema==typedIRArchivedMaintenanceSchema{
		if extended{return fmt.Errorf("v1 report claims extended maintenance ownership")}
		return nil
	}
	if r.Schema=="go2rust-manual-maintenance/v5"{
		if extended||r.CandidateID!=""||r.CandidateStatus!=""||r.CandidateOriginalRust!=""||r.CandidateOriginalRustSHA256!=""||len(r.Promoted)!=0||r.ManualBodies==0{return fmt.Errorf("different mediated result maintenance report/regeneration-only census")}
		return nil
	}
	if r.Schema=="go2rust-manual-maintenance/v3"||r.Schema=="go2rust-manual-maintenance/v4"{
		if extended||r.CandidateID!=""||r.CandidateStatus!=""||r.CandidateOriginalRust!=""||r.CandidateOriginalRustSHA256!=""||len(r.Promoted)!=0||r.ManualBodies==0{return fmt.Errorf("different method maintenance report/regeneration-only census")}
		return nil
	}
	if r.Schema!="go2rust-manual-maintenance/v2"||!extended||r.ManualInitializers!=len(r.Initializers)||r.CandidateID!=""||len(r.Promoted)!=0||
		r.MixedInitializerOwners<0||r.MixedInitializerOwners>r.ManualInitializers||
		(r.ManualInitializers>0)!=(r.MixedInitializerOwners>0)||
		(len(r.Omissions)>0)!=(r.OmissionReceiptSHA256!=""){
		return fmt.Errorf("different previous extended maintenance census")
	}
	seen:=map[string]bool{}
	for _,row:=range r.Declarations{seen[row.ID]=true}
	for j,row:=range r.Initializers{
		if row.ID!="go.init-value/v1:"+row.Package+"#"+row.Variable||row.Package==""||row.Variable==""||
			j>0&&r.Initializers[j-1].ID>=row.ID||seen[row.ID]||row.InitOrdinal<0||row.Ownership!="manual_initializer"||
			!typedIRManualRelative(row.GoFile,".go")||!typedIRManualCanonicalDigest(row.GoSHA256)||!version.IsValid(row.GoFileVersion)||
			!typedIRManualCanonicalDigest(row.DeclarationSHA256)||!typedIRManualCanonicalDigest(row.RHSSHA256)||
			!typedIRManualCanonicalDigest(row.BodySHA256)||!typedIRManualCanonicalDigest(row.SignatureSHA256)||
			row.CheckedSemanticsSHA256!=""&&!typedIRManualCanonicalDigest(row.CheckedSemanticsSHA256)||
			!typedIRManualRelative(row.RustInput,".rs")||!typedIRManualCanonicalDigest(row.RustSHA256)||
			!typedIRManualRelative(row.WrapperPath,".rs")||!typedIRManualRelative(row.SnapshotPath,".rs")||
			!typedIRManualRelative(row.Counterpart,".rs")||!typedIRManualRelative(row.InitOwnerCounterpart,".rs"){
			return fmt.Errorf("different previous manual initializer identity")
		}
		seen[row.ID]=true
	}
	for j,row:=range r.Omissions{
		if row.ID!=typedIRMaintenanceOmissionID(row.Package,row.ReceiverType,row.Function)||
			row.Package==""||row.Function==""||row.ReceiverType==""&&row.Pointer||
			j>0&&r.Omissions[j-1].ID>=row.ID||seen[row.ID]||row.Ownership!="omitted_unreached"||
			!typedIRManualRelative(row.GoFile,".go")||!typedIRManualCanonicalDigest(row.GoSHA256)||!version.IsValid(row.GoFileVersion)||
			!typedIRManualCanonicalDigest(row.DeclarationSHA256)||!typedIRManualCanonicalDigest(row.BodySHA256){
			return fmt.Errorf("different previous explicit omitted declaration")
		}
		seen[row.ID]=true
	}
	if len(r.Omissions)>0&&!typedIRManualCanonicalDigest(r.OmissionReceiptSHA256){
		return fmt.Errorf("different previous explicit omission receipt identity")
	}
	if q:=r.DependencyCapsule;q!=nil{
		for _,digest:=range []string{q.ManifestSHA256,q.NativeReceiptSHA256,q.NativeBinarySHA256,q.SourceSnapshotSHA256,q.ReceiptSHA256}{
			if !typedIRManualCanonicalDigest(digest){return fmt.Errorf("different previous dependency capsule context")}
		}
	}
	return nil
}

func typedIRMaintenanceInitializerOrigin(p *IRProgram,row typedIRManualInitializerContractRow)(*types.Var,error){
	var found *types.Var
	for _,f:=range p.Files[1:]{
		q:=p.SourcePackage(f.Package)
		if q==nil||q.Type==nil||q.Type.Path()!=row.Package{continue}
		o,_:=q.Type.Scope().Lookup(row.Variable).(*types.Var)
		if o==nil||found!=nil&&found!=o{return nil,fmt.Errorf("different maintained initializer %s",row.ID)}
		found=o
	}
	if found==nil{return nil,fmt.Errorf("missing actual maintained initializer %s",row.ID)}
	return found,nil
}
func typedIRMaintenanceInitializerStale(old,now typedIRManualInitializerContractRow)error{
	if old.GoFileVersion!=now.GoFileVersion{return fmt.Errorf("stale manual initializer contract %s: effective Go file language version changed",old.ID)}
	if old.ID!=now.ID||old.SignatureSHA256!=now.SignatureSHA256{
		return fmt.Errorf("stale manual initializer contract %s: signature changed",old.ID)
	}
	if old.DeclarationSHA256!=now.DeclarationSHA256||old.RHSSHA256!=now.RHSSHA256||old.BodySHA256!=now.BodySHA256{
		return fmt.Errorf("stale manual initializer contract %s: declaration/RHS/body changed",old.ID)
	}
	if !typedIRManualCanonicalDigest(old.CheckedSemanticsSHA256){
		return fmt.Errorf("legacy manual initializer contract %s lacks checked semantic evidence; explicit reviewed new baseline required",old.ID)
	}
	if !typedIRManualCanonicalDigest(now.CheckedSemanticsSHA256)||old.CheckedSemanticsSHA256!=now.CheckedSemanticsSHA256{
		return fmt.Errorf("stale manual initializer contract %s: checked semantic witness changed",old.ID)
	}
	// InitOrdinal describes this actual checked source and physical
	// startup transaction. An unrelated earlier initializer can change
	// it without changing this owned value's logical source contract.
	return nil
}
func(t *typedIRManualMaintenanceTxn) checkPriorInitializers()error{
	if t==nil||t.prior==nil{return nil}
	for _,old:=range t.prior.Initializers{
		v,err:=typedIRMaintenanceInitializerOrigin(t.p,old.typedIRManualInitializerContractRow)
		if err!=nil{return fmt.Errorf("stale manual initializer contract %s: declaration missing or changed",old.ID)}
		now,err:=typedIRManualMaintenanceContractForInitializer(t.p,v)
		if err!=nil{return fmt.Errorf("stale manual initializer contract %s: actual checked source/type changed (%s)",old.ID,err)}
		if err=typedIRMaintenanceInitializerStale(old.typedIRManualInitializerContractRow,now);err!=nil{return err}
	}
	return nil
}
func typedIRMaintenanceDeclarationCounterpart(p *IRProgram,goFile string)(string,error){
	for _,row:=range p.Compiler.manifest{
		if row.Go==goFile&&len(p.Compiler.files[row.Rust])!=0{return row.Rust,nil}
	}
	return "",fmt.Errorf("missing actual original initializer source counterpart")
}

func(t *typedIRManualMaintenanceTxn) collectInitializers(b *typedIRInstanceBindings,r *typedIRManualMaintenanceReport,extras *[]typedIRProjectArtifactOrigin)error{
	p:=t.p
	if p.manualPlan==nil||len(p.manualPlan.initializers)==0{return nil}
	proof,err:=verifyTypedIRManualInitializers(p)
	if err!=nil{return err}
	if proof==nil||proof.bindings!=b||len(proof.sites)!=len(p.manualPlan.initializers){return fmt.Errorf("missing final actual initializer maintenance proof")}
	files:=p.Compiler.files
	if err=typedIRBindManualInitEmissions(p,proof,files);err!=nil{return err}
	// Decode the emitted sites with their existing anonymous artifact
	// pointer already allocated; JSON must not construct an unexported
	// embedded pointer while decoding the physical receipt.
	var receipt struct{
		typedIRManualAssetReceipt
		Initializers []json.RawMessage `json:"initializers"`
		InitializerOwners []typedIRManualInitializerOwnerReceipt `json:"initializer_owners"`
		Startup []typedIRManualInitializerStartupReceipt `json:"startup"`
		ManualInitializerActions int `json:"manual_initializer_actions"`
		MixedPackageInitializerOwners int `json:"mixed_package_initializer_owners"`
	}
	if err=json.Unmarshal(files["go2rust-manual-adapters.json"],&receipt);err!=nil{return err}
	if receipt.Schema!="go2rust-manual-adapters/receipt-v2"||receipt.ManifestSHA256!=t.manualSHA||
		len(receipt.Initializers)!=len(proof.sites)||receipt.ManualInitializerActions!=len(proof.sites)||
		receipt.MixedPackageInitializerOwners!=len(proof.owners)||
		!reflect.DeepEqual(receipt.InitializerOwners,proof.owners)||!reflect.DeepEqual(receipt.Startup,proof.startup){
		return fmt.Errorf("different actual initializer emission/startup receipt")
	}
	emitted:=make([]*typedIRManualInitializerSiteReceipt,0,len(receipt.Initializers))
	for _,raw:=range receipt.Initializers{
		site:=&typedIRManualInitializerSiteReceipt{typedIRManualInitializerArtifact:&typedIRManualInitializerArtifact{}}
		if err=json.Unmarshal(raw,site);err!=nil{return err}
		emitted=append(emitted,site)
	}
	for _,d:=range p.manualPlan.initializers{
		contract,err:=typedIRManualMaintenanceInitializerContract(d);if err!=nil{return err}
		if !typedIRManualCanonicalDigest(contract.CheckedSemanticsSHA256){return fmt.Errorf("missing current actual checked initializer semantic witness")}
		site:=proof.sites[d.id];bound:=site.bound
		if bound==nil||bound.decl!=d||bound.function==nil||bound.bindings!=b||
			site.row.ordinal!=d.ordinal||len(site.row.places)!=1||bound.symbol==0||int(bound.symbol)>=len(p.Symbols){
			return fmt.Errorf("different actual initializer maintenance binding")
		}
		var actual *typedIRManualInitializerSiteReceipt
		for _,a:=range emitted{
			if a!=nil&&a.ID==d.id{if actual!=nil{return fmt.Errorf("duplicate maintained initializer receipt")};actual=a}
		}
		f:=bound.function
		if actual==nil||actual.typedIRManualInitializerArtifact==nil||actual.Role!="manual_initializer"||
			actual.GoPackage!=contract.Package||actual.Variable!=contract.Variable||actual.GoFile!=contract.GoFile||
			actual.GoSHA256!=contract.GoSHA256||actual.GoResult!=contract.GoResult||actual.InitOrdinal!=contract.InitOrdinal||
			actual.Symbol!=bound.symbol||actual.Instance!=f.Instance||actual.OwnerSymbol!=f.Symbol||
			actual.ResultType!=bound.result||actual.Block!=f.Entry||actual.Instruction!=site.row.begin||
			actual.StoreInstruction!=site.row.begin+1||actual.Result!=site.result||actual.Place!=site.row.places[0]||
			actual.VariableSpan!=p.Symbols[bound.symbol].Span||actual.OwnerFileID!=f.File||
			actual.InputRustFile!=d.spec.RustFile||actual.RustSHA256!=d.spec.RustSHA256||
			typedIRManualDigest(files[actual.SourcePath])!=actual.RustSHA256||
			typedIRManualDigest(files[actual.WrapperPath])!=actual.WrapperSHA256{
			return fmt.Errorf("different actual initializer source/bridge/store receipt")
		}
		cp,err:=typedIRMaintenanceDeclarationCounterpart(p,contract.GoFile);if err!=nil{return err}
		owner,err:=typedIRMaintenanceCounterpart(p,f,actual.OwnerFile);if err!=nil{return err}
		if cp!=actual.OriginalRust||owner!=actual.InitOwnerRust{return fmt.Errorf("different original initializer counterpart")}
		input,err:=filepath.Rel(p.Compiler.root,d.physicalRust)
		if err!=nil||!in(p.Compiler.root,d.physicalRust){return fmt.Errorf("different actual initializer manual input")}
		input=filepath.ToSlash(input)
		r.Initializers=append(r.Initializers,typedIRManualMaintenanceInitializerRow{
			typedIRManualInitializerContractRow:contract,Ownership:"manual_initializer",
			Counterpart:cp,InitOwnerCounterpart:owner,RustInput:input,RustSHA256:actual.RustSHA256,
			WrapperPath:actual.WrapperPath,SnapshotPath:actual.SourcePath})
		*extras=append(*extras,typedIRProjectArtifactOrigin{Path:actual.WrapperPath,Role:"manual_wrapper",Owner:contract.ID,Input:input},
			typedIRProjectArtifactOrigin{Path:actual.SourcePath,Role:"manual_snapshot",Owner:contract.ID,Input:input})
	}
	sort.Slice(r.Initializers,func(i,j int)bool{return r.Initializers[i].ID<r.Initializers[j].ID})
	r.ManualInitializers=len(r.Initializers)
	r.MixedInitializerOwners=len(proof.owners)
	return nil
}
func(t *typedIRManualMaintenanceTxn) collectOmissions(r *typedIRManualMaintenanceReport)error{
	p:=t.p
	if p.manualUnsafeRegions==nil{return nil}
	proof:=p.manualUnsafeRegions
	raw,err:=proof.ledger();if err!=nil{return err}
	if !bytes.Equal(raw,p.Compiler.files["go2rust-manual-unsafe-regions.json"]){
		return fmt.Errorf("different actual emitted explicit omission receipt")
	}
	r.OmissionReceiptSHA256=typedIRManualDigest(raw)
	for _,d:=range proof.omitted{
		if d==nil||d.decl==nil||d.origin==nil||d.decl.Body==nil{return fmt.Errorf("missing final actual omitted source declaration")}
		decl,err:=typedIRManualMaintenanceRegionSHA(p,d.file,d.decl);if err!=nil{return err}
		body,err:=typedIRManualMaintenanceRegionSHA(p,d.file,d.decl.Body);if err!=nil{return err}
		e:=d.entry
		if d.file==0||int(d.file)>=len(p.Files){return fmt.Errorf("missing actual omitted declaration source file")}
		file:=p.Files[d.file]
		pkg:=p.SourcePackage(file.Package)
		if pkg==nil||pkg.Info==nil||file.AST==nil{return fmt.Errorf("missing actual omitted checked language owner")}
		effective:=pkg.Info.FileVersions[file.AST]
		if !version.IsValid(effective){return fmt.Errorf("missing actual omitted checked Go file language version")}
		r.Omissions=append(r.Omissions,typedIRManualMaintenanceOmissionRow{
			ID:typedIRMaintenanceOmissionID(e.Package,e.ReceiverType,e.Function),
			Package:e.Package,Function:e.Function,ReceiverType:e.ReceiverType,Pointer:e.Pointer,GoFile:e.GoFile,
			GoSHA256:e.GoSHA256,GoFileVersion:effective,DeclarationSHA256:decl,BodySHA256:body,
			GoSignature:types.TypeString(d.origin.Type(),func(q *types.Package)string{if q==nil{return ""};return q.Path()}),
			Ownership:"omitted_unreached"})
	}
	sort.Slice(r.Omissions,func(i,j int)bool{return r.Omissions[i].ID<r.Omissions[j].ID})
	return nil
}
func(t *typedIRManualMaintenanceTxn) collectCapsule(r *typedIRManualMaintenanceReport)error{
	p:=t.p
	if p.dependencyCapsuleInput==nil{return nil}
	raw:=p.Compiler.files["go2rust-dependency-capsules.json"]
	var actual typedIRDependencyCapsuleReceipt
	if err:=json.Unmarshal(raw,&actual);err!=nil{return err}
	input:=p.dependencyCapsuleInput
	if actual.Schema!="go2rust-dependency-capsules/receipt-v2"||input.plan==nil||input.native==nil||
		actual.ManifestSHA256!=input.plan.digest||actual.NativeReceiptSHA256!=input.native.receiptSHA||
		actual.NativeBinarySHA256!=input.native.spec.BinarySHA256||actual.SourceSnapshotSHA256!=input.sourceSHA{
		return fmt.Errorf("different actual maintenance dependency capsule context")
	}
	r.DependencyCapsule=&typedIRManualMaintenanceCapsuleContext{
		ManifestSHA256:actual.ManifestSHA256,NativeReceiptSHA256:actual.NativeReceiptSHA256,
		NativeBinarySHA256:actual.NativeBinarySHA256,SourceSnapshotSHA256:actual.SourceSnapshotSHA256,
		ReceiptSHA256:typedIRManualDigest(raw)}
	return nil
}
func(t *typedIRManualMaintenanceTxn) finishExtended(b *typedIRInstanceBindings,r *typedIRManualMaintenanceReport,extras *[]typedIRProjectArtifactOrigin)error{
	if err:=t.collectInitializers(b,r,extras);err!=nil{return err}
	if err:=t.collectOmissions(r);err!=nil{return err}
	if err:=t.collectCapsule(r);err!=nil{return err}
	if r.ManualInitializers!=0||len(r.Omissions)!=0||r.DependencyCapsule!=nil{
		if r.Schema=="go2rust-manual-maintenance/v5"{return fmt.Errorf("mediated result maintenance excludes initializer, omission and capsule scope")}
		if r.Schema=="go2rust-manual-maintenance/v3"||r.Schema=="go2rust-manual-maintenance/v4"{return fmt.Errorf("method maintenance excludes initializer, omission and capsule scope")}
		r.Schema="go2rust-manual-maintenance/v2"
		if r.CandidateID!=""||len(r.Promoted)!=0{return fmt.Errorf("extended maintenance is report/regeneration only")}
	}
	if t.prior!=nil{
		if len(r.Initializers)!=len(t.prior.Initializers)||len(r.Omissions)!=len(t.prior.Omissions){
			return fmt.Errorf("initializer or omission selection changed; explicit reviewed new baseline required")
		}
		for _,old:=range t.prior.Initializers{
			found:=false
			for _,now:=range r.Initializers{if old.ID==now.ID{
				if err:=typedIRMaintenanceInitializerStale(old.typedIRManualInitializerContractRow,now.typedIRManualInitializerContractRow);err!=nil{return err}
				found=true
			}}
			if !found{return fmt.Errorf("previously manual initializer not selected; explicit reviewed new baseline required: %s",old.ID)}
		}
		for _,old:=range t.prior.Omissions{
			found:=false
			for _,now:=range r.Omissions{if old.ID==now.ID{
				if old.Pointer!=now.Pointer||old.GoFileVersion!=now.GoFileVersion||old.DeclarationSHA256!=now.DeclarationSHA256||old.BodySHA256!=now.BodySHA256{
					return fmt.Errorf("stale explicit omitted declaration %s",old.ID)
				}
				found=true
			}}
			if !found{return fmt.Errorf("previously omitted declaration disposition changed; explicit reviewed new baseline required: %s",old.ID)}
		}
		a,z:=t.prior.DependencyCapsule,r.DependencyCapsule
		if (a==nil)!=(z==nil)||a!=nil&&(a.ManifestSHA256!=z.ManifestSHA256||
			a.NativeReceiptSHA256!=z.NativeReceiptSHA256||a.NativeBinarySHA256!=z.NativeBinarySHA256||
			a.SourceSnapshotSHA256!=z.SourceSnapshotSHA256){
			return fmt.Errorf("dependency capsule context changed; explicit reviewed new baseline required")
		}
	}
	return typedIRMaintenanceValidateExtendedReport(r)
}
