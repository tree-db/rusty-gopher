package compiler

// The first opaque-resource maintenance profile uses the same immutable
// project inventory as ordinary maintenance, but a distinct discriminator
// and an explicit group. A shared hand snapshot is not one independently
// promotable function body per path. Old readers cannot adopt this schema.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "go/version"
 "io"
 "os"
 "path"
 "path/filepath"
 "reflect"
 "sort"
)

const typedIROwnedMaintenanceSchema = "go2rust-manual-maintenance/owned-resource-v1"
const typedIROwnedOwnershipSchema = "go2rust-generated-ownership/owned-resource-v1"
const typedIROwnedWrapperRole = "manual_resource_wrapper"
const typedIROwnedSnapshotRole = "manual_resource_snapshot"

type typedIROwnedMaintenanceGroup struct {
 ID string `json:"id"`
 Manifest typedIROwnedV7Manifest `json:"manifest"`
 Input string `json:"input"`
 Snapshot string `json:"snapshot"`
 HandSHA256 string `json:"hand_sha256"`
 RootModule string `json:"root_module"`
 RootModuleSHA256 string `json:"root_module_sha256"`
 RuntimeSHA256 map[string]string `json:"runtime_sha256"`
}
type typedIROwnedMaintenanceReport struct {
 typedIRManualMaintenanceReport
 OwnedResource *typedIROwnedMaintenanceGroup `json:"owned_resource"`
}
type typedIROwnedOwnershipMember struct {
 ID string `json:"id"`
 Wrapper string `json:"wrapper"`
}
type typedIROwnedProjectGroup struct {
 ID string `json:"id"`
 Input string `json:"input"`
 Snapshot string `json:"snapshot"`
 SHA256 string `json:"sha256"`
 Members []typedIROwnedOwnershipMember `json:"members"`
}
type typedIROwnedProjectOwnership struct {
 Schema string `json:"schema"`
 Files []typedIRProjectOwnedFile `json:"files"`
 Group typedIROwnedProjectGroup `json:"group"`
}

func typedIROwnedCanonical(raw []byte, out any) error {
 if len(raw)==0||len(raw)>typedIRProjectMaxFileBytes{return fmt.Errorf("missing or oversized owned resource receipt")}
 // Actual generated receipts embed checked structs with canonical Go
 // field spellings (for example IRSpan). The manifest-only lower-case
 // key grammar is inappropriate here. Strict decoding, EOF and byte
 // equality with the canonical re-encoding also reject duplicate,
 // case-variant, unknown, trailing and noncanonical input.
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err:=d.Decode(out);err!=nil{return err}
 if _,err:=d.Token();err!=io.EOF{return fmt.Errorf("trailing owned resource receipt JSON")}
 canonical,err:=json.MarshalIndent(out,"","  ")
 if err!=nil||!bytes.Equal(raw,append(canonical,'\n')){return fmt.Errorf("different canonical owned resource receipt")}
 return nil
}

func typedIROwnedGroupFor(r *typedIROwnedMaintenanceReport) typedIROwnedProjectGroup {
 g:=r.OwnedResource
 out:=typedIROwnedProjectGroup{ID:g.ID,Input:g.Input,Snapshot:g.Snapshot,SHA256:g.HandSHA256}
 for _,row:=range r.Declarations{out.Members=append(out.Members,typedIROwnedOwnershipMember{row.ID,row.WrapperPath})}
 return out
}

