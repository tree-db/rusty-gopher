package compiler

// Separate derived owned-resource maintenance schema. Generated Copy has
// ordinary Go counterpart ownership; a shared Rust hand asset and eleven
// manual wrappers are never individual promotion candidates. This is
// deliberately not V7's report or ownership schema.
import (
 "encoding/json"
 "fmt"
 "go/version"
 "os"
 "path/filepath"
 "reflect"
 "sort"
)
const typedIROwnedDerivedMaintenanceSchema="go2rust-manual-maintenance/owned-derived-v2"
const typedIROwnedDerivedOwnershipSchema="go2rust-generated-ownership/owned-derived-v2"
func typedIROwnedMaintenanceSchemaSupported(schema string)bool{return schema==typedIROwnedV7Schema||schema==typedIROwnedV10Schema}

type typedIROwnedDerivedMaintenanceReport struct{
 typedIRManualMaintenanceReport
 DerivedGroup typedIROwnedDerivedMaintenanceStable `json:"derived_group"`
 ActualAdapterReceiptSHA256 string `json:"actual_adapter_receipt_sha256"`
 RuntimeSHA256 map[string]string `json:"runtime_sha256"`
 GeneratedCounterpartSHA256 string `json:"generated_counterpart_sha256"`
 PreviousLedgerSHA256 string `json:"previous_ledger_sha256,omitempty"`
}
type typedIROwnedDerivedProjectOwnership struct{
 Schema string `json:"schema"`
 Files []typedIRProjectOwnedFile `json:"files"`
 Group typedIROwnedProjectGroup `json:"group"`
 ChildID string `json:"child_id"`
 GeneratedDeclaration string `json:"generated_declaration"`
 GeneratedCounterpart string `json:"generated_counterpart"`
 ActualAdapterReceiptSHA256 string `json:"actual_adapter_receipt_sha256"`
}
func typedIROwnedDerivedProjectGroupFor(r *typedIROwnedDerivedMaintenanceReport)typedIROwnedProjectGroup{
 g:=r.DerivedGroup
 out:=typedIROwnedProjectGroup{ID:g.OwnerID,Input:g.Input,Snapshot:g.Snapshot,SHA256:g.SharedSHA256}
 for _,row:=range r.Declarations{out.Members=append(out.Members,typedIROwnedOwnershipMember{row.ID,row.WrapperPath})}
 return out
}
func (o *typedIROwnedDerivedProjectOwnership) projection()(typedIRProjectOwnership,error){
 fail:=func()(typedIRProjectOwnership,error){return typedIRProjectOwnership{},fmt.Errorf("different explicit derived ownership")}
 if o==nil||o.Schema!=typedIROwnedDerivedOwnershipSchema||!typedIRProjectIdentity(o.ChildID)||o.ChildID==o.Group.ID||
 !typedIRProjectIdentity(o.GeneratedDeclaration)||!typedIRManualRelative(o.GeneratedCounterpart,".rs")||
 !typedIRManualCanonicalDigest(o.ActualAdapterReceiptSHA256){return fail()}
 for _,m:=range o.Group.Members{if m.ID==o.GeneratedDeclaration||m.Wrapper==o.GeneratedCounterpart{return fail()}}
 count:=0;adapter:=0
 for _,row:=range o.Files{
  if row.Path==o.GeneratedCounterpart{if row.Role!=typedIRProjectCounterpartRole{return fail()};count++}
  if row.Path=="go2rust-manual-adapters.json"{if row.Role!=typedIRProjectGeneratedRole||row.SHA256!=o.ActualAdapterReceiptSHA256{return fail()};adapter++}
 }
 if count!=1||adapter!=1{return fail()}
 // Project the internal shared-group physical census only. The V7
 // emitted schema/decoder remains unchanged and cannot read this.
 tmp:=typedIROwnedProjectOwnership{Schema:typedIROwnedOwnershipSchema,Files:o.Files,Group:o.Group}
 return tmp.projection()
}
func typedIROwnedDerivedProjectJoin(o *typedIROwnedDerivedProjectOwnership,r *typedIROwnedDerivedMaintenanceReport)error{
 if o==nil||r==nil||!reflect.DeepEqual(o.Group,typedIROwnedDerivedProjectGroupFor(r))||
 o.ChildID!=r.DerivedGroup.ChildID||o.GeneratedDeclaration!=r.DerivedGroup.Generated.Declaration||
 o.GeneratedCounterpart!=r.DerivedGroup.Generated.OriginalRust||o.ActualAdapterReceiptSHA256!=r.ActualAdapterReceiptSHA256{
  return fmt.Errorf("different explicit derived report/physical ownership")
 }
 for _,row:=range o.Files{if row.Path==o.GeneratedCounterpart&&row.SHA256!=r.GeneratedCounterpartSHA256{return fmt.Errorf("different actual generated Copy counterpart bytes")}}
 _,e:=o.projection();return e
}
func typedIROwnedDerivedReadPrevious(dir string)(map[string][]byte,*typedIROwnedDerivedProjectOwnership,error){return typedIROwnedDerivedReadPreviousWithPin(dir,"")}
func typedIROwnedDerivedReadPreviousPinned(dir,expected string)(map[string][]byte,*typedIROwnedDerivedProjectOwnership,error){
 if !typedIRManualCanonicalDigest(expected){return nil,nil,fmt.Errorf("V10-derived previous generation requires explicit trusted previous ownership ledger SHA256")}
 return typedIROwnedDerivedReadPreviousWithPin(dir,expected)
}
func typedIROwnedDerivedReadPreviousWithPin(dir,expected string)(map[string][]byte,*typedIROwnedDerivedProjectOwnership,error){
 actual,e:=typedIRProjectSnapshotDirectory(dir);if e!=nil{return nil,nil,e}
 raw,e:=typedIRProjectReadRegular(filepath.Join(actual,typedIRProjectOwnershipPath),-1);if e!=nil{return nil,nil,e}
 if expected!=""&&typedIRManualDigest(raw)!=expected{return nil,nil,fmt.Errorf("previous derived ownership ledger differs from explicit trusted SHA256")}
 var o typedIROwnedDerivedProjectOwnership
 if e=typedIROwnedCanonical(raw,&o);e!=nil{return nil,nil,e}
 p,e:=o.projection();if e!=nil{return nil,nil,e}
 files,e:=typedIRProjectReadInventory(actual,p,typedIRProjectOwnershipPath,raw);if e!=nil{return nil,nil,e}
 return files,&o,nil
}
func typedIROwnedDerivedReportRead(files map[string][]byte)(*typedIROwnedDerivedMaintenanceReport,*typedIROwnedDerivedPhysicalReceipt,error){
 fail:=func(reason string)(*typedIROwnedDerivedMaintenanceReport,*typedIROwnedDerivedPhysicalReceipt,error){return nil,nil,fmt.Errorf("different active derived maintenance report: %s",reason)}
 var r typedIROwnedDerivedMaintenanceReport
 if e:=typedIROwnedCanonical(files[typedIRManualMaintenancePath],&r);e!=nil{return nil,nil,e}
 if r.Schema!=typedIROwnedDerivedMaintenanceSchema||r.EntryPackage==""||!typedIRManualCanonicalDigest(r.SourceSHA256)||
 !typedIRManualCanonicalDigest(r.CompilerSHA256)||!typedIRManualCanonicalDigest(r.ManualManifestSHA256)||
 r.CandidateID!=""||r.CandidateStatus!=""||r.CandidateOriginalRust!=""||r.CandidateOriginalRustSHA256!=""||r.Promoted==nil||len(r.Promoted)!=0||
 r.GeneratedBodies<0||r.ManualInitializers!=0||r.MixedInitializerOwners!=0||len(r.Initializers)!=0||len(r.Omissions)!=0||r.OmissionReceiptSHA256!=""||
 r.DependencyCapsule!=nil||r.PreviousLedgerSHA256!=""&&!typedIRManualCanonicalDigest(r.PreviousLedgerSHA256){return fail("closed V10-only regeneration role")}
 phy,e:=typedIROwnedDerivedReceiptPhysical(files,r.DerivedGroup.Manifest,r.ManualManifestSHA256);if e!=nil{return nil,nil,e}
 if !reflect.DeepEqual(phy.Stable,r.DerivedGroup)||phy.ReceiptSHA256!=r.ActualAdapterReceiptSHA256||
 !reflect.DeepEqual(phy.Receipt.OwnedResource.RuntimeSHA256,r.RuntimeSHA256)||
 phy.Receipt.OwnedResource.Derived.Generated.OriginalRustSHA256!=r.GeneratedCounterpartSHA256||
 len(r.Declarations)!=len(phy.Receipt.Adapters)||r.ManualBodies!=len(r.Declarations){return fail("exact prior physical receipt and shared/derived group")}
 byID:=map[string]*typedIRManualArtifact{}
 for _,a:=range phy.Receipt.Adapters{byID[a.DeclarationID]=a}
 for j,row:=range r.Declarations{
  a,ok:=byID[row.ID];if !ok||j>0&&r.Declarations[j-1].ID>=row.ID||row.Ownership!="manual"||row.Package!=a.GoPackage||
  row.Function!=a.Function||row.ReceiverType!=a.ReceiverType||row.ReceiverMode!=a.ReceiverMode||row.GoFile!=a.GoFile||
  row.GoSHA256!=a.GoSHA256||row.DeclarationSHA256!=a.DeclarationSHA256||row.BodySHA256!=a.BodySHA256||
  row.SignatureSHA256!=a.OwnedABI||row.GoSignature!=a.GoSignature||!version.IsValid(row.GoFileVersion)||
  !reflect.DeepEqual(row.Modes,a.Modes)||row.ResultModes!=nil||row.CheckedResultSemanticsSHA256!=""||
  row.Counterpart!=a.OriginalRust||row.RustInput!=r.DerivedGroup.Input||row.RustSHA256!=a.RustSHA256||
  row.WrapperPath!=a.WrapperPath||row.SnapshotPath!=a.SourcePath{return fail("exact manual operation/source/wrapper row")}
  delete(byID,row.ID)
 }
 if len(byID)!=0{return fail("complete manual rows, generated Copy excluded")}
 return &r,phy,nil
}
func typedIROwnedDerivedOwnershipFor(files map[string][]byte,counterparts []Entry,r *typedIROwnedDerivedMaintenanceReport)([]byte,error){
 base,e:=typedIRProjectBuildOwnership(files,counterparts,nil);if e!=nil{return nil,e}
 p,e:=typedIRProjectDecodeOwnership(base);if e!=nil{return nil,e}
 g:=typedIROwnedDerivedProjectGroupFor(r)
 o:=typedIROwnedDerivedProjectOwnership{Schema:typedIROwnedDerivedOwnershipSchema,Files:p.Files,Group:g,ChildID:r.DerivedGroup.ChildID,
 GeneratedDeclaration:r.DerivedGroup.Generated.Declaration,GeneratedCounterpart:r.DerivedGroup.Generated.OriginalRust,ActualAdapterReceiptSHA256:r.ActualAdapterReceiptSHA256}
 owners:=map[string]string{g.Snapshot:g.ID}
 for _,m:=range g.Members{if owners[m.Wrapper]!=""{return nil,fmt.Errorf("duplicate derived shared resource output path")};owners[m.Wrapper]=m.ID}
 for j:=range o.Files{
  row:=&o.Files[j];owner:=owners[row.Path];if owner==""{continue}
  if row.Role!=typedIRProjectGeneratedRole{return nil,fmt.Errorf("derived resource path conflicts with ordinary counterpart")}
  row.Role=typedIROwnedWrapperRole;if row.Path==g.Snapshot{row.Role=typedIROwnedSnapshotRole}
  row.Owner=owner;row.Input=g.Input;row.InputSHA256=g.SHA256
 }
 if e=typedIROwnedDerivedProjectJoin(&o,r);e!=nil{return nil,e}
 raw,e:=json.MarshalIndent(o,"","  ");if e!=nil{return nil,e};return append(raw,'\n'),nil
}

