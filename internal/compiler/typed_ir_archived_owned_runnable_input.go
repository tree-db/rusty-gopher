package compiler

// Explicit qualified observer-only input. The historic strict proposal is
// recognized by the route only to refuse. The actual prior V2 startup
// descriptor is custody-only, never a sealed execution authority.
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

const typedIROwnedArchiveRunnableSchema="go2rust-archived-owned-readonly-observer/v1"
const typedIROwnedArchiveRunnablePolicy="bounded-readonly-observer-explicit-original-startup-ownership/v1"
const typedIROwnedArchiveObserverOnlySchema="go2rust-archived-owned-observer-only-experiment/v1"
const typedIROwnedArchiveObserverOnlyPolicy="bounded-readonly-observer-selected-generated-startup-unentered-not-executed/v1"
type typedIROwnedArchiveRunnableStartupHandModule struct{
 RustFile string `json:"rust_file"`
 RustSHA256 string `json:"rust_sha256"`
 Module string `json:"module"`
}
type typedIROwnedArchiveRunnableSpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 MaterialManifestFile string `json:"material_manifest_file"`
 MaterialManifestSHA256 string `json:"material_manifest_sha256"`
 StartupDispositionFile string `json:"startup_disposition_file"`
 StartupDispositionSHA256 string `json:"startup_disposition_sha256"`
 StartupHandModules []typedIROwnedArchiveRunnableStartupHandModule `json:"startup_hand_modules"`
}
type typedIROwnedArchiveRunnableInputs struct{
 spec *typedIROwnedArchiveRunnableSpec
 raw []byte
 path,root string
 combined *typedIROwnedArchiveCombinedInputs
 dispositionRaw []byte
 dispositionPath string
 originalCargo []byte
 originalCargoPath string
 startupHand map[string][]byte
 runtimeResult,runtimeReceipt []byte // immutable explicit retained native profile metadata only
 runtimeResultPath,runtimeReceiptPath string
 regenRequest *typedIROwnedArchivedObserverOnlyRegenerationInput // explicit successor only
 projectedRequest *typedIRArchivedProjectedMethodsInput // explicit projected-method experiment only
 projectedGetRequest *typedIRArchivedProjectedGetInput // explicit additive bytes projection only
 projectedGetAppendRequest *typedIRArchivedProjectedGetAppendInput // explicit generated nil-only append successor only
 projectedPointerAppendRequest *typedIRArchivedProjectedPointerAppendInput // explicit generated selected pointer helper successor only
}