// Validate the new group, then project its already-checked manual rows
// to ordinary physical inventory rows solely for reuse of the common
// path/census/digest checks. Never issue the projection as a v1 receipt.
func (o *typedIROwnedProjectOwnership) projection()(typedIRProjectOwnership,error){
 fail:=func()(typedIRProjectOwnership,error){return typedIRProjectOwnership{},fmt.Errorf("different explicit shared resource ownership")}
 g:=o.Group
 if o.Schema!=typedIROwnedOwnershipSchema||!typedIRProjectIdentity(g.ID)||
 !typedIRManualRelative(g.Input,".rs")||!typedIRManualRelative(g.Snapshot,".rs")||
 !typedIRManualCanonicalDigest(g.SHA256)||len(g.Members)==0{return fail()}
 members:=map[string]string{}
 for j,m:=range g.Members{
  if !typedIRProjectIdentity(m.ID)||m.ID==g.ID||!typedIRManualRelative(m.Wrapper,".rs")||m.Wrapper==g.Snapshot||
   (j>0&&g.Members[j-1].ID>=m.ID)||members[m.Wrapper]!=""{return fail()}
  members[m.Wrapper]=m.ID
 }
 p:=typedIRProjectOwnership{Schema:typedIRProjectOwnershipSchema,Files:append([]typedIRProjectOwnedFile(nil),o.Files...)}
 seen:=map[string]bool{};snapshot:=false
 for i,row:=range p.Files{
  switch row.Role{
  case typedIROwnedWrapperRole:
   expectedOwner,present:=members[row.Path]
   if !present||expectedOwner==""||expectedOwner!=row.Owner||row.Input!=g.Input||row.InputSHA256!=g.SHA256||row.InputRole!=""||seen[row.Path]{return fail()}
   seen[row.Path]=true
  case typedIROwnedSnapshotRole:
   if snapshot||row.Path!=g.Snapshot||row.Owner!=g.ID||row.Input!=g.Input||row.InputSHA256!=g.SHA256||row.SHA256!=g.SHA256||row.InputRole!=""{return fail()}
   snapshot=true
  case typedIRProjectManualWrapperRole,typedIRProjectManualSnapshotRole:return fail()
  default:
   if row.Path==g.Snapshot||members[row.Path]!=""{return fail()}
   continue
  }
  p.Files[i].Role=typedIRProjectGeneratedRole
  p.Files[i].Owner="compiler"
  p.Files[i].Input="";p.Files[i].InputSHA256="";p.Files[i].InputRole=""
 }
 if !snapshot||len(seen)!=len(members){return fail()}
 if err:=typedIRProjectCheckOwnership(p);err!=nil{return typedIRProjectOwnership{},err}
 return p,nil
}

func typedIROwnedReadPrevious(dir string)(map[string][]byte,*typedIROwnedProjectOwnership,error){
 actual,err:=typedIRProjectSnapshotDirectory(dir);if err!=nil{return nil,nil,err}
 raw,err:=typedIRProjectReadRegular(filepath.Join(actual,typedIRProjectOwnershipPath),-1);if err!=nil{return nil,nil,err}
 var o typedIROwnedProjectOwnership
 if err=typedIROwnedCanonical(raw,&o);err!=nil{return nil,nil,err}
 projection,err:=o.projection();if err!=nil{return nil,nil,err}
 files,err:=typedIRProjectReadInventory(actual,projection,typedIRProjectOwnershipPath,raw)
 if err!=nil{return nil,nil,err};return files,&o,nil
}

func typedIROwnedOwnershipFor(files map[string][]byte,counterparts []Entry,r *typedIROwnedMaintenanceReport)([]byte,error){
 base,err:=typedIRProjectBuildOwnership(files,counterparts,nil);if err!=nil{return nil,err}
 p,err:=typedIRProjectDecodeOwnership(base);if err!=nil{return nil,err}
 g:=typedIROwnedGroupFor(r)
 o:=typedIROwnedProjectOwnership{Schema:typedIROwnedOwnershipSchema,Files:p.Files,Group:g}
 owners:=map[string]string{g.Snapshot:g.ID}
 for _,m:=range g.Members{
  if owners[m.Wrapper]!=""{return nil,fmt.Errorf("duplicate shared resource output path")}
  owners[m.Wrapper]=m.ID
 }
 for i:=range o.Files{
  row:=&o.Files[i];owner:=owners[row.Path];if owner==""{continue}
  if row.Role!=typedIRProjectGeneratedRole{return nil,fmt.Errorf("resource path conflicts with source counterpart")}
  row.Role=typedIROwnedWrapperRole
  if row.Path==g.Snapshot{row.Role=typedIROwnedSnapshotRole}
  row.Owner=owner;row.Input=g.Input;row.InputSHA256=g.SHA256
 }
 if _,err=o.projection();err!=nil{return nil,err}
 if err=typedIROwnedProjectReportJoin(&o,r);err!=nil{return nil,err}
 raw,err:=json.MarshalIndent(o,"","  ");if err!=nil{return nil,err};return append(raw,'\n'),nil
}

