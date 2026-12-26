package compiler

// Explicit observer-only caller successor. The previous output is an
// authenticated immutable input, never an output directory or permission to
// promote a manual implementation. It does not authorize original startup.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "strings"
)

const typedIROwnedArchiveObserverOnlyRegenerationSchema="go2rust-archived-owned-observer-only-regeneration/v1"
const typedIROwnedArchiveObserverOnlyRegenerationPolicy="bounded-readonly-observer-caller-only-regeneration/v1"

type typedIROwnedArchivedObserverOnlyRegenerationSpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 CurrentObserverManifestFile string `json:"current_observer_manifest_file"`
 CurrentObserverManifestSHA256 string `json:"current_observer_manifest_sha256"`
 PreviousOutputDir string `json:"previous_output_dir"`
 PreviousPrimarySHA256 string `json:"previous_primary_sha256"`
 PreviousOwnershipSHA256 string `json:"previous_ownership_sha256"`
 PriorObserverManifestFile string `json:"prior_observer_manifest_file"`
 PriorObserverManifestSHA256 string `json:"prior_observer_manifest_sha256"`
 PriorMaterialManifestFile string `json:"prior_material_manifest_file"`
 PriorMaterialManifestSHA256 string `json:"prior_material_manifest_sha256"`
 PriorStartupDispositionFile string `json:"prior_startup_disposition_file"`
 PriorStartupDispositionSHA256 string `json:"prior_startup_disposition_sha256"`
 PriorSourceSnapshotFile string `json:"prior_source_snapshot_file"`
 PriorSourceSnapshotSHA256 string `json:"prior_source_snapshot_sha256"`
 PriorCallerFile string `json:"prior_caller_file"`
 GoFile string `json:"go_file"`
 PriorGoSHA256 string `json:"prior_go_sha256"`
 CurrentGoSHA256 string `json:"current_go_sha256"`
 ChangedDeclarations []string `json:"changed_generated_declarations"`
}
type typedIROwnedArchivedObserverOnlyRegenerationInput struct{
 spec *typedIROwnedArchivedObserverOnlyRegenerationSpec
 path,root string
 raw []byte
 previous *typedIROwnedArchivedObserverOnlyPrevious
 priorObserver,priorMaterial,priorDisposition,priorSnapshot,priorCaller []byte
}
type typedIROwnedArchivedObserverOnlyRegeneration struct{
 request *typedIROwnedArchivedObserverOnlyRegenerationInput
 previous *typedIROwnedArchivedObserverOnlyPrevious
 revision *typedIROwnedArchivedObserverOnlyCallerArchiveRevision
 source *IRProgram
 input *typedIROwnedArchiveRunnableInputs
}