func(t *typedIRManualMaintenanceTxn) readDerivedPrior()error{
 files,ownership,e:=typedIROwnedDerivedReadPreviousPinned(t.previous,t.opts.PreviousLedgerSHA256);if e!=nil{return e}
 report,physical,e:=typedIROwnedDerivedReportRead(files);if e!=nil{return e}
 if e=typedIROwnedDerivedProjectJoin(ownership,report);e!=nil{return e}
 t.previousFiles=files;t.derivedPrior=report;t.derivedPriorPhysical=physical;t.prior=&report.typedIRManualMaintenanceReport
 if report.EntryPackage!=t.entryPackage{return fmt.Errorf("previous derived maintenance command package changed")}
 return nil
}
func(t *typedIRManualMaintenanceTxn) attachDerived()error{
 p:=t.p;v:=p.ownedV7
 if v==nil||v.manifest.Schema!=typedIROwnedV10Schema||p.manualPlan==nil||p.manualPlan.ownedV7!=v||t.opts.Candidate!=""{
  return fmt.Errorf("derived maintenance requires the same explicit V10 group; individual promotion is unsupported")
 }
 t.original=p.manualPlan;t.manifestPath=p.manualManifestPath;t.manualSHA=typedIRManualDigest(t.original.manifest)
 if in(t.original.root,t.out)||in(t.out,t.original.root)||t.previous!=""&&(in(t.original.root,t.previous)||in(t.previous,t.original.root))||
 in(t.out,v.physicalRust)||in(t.out,t.manifestPath)||t.previous!=""&&(in(t.previous,v.physicalRust)||in(t.previous,t.manifestPath)){
  return fmt.Errorf("owned derived hand input and manifest must be separate from managed output")
 }
 if e:=t.original.recheckSources();e!=nil{return e}
 if t.prior!=nil&&(t.derivedPrior==nil||t.derivedPriorPhysical==nil||t.prior.Schema!=typedIROwnedDerivedMaintenanceSchema||
 t.prior.ManualManifestSHA256!=t.manualSHA||!reflect.DeepEqual(t.derivedPrior.DerivedGroup.Manifest,v.manifest)){
  return fmt.Errorf("stale or changed explicit derived group; new baseline required")
 }
 return nil
}
// The original base lifecycle source ABI and a separately checked
// delegated parent operation ABI are distinct in V10. Revalidation of
// the actual checked operation is required before choosing the effective
// manifest/receipt ABI; direct operations retain exact base equality.
func typedIROwnedDerivedMaintenanceABI(base,declared,delegate,delegated string)(string,error){
 if !typedIRManualCanonicalDigest(base)||!typedIRManualCanonicalDigest(declared){return "",fmt.Errorf("different actual checked derived maintenance source ABI")}
 if delegate==""{
  if delegated!=""||base!=declared{return "",fmt.Errorf("different actual direct derived source ABI")}
  return base,nil
 }
 if !typedIRManualCanonicalDigest(delegated)||delegated!=declared{return "",fmt.Errorf("different actual checked delegated source ABI")}
 return delegated,nil
}
func(t *typedIRManualMaintenanceTxn) finishDerived(b *typedIRInstanceBindings)(*typedIRManualMaintenanceReport,[]typedIRProjectChange,error){
 p:=t.p;v:=p.ownedV7;files:=p.Compiler.files
 fail:=func(reason string)(*typedIRManualMaintenanceReport,[]typedIRProjectChange,error){return nil,nil,fmt.Errorf("different actual checked derived maintenance emission: %s",reason)}
 if v==nil||v.manifest.Schema!=typedIROwnedV10Schema||v.derived==nil||v.derived.irViews==nil||
 b==nil||b.Program!=p||t.original!=p.manualPlan||t.opts.Candidate!=""{return fail("actual program/derived IR/plan custody")}
 if e:=t.recheck();e!=nil{return nil,nil,e}
 physical,e:=typedIROwnedDerivedReceiptPhysical(files,v.manifest,t.manualSHA);if e!=nil{return nil,nil,e}
 input,e:=filepath.Rel(p.Compiler.root,v.physicalRust);if e!=nil||!in(p.Compiler.root,v.physicalRust)||filepath.ToSlash(input)!=physical.Stable.Input{return fail("actual physical shared hand input identity")}
 r:=&typedIROwnedDerivedMaintenanceReport{typedIRManualMaintenanceReport:typedIRManualMaintenanceReport{Schema:typedIROwnedDerivedMaintenanceSchema,
 EntryPackage:t.entryPackage,SourceSHA256:t.sourceSHA,CompilerSHA256:t.compilerSHA,ManualManifestSHA256:t.manualSHA,
 Promoted:[]string{},Declarations:[]typedIRManualMaintenanceRow{}},DerivedGroup:physical.Stable,
 ActualAdapterReceiptSHA256:physical.ReceiptSHA256,RuntimeSHA256:physical.Receipt.OwnedResource.RuntimeSHA256,
 GeneratedCounterpartSHA256:physical.Receipt.OwnedResource.Derived.Generated.OriginalRustSHA256,PreviousLedgerSHA256:t.opts.PreviousLedgerSHA256}
 byID:=map[string]*typedIRManualArtifact{}
 for _,a:=range physical.Receipt.Adapters{byID[a.DeclarationID]=a}
 for _,f:=range p.Functions{if f==nil{continue};if f.ManualAdapter!=0{r.ManualBodies++}else{r.GeneratedBodies++}}
 for _,d:=range t.original.decls{
  if e:=v.revalidateOperation(d);e!=nil{return nil,nil,e}
  op:=d.lifecycle;if op==nil||op.contract==nil{return fail("actual checked selected lifecycle operation")}
  spec:=op.spec;a:=byID[spec.ID]
  if a==nil||spec.Mode=="generated_method"{return fail("exact manual operation, generated method excluded")}
  delegated:="";if op.delegated!=nil{delegated=op.delegated.ABISHA256}
  effective,e:=typedIROwnedDerivedMaintenanceABI(op.contract.ABI,spec.ABISHA256,spec.Delegate,delegated);if e!=nil{return nil,nil,e}
  if a.OwnedABI!=effective{return fail("actual emitted operation effective ABI")}
  bound,e:=t.original.bind(b,p.Function(a.Symbol));if e!=nil{return nil,nil,e}
  if bound==nil||bound.decl!=d{return fail("actual selected manual wrapper binding")}
  cp,e:=typedIRMaintenanceCounterpart(p,bound.function,spec.GoFile);if e!=nil{return nil,nil,e}
  pkg,file,_,e:=typedIROwnedLifecycleSource(p,d.origin);if e!=nil{return nil,nil,e}
  row:=typedIRManualContractRow{ID:spec.ID,Package:pkg.Type.Path(),Function:spec.Function,ReceiverType:d.spec.ReceiverType,ReceiverMode:d.spec.ReceiverMode,
  GoFile:spec.GoFile,GoSHA256:spec.GoSHA256,GoFileVersion:pkg.Info.FileVersions[p.Files[file].AST],DeclarationSHA256:spec.DeclarationSHA256,
  BodySHA256:spec.BodySHA256,SignatureSHA256:effective,GoSignature:a.GoSignature,Modes:d.spec.Args}
  r.Declarations=append(r.Declarations,typedIRManualMaintenanceRow{typedIRManualContractRow:row,Ownership:"manual",Counterpart:cp,
  RustInput:physical.Stable.Input,RustSHA256:physical.Stable.SharedSHA256,WrapperPath:a.WrapperPath,SnapshotPath:physical.Stable.Snapshot})
 }
 sort.Slice(r.Declarations,func(i,j int)bool{return r.Declarations[i].ID<r.Declarations[j].ID})
 if t.prior!=nil{
  old:=t.derivedPrior;if old==nil||t.derivedPriorPhysical==nil{return fail("actual trusted prior physical receipt")}
  if e:=typedIROwnedDerivedStableRejoin(t.derivedPriorPhysical,physical);e!=nil{return nil,nil,e}
  if len(old.Declarations)!=len(r.Declarations){return fail("actual stable manual declaration roster")}
  // The same exact compiler binary cannot silently change the claimed
  // runtime contents of the previous generation. A later compiler may
  // legitimately emit improved runtime and wrapper bytes.
  if old.CompilerSHA256==r.CompilerSHA256&&!reflect.DeepEqual(old.RuntimeSHA256,r.RuntimeSHA256){return fail("same actual compiler changed runtime bytes")}
  for j,row:=range r.Declarations{
   prev,current:=old.Declarations[j].typedIRManualContractRow,row.typedIRManualContractRow
   prev.GoSignature="";current.GoSignature=""
   if !reflect.DeepEqual(prev,current)||old.Declarations[j].RustInput!=row.RustInput||old.Declarations[j].RustSHA256!=row.RustSHA256{
    return nil,nil,fmt.Errorf("stale checked derived owned declaration %s",row.ID)
   }
  }
 }
 if _,exists:=files[typedIRManualMaintenancePath];exists{return fail("maintenance report path already emitted")}
 raw,e:=json.MarshalIndent(r,"","  ");if e!=nil{return nil,nil,e}
 files[typedIRManualMaintenancePath]=append(raw,'\n')
 if _,_,e=typedIROwnedDerivedReportRead(files);e!=nil{return nil,nil,e}
 ownership,e:=typedIROwnedDerivedOwnershipFor(files,p.Compiler.manifest,r);if e!=nil{return nil,nil,e}
 var changes []typedIRProjectChange
 if t.prior!=nil{
  current,old,e:=typedIROwnedDerivedReadPreviousPinned(t.previous,t.opts.PreviousLedgerSHA256);if e!=nil{return nil,nil,e}
  if !reflect.DeepEqual(current,t.previousFiles){return nil,nil,fmt.Errorf("previous derived resource generation changed during translation")}
  var next typedIROwnedDerivedProjectOwnership
  if e=typedIROwnedCanonical(ownership,&next);e!=nil{return nil,nil,e}
  changes,e=typedIRProjectCompareRows(current,t.previousFiles[typedIRProjectOwnershipPath],old.Files,next.Files);if e!=nil{return nil,nil,e}
 }
 files[typedIRProjectOwnershipPath]=ownership
 if _,e=os.Lstat(t.out);!os.IsNotExist(e){return fail("fresh output path changed")}
 return &r.typedIRManualMaintenanceReport,changes,nil
}