func typedIROwnedDecodeReport(raw []byte)(*typedIROwnedMaintenanceReport,error){
 var r typedIROwnedMaintenanceReport
 if err:=typedIROwnedCanonical(raw,&r);err!=nil{return nil,err}
 fail:=func()(*typedIROwnedMaintenanceReport,error){return nil,fmt.Errorf("different active owned resource maintenance report")}
 g:=r.OwnedResource
 if r.Schema!=typedIROwnedMaintenanceSchema||g==nil||r.EntryPackage==""||
 !typedIRManualCanonicalDigest(r.SourceSHA256)||!typedIRManualCanonicalDigest(r.CompilerSHA256)||!typedIRManualCanonicalDigest(r.ManualManifestSHA256)||
 r.CandidateID!=""||r.CandidateStatus!=""||r.CandidateOriginalRust!=""||r.CandidateOriginalRustSHA256!=""||r.Promoted==nil||len(r.Promoted)!=0||
 r.GeneratedBodies<0||r.ManualInitializers!=0||r.MixedInitializerOwners!=0||len(r.Initializers)!=0||len(r.Omissions)!=0||r.OmissionReceiptSHA256!=""||r.DependencyCapsule!=nil{return fail()}
 manifest,err:=json.Marshal(g.Manifest);if err!=nil{return nil,err}
 m,err:=typedIROwnedV7Decode(manifest);if err!=nil||m.Schema!=typedIROwnedV7Schema{return fail()}
 res:=m.Resource
 if g.ID!="go.resource/v1:"+res.Package+"#"+res.Type||!typedIRManualRelative(g.Input,".rs")||
 g.HandSHA256!=res.RustSHA256||g.Snapshot!="src/hand_operations.rs"||g.RootModule!="src/generated_resource.rs"||
 !typedIRManualCanonicalDigest(g.RootModuleSHA256)||len(g.RuntimeSHA256)!=3{return fail()}
 for _,name:=range []string{"src/go_native_local_resource.rs","src/go_native_readonly_snapshot.rs","src/go_native_owned_resource_lifecycle.rs"}{
  if !typedIRManualCanonicalDigest(g.RuntimeSHA256[name]){return fail()}
 }
 if r.ManualBodies!=len(m.Adapters)||len(r.Declarations)!=len(m.Adapters){return fail()}
 byID:=map[string]typedIROwnedV7AdapterSpec{}
 for _,a:=range m.Adapters{byID[a.ID]=a}
 wrappers:=map[string]bool{}
 for i,row:=range r.Declarations{
  a,ok:=byID[row.ID];if !ok||i>0&&r.Declarations[i-1].ID>=row.ID||
  row.Ownership!="manual"||row.Package!=res.Package||row.Function!=a.Function||row.GoFile!=a.GoFile||
  row.GoSHA256!=a.GoSHA256||row.DeclarationSHA256!=a.DeclarationSHA256||row.BodySHA256!=a.BodySHA256||
  row.SignatureSHA256!=a.ABISHA256||!version.IsValid(row.GoFileVersion)||row.GoSignature==""||row.Modes==nil||
  row.ResultModes!=nil||row.CheckedResultSemanticsSHA256!=""||row.RustInput!=g.Input||row.RustSHA256!=g.HandSHA256||
  row.SnapshotPath!=g.Snapshot||!typedIRManualRelative(row.WrapperPath,".rs")||wrappers[row.WrapperPath]||
  !typedIRManualRelative(row.Counterpart,".rs"){return fail()}
  if a.Mode=="construct_owned"{if row.ReceiverType!=""||row.ReceiverMode!=""{return fail()}}else if row.ReceiverType!=res.Type||row.ReceiverMode!=typedIROwnedV7ReceiverMode{return fail()}
  wrappers[row.WrapperPath]=true
 }
 return &r,nil
}