func typedIROwnedArchivedObserverOnlyRegenerationDecode(raw []byte)(*typedIROwnedArchivedObserverOnlyRegenerationSpec,error){
 fail:=func()(*typedIROwnedArchivedObserverOnlyRegenerationSpec,error){return nil,fmt.Errorf("invalid explicit observer-only caller regeneration request")}
 if len(raw)==0||len(raw)>1<<20{return fail()}
 decoder:=json.NewDecoder(bytes.NewReader(raw));if err:=typedIRManualJSONValue(decoder);err!=nil{return nil,err}
 if _,err:=decoder.Token();err!=io.EOF{return fail()}
 if _,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","current_observer_manifest_file","current_observer_manifest_sha256",
  "previous_output_dir","previous_primary_sha256","previous_ownership_sha256","prior_observer_manifest_file","prior_observer_manifest_sha256",
  "prior_material_manifest_file","prior_material_manifest_sha256","prior_startup_disposition_file","prior_startup_disposition_sha256",
  "prior_source_snapshot_file","prior_source_snapshot_sha256","prior_caller_file","go_file","prior_go_sha256","current_go_sha256","changed_generated_declarations");err!=nil{return nil,err}
 var out typedIROwnedArchivedObserverOnlyRegenerationSpec
 decoder=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields();if err:=decoder.Decode(&out);err!=nil{return nil,err}
 if out.Schema!=typedIROwnedArchiveObserverOnlyRegenerationSchema||out.SourcePolicy!=typedIROwnedArchiveObserverOnlyRegenerationPolicy||
  !filepath.IsAbs(out.PreviousOutputDir)||filepath.Clean(out.PreviousOutputDir)!=out.PreviousOutputDir||
  !typedIRSelectedSourceRelative(out.GoFile)||!strings.HasSuffix(out.GoFile,".go")||
  !typedIRManualCanonicalDigest(out.PriorGoSHA256)||!typedIRManualCanonicalDigest(out.CurrentGoSHA256)||out.PriorGoSHA256==out.CurrentGoSHA256||
  !typedIRManualCanonicalDigest(out.PreviousPrimarySHA256)||!typedIRManualCanonicalDigest(out.PreviousOwnershipSHA256)||
  len(out.ChangedDeclarations)==0||len(out.ChangedDeclarations)>64{return fail()}
 files:=map[string]bool{}
 for _,pair:=range [][3]string{
  {out.CurrentObserverManifestFile,out.CurrentObserverManifestSHA256,".json"},
  {out.PriorObserverManifestFile,out.PriorObserverManifestSHA256,".json"},
  {out.PriorMaterialManifestFile,out.PriorMaterialManifestSHA256,".json"},
  {out.PriorStartupDispositionFile,out.PriorStartupDispositionSHA256,".json"},
  {out.PriorSourceSnapshotFile,out.PriorSourceSnapshotSHA256,".json"},
  {out.PriorCallerFile,out.PriorGoSHA256,".go"},
 }{
  if !typedIRManualRelative(pair[0],pair[2])||filepath.Base(pair[0])!=pair[0]||!typedIRManualCanonicalDigest(pair[1])||files[pair[0]]{return fail()}
  files[pair[0]]=true
 }
 for i,id:=range out.ChangedDeclarations{
  if !typedIRProjectIdentity(id)||i!=0&&out.ChangedDeclarations[i-1]>=id{return fail()}
 }
 return &out,nil
}