func typedIROwnedArchiveRunnableDecode(raw []byte)(*typedIROwnedArchiveRunnableSpec,error){
 fail:=func()(*typedIROwnedArchiveRunnableSpec,error){return nil,fmt.Errorf("invalid explicit archived bounded read-only observer runnable request")}
 d:=json.NewDecoder(bytes.NewReader(raw));if err:=typedIRManualJSONValue(d);err!=nil{return nil,err}
 if _,err:=d.Token();err!=io.EOF{return fail()}
 top,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","material_manifest_file","material_manifest_sha256","startup_disposition_file","startup_disposition_sha256","startup_hand_modules")
 if err!=nil{return nil,err}
 var rows []json.RawMessage
 if err:=json.Unmarshal(top["startup_hand_modules"],&rows);err!=nil||len(rows)==0||len(rows)>64{return fail()}
 for _,row:=range rows{if _,err:=typedIRDependencyCapsuleKeys(row,"rust_file","rust_sha256","module");err!=nil{return nil,err}}
 var out typedIROwnedArchiveRunnableSpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if err:=d.Decode(&out);err!=nil{return nil,err}
 if out.Schema!=typedIROwnedArchiveObserverOnlySchema||out.SourcePolicy!=typedIROwnedArchiveObserverOnlyPolicy||
 !typedIRManualRelative(out.MaterialManifestFile,".json")||filepath.Base(out.MaterialManifestFile)!=out.MaterialManifestFile||
 !typedIRManualRelative(out.StartupDispositionFile,".json")||filepath.Base(out.StartupDispositionFile)!=out.StartupDispositionFile||
 out.MaterialManifestFile==out.StartupDispositionFile||!typedIRManualCanonicalDigest(out.MaterialManifestSHA256)||
 !typedIRManualCanonicalDigest(out.StartupDispositionSHA256){return fail()}
 files,modules:=map[string]bool{},map[string]bool{}
 for _,row:=range out.StartupHandModules{
  if !typedIRManualRelative(row.RustFile,".rs")||!typedIRManualCanonicalDigest(row.RustSHA256)||
   !typedIROwnedLifecycleRustIdent(row.Module)||files[row.RustFile]||modules[row.Module]||
   strings.HasPrefix(row.Module,"p_")||strings.HasPrefix(row.Module,"source_")||strings.HasPrefix(row.Module,"manual_adapter_")||
   strings.HasPrefix(row.Module,"go_")||strings.HasPrefix(row.Module,"typed_ir_")||row.Module=="main"||row.Module=="generated_resource"{
    return fail()
  }
  files[row.RustFile]=true;modules[row.Module]=true
 }
 return &out,nil
}
func typedIROwnedArchiveRunnableCapture(root,path string,raw []byte)(*typedIROwnedArchiveRunnableInputs,error){
 fail:=func(detail string)(*typedIROwnedArchiveRunnableInputs,error){return nil,fmt.Errorf("unproved exact bounded original runnable inputs: %s",detail)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("canonical physical request")}
 physical,err:=filepath.EvalSymlinks(path);if err!=nil||physical!=path{return fail("canonical physical request")}
 st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular(){return fail("regular actual request")}
 current,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(current,raw){return fail("same exact request bytes")}
 spec,err:=typedIROwnedArchiveRunnableDecode(raw);if err!=nil{return nil,err}
 materialBytes,materialPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.MaterialManifestFile,spec.MaterialManifestSHA256);if err!=nil{return nil,err}
 combined,err:=typedIROwnedArchiveCombinedCapture(root,materialPath,materialBytes);if err!=nil{return nil,err}
 if combined.spec.Schema!=typedIROwnedArchiveMaterialSchema||combined.spec.SourcePolicy!=typedIROwnedArchiveMaterialPolicy{return fail("actual exact explicit material combined original candidate")}
 disposition,dispositionPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.StartupDispositionFile,spec.StartupDispositionSHA256);if err!=nil{return nil,err}
 if len(disposition)==0{return fail("exact explicit original startup owner disposition input")}
 manifest,err:=typedIRDecodeArchivedRunnableStartupDisposition(disposition);if err!=nil{return nil,err}
 if manifest.CombinedInputSHA!=typedIRManualDigest(combined.raw)||manifest.StockSourceSnapshotSHA!=combined.spec.OpaqueSourceSnapshotSHA256{return fail("same exact actual material candidate and retained opaque source snapshot in startup disposition")}
 library:=combined.library
 cargo,cargoPath,err:=typedIROwnedArchiveLibraryReadFile(root,library.source.Cargo.ManifestFile,library.source.Cargo.ManifestSHA256);if err!=nil{return nil,err}
 if err:=typedIROwnedArchiveLibraryCargoFor(cargo,library.cargo);err!=nil{return nil,err}
 registration,err:=typedIRDecodeArchivedOwnedCallableRegistrationSupplement(combined.registrationRaw);if err!=nil{return nil,err}
 startupBytes,startupPath,err:=typedIRReadArchivedOwnedCallableStartupManifest(root,registration);if err!=nil{return nil,err}
 startup,err:=typedIRDecodeArchivedOwnedStartupSupplement(startupBytes);if err!=nil{return nil,err}
 expected:=map[string]string{};modules:=map[string]bool{}
 for _,asset:=range library.source.HandAssets{modules[asset.Module]=true}
 for _,row:=range startup.StartupAdapters{
  if old,ok:=expected[row.Hand.RustFile];ok&&old!=row.Hand.RustSHA256{return fail("different same startup hand file pins")}
  expected[row.Hand.RustFile]=row.Hand.RustSHA256
 }
 hand:=map[string][]byte{}
 for _,row:=range spec.StartupHandModules{
  if expected[row.RustFile]!=row.RustSHA256||modules[row.Module]||hand[row.RustFile]!=nil{return fail("exact distinct actual startup hand module roster")}
  _,data,e:=typedIRManualRustBytes(root,row.RustFile);if e!=nil||typedIRManualDigest(data)!=row.RustSHA256{return fail("exact actual startup hand source bytes")}
  hand[row.RustFile]=data;modules[row.Module]=true
 }
 if len(hand)!=len(expected){return fail("complete exact startup hand module roster")}
 var runtimeResult,runtimeReceipt []byte;var runtimeResultPath,runtimeReceiptPath string
 allPaths:=[]string{path,materialPath,dispositionPath,cargoPath,library.path,library.sourcePath,library.cargoPath,filepath.Join(root,library.source.Cargo.LockFile),combined.registrationPath,startupPath}
 if profile:=manifest.LanguageRuntimeProfile;profile!=nil{
  runtimeResult,runtimeResultPath,err=typedIROwnedArchiveLibraryReadFile(root,profile.NativeResultFile,profile.NativeResultSHA);if err!=nil{return nil,err}
  runtimeReceipt,runtimeReceiptPath,err=typedIROwnedArchiveLibraryReadFile(root,profile.NativeProcessReceiptFile,profile.NativeProcessReceiptSHA);if err!=nil{return nil,err}
  if len(runtimeResult)==0||len(runtimeReceipt)==0{return fail("actual explicit retained native runtime profile metadata")}
  allPaths=append(allPaths,runtimeResultPath,runtimeReceiptPath)
 }
 seen:=map[string]bool{}
 for _,p:=range allPaths{
  if seen[p]{return fail("distinct original manifest and Cargo input paths")};seen[p]=true
 }
 return &typedIROwnedArchiveRunnableInputs{spec:spec,raw:append([]byte(nil),raw...),path:path,root:root,combined:combined,
 dispositionRaw:disposition,dispositionPath:dispositionPath,originalCargo:cargo,originalCargoPath:cargoPath,startupHand:hand,
 runtimeResult:runtimeResult,runtimeReceipt:runtimeReceipt,runtimeResultPath:runtimeResultPath,runtimeReceiptPath:runtimeReceiptPath},nil
}
// The experiment is a positively selected input policy; strict
// startup ownership is not inferred from its retained row descriptor.
func(in *typedIROwnedArchiveRunnableInputs) observerOnly()bool{
 return in!=nil&&in.spec!=nil&&in.spec.Schema==typedIROwnedArchiveObserverOnlySchema&&in.spec.SourcePolicy==typedIROwnedArchiveObserverOnlyPolicy
}
func(in *typedIROwnedArchiveRunnableInputs) recheck()error{
 if in==nil{return fmt.Errorf("missing explicit bounded runnable input")}
 current,err:=os.ReadFile(in.path);if err!=nil||!bytes.Equal(current,in.raw){return fmt.Errorf("changed exact original runnable request")}
 now,err:=typedIROwnedArchiveRunnableCapture(in.root,in.path,current);if err!=nil{return err}
 original:=*in;original.regenRequest=nil;original.projectedRequest=nil;original.projectedGetRequest=nil;original.projectedGetAppendRequest=nil;original.projectedPointerAppendRequest=nil
 if !reflect.DeepEqual(now,&original){return fmt.Errorf("changed exact original runnable input/source/hand transaction")}
 if in.projectedRequest!=nil{if !in.observerOnly()||in.regenRequest!=nil||in.projectedRequest.observer!=in{return fmt.Errorf("different actual projected observer request")};if err:=in.projectedRequest.recheckDescriptor();err!=nil{return err}}
 if in.projectedGetRequest!=nil{if in.projectedRequest==nil||in.projectedGetRequest.has!=in.projectedRequest||in.regenRequest!=nil{return fmt.Errorf("different actual additive projected bytes request")};if err:=in.projectedGetRequest.recheckDescriptor();err!=nil{return err}}
 if in.projectedGetAppendRequest!=nil{if in.projectedGetRequest==nil||in.projectedGetAppendRequest.get!=in.projectedGetRequest||in.regenRequest!=nil{return fmt.Errorf("different actual generated GetAppend request")};if err:=in.projectedGetAppendRequest.recheckDescriptor();err!=nil{return err}}
 if in.projectedPointerAppendRequest!=nil{if in.projectedGetAppendRequest==nil||in.projectedPointerAppendRequest.getAppend!=in.projectedGetAppendRequest||in.regenRequest!=nil{return fmt.Errorf("different actual generated pointer append request")};if err:=in.projectedPointerAppendRequest.recheckDescriptor();err!=nil{return err}}
 if in.regenRequest!=nil{
  if !in.observerOnly()||in.regenRequest.spec.CurrentObserverManifestSHA256!=typedIRManualDigest(in.raw){return fmt.Errorf("different actual observer-only regeneration request")}
  if err:=in.regenRequest.recheck();err!=nil{return err}
 }
 return nil
}