func typedIROwnedReceiptJoin(files map[string][]byte,r *typedIROwnedMaintenanceReport) error{
 fail:=func()error{return fmt.Errorf("different physical owned resource emission/report join")}
 g:=r.OwnedResource
 var rec typedIRManualAssetReceipt
 // Actual emitter writes canonical bytes. Prior receipt is evidence,
 // never a source proof or a substitute for the current checked plan.
 if err:=typedIROwnedCanonical(files["go2rust-manual-adapters.json"],&rec);err!=nil{return err}
 a:=rec.OwnedResource
 if rec.Schema!="go2rust-manual-adapters/receipt-v6"||rec.ManifestSHA256!=r.ManualManifestSHA256||a==nil||
 a.OrdinaryForwarding!=nil||a.Derived!=nil||
 rec.ReadOnlyRuntimePath!=""||rec.ReadOnlyRuntimeSHA256!=""||rec.ReceiverRuntimePath!=""||rec.ReceiverRuntimeSHA256!=""||
 rec.ResultRuntimePath!=""||rec.ResultRuntimeSHA256!=""||rec.ManualWrapperOperations<=0||rec.GeneratedOperations<=0||rec.GeneratedPackageInitializers<=0||
 a.ID!=g.ID||a.Spec!=g.Manifest.Resource||a.HandPath!=g.Snapshot||a.HandSHA256!=g.HandSHA256||
 !typedIRProjectRelative(rec.ManifestPath)||path.Join(path.Dir(rec.ManifestPath),g.Manifest.Resource.RustFile)!=g.Input||
 a.RootModulePath!=g.RootModule||a.RootModuleSHA256!=g.RootModuleSHA256||
 !reflect.DeepEqual(a.RuntimeSHA256,g.RuntimeSHA256)||len(rec.Adapters)!=r.ManualBodies||rec.ManualBodies!=r.ManualBodies{return fail()}
 if len(a.ErrorRoots)!=len(g.Manifest.ErrorRoots){return fail()}
 roots:=map[string]typedIROwnedV7RootSpec{}
 symbols:=map[IRSymbolID]bool{}
 instances:=map[IRInstanceID]bool{}
 for _,root:=range g.Manifest.ErrorRoots{roots[g.Manifest.Resource.Package+"#"+root.Variable]=root}
 for _,root:=range a.ErrorRoots{
  spec,ok:=roots[root.ID];if !ok||spec!=root.Spec||root.Symbol==0||symbols[root.Symbol]{return fail()};symbols[root.Symbol]=true;delete(roots,root.ID)
 }
 if len(roots)!=0{return fail()}
 for name,digest:=range g.RuntimeSHA256{if typedIRManualDigest(files[name])!=digest{return fail()}}
 if typedIRManualDigest(files[g.Snapshot])!=g.HandSHA256||typedIRManualDigest(files[g.RootModule])!=g.RootModuleSHA256{return fail()}
 rows:=map[string]typedIRManualMaintenanceRow{}
 specs:=map[string]typedIROwnedV7AdapterSpec{}
 for _,row:=range r.Declarations{rows[row.ID]=row}
 for _,spec:=range g.Manifest.Adapters{specs[spec.ID]=spec}
 var physical struct{Adapters []map[string]json.RawMessage `json:"adapters"`}
 if err:=json.Unmarshal(files["go2rust-manual-adapters.json"],&physical);err!=nil||len(physical.Adapters)!=len(rec.Adapters){return fail()}
 for i,row:=range rec.Adapters{
  if row==nil||row.Symbol==0||row.Instance==0||symbols[row.Symbol]||instances[row.Instance]||row.NeedsReadOnlyBytes||row.NeedsReceiverBorrow||row.ResultModes!=nil||row.FreshResultSource!=nil||row.FreshResultErrorBridge!=nil{return fail()}
  // A future compiler may know a different ABI extension, but this
  // resource-v7 maintenance reader may not adopt that receipt.
  for _,key:=range []string{"visible_byte_input","operation_owner","delegated_read"}{if _,exists:=physical.Adapters[i][key];exists{return fail()}}
  symbols[row.Symbol]=true;instances[row.Instance]=true
  prev,ok:=rows[row.DeclarationID];spec:=specs[row.DeclarationID]
  if !ok||row.OwnedResourceID!=g.ID||row.OwnedOperation!=spec.Mode||row.HandSymbol!=spec.Hand||
   row.DeclarationSHA256!=prev.DeclarationSHA256||row.BodySHA256!=prev.BodySHA256||row.OwnedABI!=prev.SignatureSHA256||
   row.GoPackage!=prev.Package||row.Function!=prev.Function||row.GoFile!=prev.GoFile||row.GoSHA256!=prev.GoSHA256||
   row.ReceiverType!=prev.ReceiverType||row.ReceiverMode!=prev.ReceiverMode||row.GoSignature!=prev.GoSignature||
   !reflect.DeepEqual(row.Modes,prev.Modes)||row.Role!="manual"||row.OriginalRust!=prev.Counterpart||
   row.InputRustFile!=g.Manifest.Resource.RustFile||row.SourcePath!=g.Snapshot||row.RustSHA256!=g.HandSHA256||
   row.WrapperPath!=prev.WrapperPath||!typedIRManualCanonicalDigest(row.WrapperSHA256)||
   typedIRManualDigest(files[row.WrapperPath])!=row.WrapperSHA256||len(files[row.OriginalRust])==0{return fail()}
  delete(rows,row.DeclarationID)
 }
 if len(rows)!=0{return fail()}
 return nil
}