func typedIROwnedArchivedObserverOnlyRegenerationCapture(root,path string,raw []byte)(*typedIROwnedArchiveRunnableInputs,error){
 fail:=func(reason string)(*typedIROwnedArchiveRunnableInputs,error){return nil,fmt.Errorf("unproved exact observer-only caller regeneration inputs: %s",reason)}
 if filepath.Dir(path)!=root||root==""{return fail("actual canonical outer request")}
 physical,err:=filepath.EvalSymlinks(path);if err!=nil||physical!=path{return fail("canonical physical outer request")}
 info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return fail("regular original outer request")}
 actual,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(actual,raw){return fail("exact saved outer request bytes")}
 spec,err:=typedIROwnedArchivedObserverOnlyRegenerationDecode(raw);if err!=nil{return nil,err}
 current,currentPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.CurrentObserverManifestFile,spec.CurrentObserverManifestSHA256);if err!=nil{return nil,err}
 input,err:=typedIROwnedArchiveRunnableCapture(root,currentPath,current);if err!=nil{return nil,err}
 if !input.observerOnly()||input.regenRequest!=nil{return fail("distinct positive current observer-only input")}
 previous,err:=loadTypedIROwnedArchivedObserverOnlyPrevious(spec.PreviousOutputDir,spec.PreviousPrimarySHA256,spec.PreviousOwnershipSHA256);if err!=nil{return nil,err}
 if previous==nil||previous.path!=spec.PreviousOutputDir{return fail("exact prior immutable physical observer output")}
 if previous.ledger.RequestSHA256!=spec.PriorObserverManifestSHA256||previous.ledger.MaterialManifestSHA256!=spec.PriorMaterialManifestSHA256||
  previous.ledger.StartupDispositionSHA256!=spec.PriorStartupDispositionSHA256{return fail("previous emitted ownership exact original manifest digests")}
 priorObserver,priorObserverPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.PriorObserverManifestFile,spec.PriorObserverManifestSHA256);if err!=nil{return nil,err}
 priorMaterial,priorMaterialPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.PriorMaterialManifestFile,spec.PriorMaterialManifestSHA256);if err!=nil{return nil,err}
 priorDisposition,priorDispositionPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.PriorStartupDispositionFile,spec.PriorStartupDispositionSHA256);if err!=nil{return nil,err}
 priorSnapshot,priorSnapshotPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.PriorSourceSnapshotFile,spec.PriorSourceSnapshotSHA256);if err!=nil{return nil,err}
 priorCaller,priorCallerPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.PriorCallerFile,spec.PriorGoSHA256);if err!=nil{return nil,err}
 // Only the current material/source snapshot/disposition digest axis may
 // change. All stable data and exact unentered custody-only rows remain
 // the same. The current strict contract IDs confer no experimental authority.
 oldSpec,err:=typedIROwnedArchiveRunnableDecode(priorObserver);if err!=nil{return nil,err}
 if oldSpec.Schema!=typedIROwnedArchiveObserverOnlySchema||oldSpec.SourcePolicy!=typedIROwnedArchiveObserverOnlyPolicy||
  oldSpec.MaterialManifestSHA256!=spec.PriorMaterialManifestSHA256||oldSpec.StartupDispositionSHA256!=spec.PriorStartupDispositionSHA256{return fail("exact prior positive observer descriptor")}
 oldSpec.MaterialManifestSHA256=input.spec.MaterialManifestSHA256;oldSpec.StartupDispositionSHA256=input.spec.StartupDispositionSHA256
 if !reflect.DeepEqual(oldSpec,input.spec){return fail("observer manifest changed outside current material and disposition digests")}
 oldMaterial,err:=typedIROwnedArchiveCombinedDecode(priorMaterial);if err!=nil{return nil,err}
 if oldMaterial.Schema!=typedIROwnedArchiveMaterialSchema||oldMaterial.SourcePolicy!=typedIROwnedArchiveMaterialPolicy||
  oldMaterial.OpaqueSourceSnapshotSHA256!=spec.PriorSourceSnapshotSHA256||oldMaterial.OpaqueSourceSnapshotSHA256==input.combined.spec.OpaqueSourceSnapshotSHA256{return fail("exact distinct historical and current material source snapshots")}
 oldMaterial.OpaqueSourceSnapshotSHA256=input.combined.spec.OpaqueSourceSnapshotSHA256
 if !reflect.DeepEqual(oldMaterial,input.combined.spec){return fail("material descriptor changed outside current source snapshot digest")}
 oldDisposition,err:=typedIRDecodeArchivedRunnableStartupDisposition(priorDisposition);if err!=nil{return nil,err}
 newDisposition,err:=typedIRDecodeArchivedRunnableStartupDisposition(input.dispositionRaw);if err!=nil{return nil,err}
 if oldDisposition.CombinedInputSHA!=spec.PriorMaterialManifestSHA256||oldDisposition.StockSourceSnapshotSHA!=spec.PriorSourceSnapshotSHA256{return fail("prior startup custody descriptor exact original material and source digest")}
 oldDisposition.CombinedInputSHA=newDisposition.CombinedInputSHA;oldDisposition.StockSourceSnapshotSHA=newDisposition.StockSourceSnapshotSHA
 if !reflect.DeepEqual(oldDisposition,newDisposition){return fail("changed original source root and opaque identity/custody rows")}
 if previous.ledger.ResourceManifestSHA256!=typedIRManualDigest(input.combined.library.sourceManifest)||
  previous.ledger.LibraryManifestSHA256!=typedIRManualDigest(input.combined.library.raw)||
  previous.ledger.RegistrationManifestSHA256!=typedIRManualDigest(input.combined.registrationRaw)||
  previous.ledger.CargoManifestSHA256!=typedIRManualDigest(input.originalCargo)||
  previous.ledger.CargoLockSHA256!=typedIRManualDigest(input.combined.library.lock){return fail("stable current hand/resource/registration/Cargo manifest bytes")}
 paths:=map[string]bool{}
 for _,p:=range []string{path,currentPath,priorObserverPath,priorMaterialPath,priorDispositionPath,priorSnapshotPath,priorCallerPath,
  input.combined.path,input.dispositionPath,input.combined.opaqueSnapshotPath,input.combined.library.path,input.combined.library.sourcePath,
  input.originalCargoPath,input.combined.library.cargoPath,input.combined.registrationPath}{
  if p==""||paths[p]{return fail("distinct actual historical/current input files")};paths[p]=true
 }
 req:=&typedIROwnedArchivedObserverOnlyRegenerationInput{spec:spec,path:path,root:root,raw:append([]byte(nil),raw...),previous:previous,
  priorObserver:priorObserver,priorMaterial:priorMaterial,priorDisposition:priorDisposition,priorSnapshot:priorSnapshot,priorCaller:priorCaller}
 input.regenRequest=req
 if err:=req.recheck();err!=nil{return nil,err}
 return input,nil
}
func(req *typedIROwnedArchivedObserverOnlyRegenerationInput)recheck()error{
 if req==nil||req.spec==nil||req.previous==nil{return fmt.Errorf("missing exact observer-only caller successor transaction")}
 current,err:=os.ReadFile(req.path);if err!=nil||!bytes.Equal(current,req.raw){return fmt.Errorf("changed exact outer observer-only regeneration input")}
 physical,err:=filepath.EvalSymlinks(req.path);if err!=nil||physical!=req.path{return fmt.Errorf("changed canonical outer observer-only regeneration request")}
 stat,err:=os.Lstat(req.path);if err!=nil||!stat.Mode().IsRegular(){return fmt.Errorf("changed outer observer-only request file kind")}
 spec:=req.spec
 for _,item:=range []struct{file,sha string;raw []byte}{
  {spec.PriorObserverManifestFile,spec.PriorObserverManifestSHA256,req.priorObserver},
  {spec.PriorMaterialManifestFile,spec.PriorMaterialManifestSHA256,req.priorMaterial},
  {spec.PriorStartupDispositionFile,spec.PriorStartupDispositionSHA256,req.priorDisposition},
  {spec.PriorSourceSnapshotFile,spec.PriorSourceSnapshotSHA256,req.priorSnapshot},
  {spec.PriorCallerFile,spec.PriorGoSHA256,req.priorCaller},
 }{
  current,_,err:=typedIROwnedArchiveLibraryReadFile(req.root,item.file,item.sha)
  if err!=nil||!bytes.Equal(current,item.raw){return fmt.Errorf("changed actual historical caller regeneration input %s",item.file)}
 }
 return req.previous.recheck()
}
func typedIROwnedArchivedObserverOnlyRegenerationPaths(sourceRoot,out string,req *typedIROwnedArchivedObserverOnlyRegenerationInput)error{
 if req==nil||req.previous==nil{return fmt.Errorf("missing actual prior immutable observer output")}
 within:=func(a,b string)bool{rel,err:=filepath.Rel(a,b);return err==nil&&(rel=="."||rel!=".."&&!filepath.IsAbs(rel)&&!strings.HasPrefix(rel,".."+string(filepath.Separator)))}
 prior:=req.previous.path
 source,err:=filepath.EvalSymlinks(sourceRoot);if err!=nil||source!=sourceRoot||!filepath.IsAbs(source)||!filepath.IsAbs(out)||filepath.Clean(out)!=out{return fmt.Errorf("canonical actual source and fresh output required")}
 if within(prior,source)||within(source,prior)||within(prior,out)||within(out,prior)||within(prior,req.root)||within(req.root,prior)||within(out,req.root)||within(req.root,out){return fmt.Errorf("observer regeneration source, prior output, request and fresh output must be physically disjoint")}
 return nil
}
func typedIROwnedArchivedObserverOnlyRegenerationFor(source *IRProgram,input *typedIROwnedArchiveRunnableInputs)(*typedIROwnedArchivedObserverOnlyRegeneration,error){
 if source==nil||input==nil||!input.observerOnly()||input.regenRequest==nil||input.combined==nil{return nil,fmt.Errorf("missing actual observer-only caller revision input")}
 req:=input.regenRequest
 if err:=input.recheck();err!=nil{return nil,err}
 spec:=req.spec;prior:=req.previous
 revision,err:=typedIROwnedArchivedObserverOnlyCallerArchiveRevisionFor(source,prior.ledger.ActualArchivePinSHA256,prior.ledger.ActualArchiveNativeInputSHA256,
  req.priorSnapshot,spec.PriorSourceSnapshotSHA256,input.combined.opaqueSnapshotRaw,input.combined.spec.OpaqueSourceSnapshotSHA256,
  spec.GoFile,spec.PriorGoSHA256,spec.CurrentGoSHA256,spec.ChangedDeclarations,req.priorCaller)
 if err!=nil{return nil,err}
 if revision==nil||revision.HistoricalNativeExecutedForRevision||revision.SourceAuthority||revision.RuntimeAuthority{return nil,fmt.Errorf("different actual source-only caller archive revision custody")}
 return &typedIROwnedArchivedObserverOnlyRegeneration{request:req,previous:prior,revision:revision,source:source,input:input},nil
}