func typedIROwnedProjectReportJoin(o *typedIROwnedProjectOwnership,r *typedIROwnedMaintenanceReport) error {
 if !reflect.DeepEqual(o.Group,typedIROwnedGroupFor(r)){return fmt.Errorf("different shared resource ledger/report group")}
 rows:=map[string]typedIRProjectOwnedFile{}
 for _,row:=range o.Files{rows[row.Path]=row}
 for _,row:=range r.Declarations{
  cp:=rows[row.Counterpart]
  if cp.Role!=typedIRProjectCounterpartRole||cp.Owner!=row.Package||cp.Input!=row.GoFile||cp.InputSHA256!=row.GoSHA256||cp.InputRole!="production"{return fmt.Errorf("different shared resource counterpart ownership")}
 }
 g:=r.OwnedResource
 for name:=range g.RuntimeSHA256{if rows[name].Role!=typedIRProjectGeneratedRole{return fmt.Errorf("different resource runtime ownership")}}
 if rows[g.RootModule].Role!=typedIRProjectGeneratedRole||rows[typedIRManualMaintenancePath].Role!=typedIRProjectGeneratedRole||rows["go2rust-manual-adapters.json"].Role!=typedIRProjectGeneratedRole{return fmt.Errorf("different resource role/receipt ownership")}
 return nil
}

func (t *typedIRManualMaintenanceTxn) readOwnedPrior()error{
 files,ownership,err:=typedIROwnedReadPrevious(t.previous);if err!=nil{return err}
 report,err:=typedIROwnedDecodeReport(files[typedIRManualMaintenancePath]);if err!=nil{return err}
 if err=typedIROwnedProjectReportJoin(ownership,report);err!=nil{return err}
 if err=typedIROwnedReceiptJoin(files,report);err!=nil{return err}
 t.previousFiles=files;t.ownedPrior=report;t.prior=&report.typedIRManualMaintenanceReport
 if report.EntryPackage!=t.entryPackage{return fmt.Errorf("previous maintenance command package changed")}
 return nil
}

func (t *typedIRManualMaintenanceTxn) attachOwned()error{
 p:=t.p;v:=p.ownedV7
 if v==nil||v.manifest.Schema!=typedIROwnedV7Schema||p.manualPlan==nil||p.manualPlan.ownedV7!=v||
 t.opts.Candidate!=""{return fmt.Errorf("owned resource maintenance requires the same explicit v7 group; individual candidates are unsupported")}
 t.original=p.manualPlan;t.manifestPath=p.manualManifestPath;t.manualSHA=typedIRManualDigest(t.original.manifest)
 if in(t.original.root,t.out)||in(t.out,t.original.root)||t.previous!=""&&(in(t.original.root,t.previous)||in(t.previous,t.original.root))||
 in(t.out,v.physicalRust)||in(t.out,t.manifestPath)||t.previous!=""&&(in(t.previous,v.physicalRust)||in(t.previous,t.manifestPath)){
  return fmt.Errorf("owned resource hand input and manifest must be separate from managed output")
 }
 if err:=t.original.recheckSources();err!=nil{return err}
 if t.prior!=nil{
  if t.ownedPrior==nil||t.prior.Schema!=typedIROwnedMaintenanceSchema||t.ownedPrior.OwnedResource==nil||t.prior.ManualManifestSHA256!=t.manualSHA||
  !reflect.DeepEqual(t.ownedPrior.OwnedResource.Manifest,v.manifest){return fmt.Errorf("stale or changed owned resource group; explicit new baseline required")}
 }
 return nil
}

func (t *typedIRManualMaintenanceTxn) finishOwned(b *typedIRInstanceBindings)(*typedIRManualMaintenanceReport,[]typedIRProjectChange,error){
 p:=t.p;v:=p.ownedV7;files:=p.Compiler.files
 fail:=func()(*typedIRManualMaintenanceReport,[]typedIRProjectChange,error){return nil,nil,fmt.Errorf("different actual checked owned resource maintenance emission")}
 if v==nil||v.manifest.Schema!=typedIROwnedV7Schema||b==nil||b.Program!=p||t.original!=p.manualPlan||t.opts.Candidate!=""{return fail()}
 if err:=t.recheck();err!=nil{return nil,nil,err}
 var receipt typedIRManualAssetReceipt
 if err:=typedIROwnedCanonical(files["go2rust-manual-adapters.json"],&receipt);err!=nil{return nil,nil,err}
 resource:=receipt.OwnedResource;if resource==nil{return fail()}
 input,err:=filepath.Rel(p.Compiler.root,v.physicalRust);if err!=nil||!in(p.Compiler.root,v.physicalRust){return fail()}
 g:=&typedIROwnedMaintenanceGroup{ID:resource.ID,Manifest:v.manifest,Input:filepath.ToSlash(input),Snapshot:resource.HandPath,
 HandSHA256:resource.HandSHA256,RootModule:resource.RootModulePath,RootModuleSHA256:resource.RootModuleSHA256,RuntimeSHA256:resource.RuntimeSHA256}
 r:=&typedIROwnedMaintenanceReport{typedIRManualMaintenanceReport:typedIRManualMaintenanceReport{Schema:typedIROwnedMaintenanceSchema,EntryPackage:t.entryPackage,SourceSHA256:t.sourceSHA,
 CompilerSHA256:t.compilerSHA,ManualManifestSHA256:t.manualSHA,Promoted:[]string{},Declarations:[]typedIRManualMaintenanceRow{}},OwnedResource:g}
 byID:=map[string]*typedIRManualArtifact{}
 for _,a:=range receipt.Adapters{if a==nil||byID[a.DeclarationID]!=nil{return fail()};byID[a.DeclarationID]=a}
 for _,f:=range p.Functions{if f.ManualAdapter!=0{r.ManualBodies++}else{r.GeneratedBodies++}}
 for _,d:=range t.original.decls{
  if err:=v.revalidateOperation(d);err!=nil{return nil,nil,err}
  op:=d.lifecycle;spec:=op.spec;a:=byID[spec.ID]
  if a==nil||op.contract.ABI!=spec.ABISHA256{return fail()}
  bound,err:=t.original.bind(b,p.Function(a.Symbol));if err!=nil{return nil,nil,err}
  if bound==nil||bound.decl!=d{return fail()}
  cp,err:=typedIRMaintenanceCounterpart(p,bound.function,spec.GoFile);if err!=nil{return nil,nil,err}
  pkg,file,_,err:=typedIROwnedLifecycleSource(p,d.origin);if err!=nil{return nil,nil,err}
  row:=typedIRManualContractRow{ID:spec.ID,Package:v.manifest.Resource.Package,Function:spec.Function,ReceiverType:d.spec.ReceiverType,ReceiverMode:d.spec.ReceiverMode,
  GoFile:spec.GoFile,GoSHA256:spec.GoSHA256,GoFileVersion:pkg.Info.FileVersions[p.Files[file].AST],DeclarationSHA256:spec.DeclarationSHA256,
  BodySHA256:spec.BodySHA256,SignatureSHA256:op.contract.ABI,GoSignature:a.GoSignature,Modes:d.spec.Args}
  r.Declarations=append(r.Declarations,typedIRManualMaintenanceRow{typedIRManualContractRow:row,Ownership:"manual",Counterpart:cp,
  RustInput:g.Input,RustSHA256:g.HandSHA256,WrapperPath:a.WrapperPath,SnapshotPath:g.Snapshot})
 }
 sort.Slice(r.Declarations,func(i,j int)bool{return r.Declarations[i].ID<r.Declarations[j].ID})
 if err:=typedIROwnedReceiptJoin(files,r);err!=nil{return nil,nil,err}
 raw,err:=json.MarshalIndent(r,"","  ");if err!=nil{return nil,nil,err};raw=append(raw,'\n')
 if _,err=typedIROwnedDecodeReport(raw);err!=nil{return nil,nil,err}
 if t.prior!=nil{
  old:=t.ownedPrior;if old==nil{return fail()}
  // Only caller/profile-exact regeneration. Runtime bytes can improve
  // across compiler versions; root role ABI and source/hand groups
  // remain fixed. No implicit override removal or representation swap.
  if old.OwnedResource.ID!=g.ID||old.OwnedResource.Input!=g.Input||old.OwnedResource.HandSHA256!=g.HandSHA256||
   len(old.Declarations)!=len(r.Declarations){return fail()}
  for j,row:=range r.Declarations{
   previous:=old.Declarations[j]
   previousContract,currentContract:=previous.typedIRManualContractRow,row.typedIRManualContractRow
   // Go printer text is display-only, unlike the checked opaque ABI.
   previousContract.GoSignature="";currentContract.GoSignature=""
   if !reflect.DeepEqual(previousContract,currentContract)||previous.RustInput!=row.RustInput||previous.RustSHA256!=row.RustSHA256{
    return nil,nil,fmt.Errorf("stale checked owned resource declaration %s",row.ID)
   }
  }
 }
 if _,exists:=files[typedIRManualMaintenancePath];exists{return fail()}
 files[typedIRManualMaintenancePath]=raw
 ownership,err:=typedIROwnedOwnershipFor(files,p.Compiler.manifest,r);if err!=nil{return nil,nil,err}
 var changes []typedIRProjectChange
 if t.prior!=nil{
  current,old,err:=typedIROwnedReadPrevious(t.previous);if err!=nil{return nil,nil,err}
  if !reflect.DeepEqual(current,t.previousFiles){return nil,nil,fmt.Errorf("previous owned resource generation changed during translation")}
  var next typedIROwnedProjectOwnership
  if err=typedIROwnedCanonical(ownership,&next);err!=nil{return nil,nil,err}
  // Same path/value comparison implementation as the old profile,
  // with original explicit group roles, never its v1 decoder.
  changes,err=typedIRProjectCompareRows(current,t.previousFiles[typedIRProjectOwnershipPath],old.Files,next.Files)
  if err!=nil{return nil,nil,err}
 }
 files[typedIRProjectOwnershipPath]=ownership
 if _,err=os.Lstat(t.out);!os.IsNotExist(err){return fail()}
 return &r.typedIRManualMaintenanceReport,changes,nil
}
