package compiler

// Distinct opt-in source/IR combined candidate route. This request
// cannot emit a runnable or private library crate. It binds exact
// prior resource/hand/source descriptor and startup supplement bytes,
// observes one actual combined graph, and preserves every unresolved
// original startup/effect/provider obligation.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
)

const typedIROwnedArchiveCombinedSchema="go2rust-archived-owned-combined-candidate/v1"
const typedIROwnedArchiveCombinedPolicy="original-caller-retained-startup-combined-observation-no-execution/v1"
const typedIROwnedArchiveMaterialSchema="go2rust-archived-owned-material-startup-candidate/v1"
const typedIROwnedArchiveMaterialPolicy="original-caller-generated-source-value-startup-observation-no-execution/v1"
type typedIROwnedArchiveCombinedSpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 LibraryManifestFile string `json:"library_manifest_file"`
 LibraryManifestSHA256 string `json:"library_manifest_sha256"`
 RegistrationManifestFile string `json:"registration_manifest_file"`
 RegistrationManifestSHA256 string `json:"registration_manifest_sha256"`
 OpaqueSourceSnapshotFile string `json:"opaque_source_snapshot_file,omitempty"`
 OpaqueSourceSnapshotSHA256 string `json:"opaque_source_snapshot_sha256,omitempty"`
}
type typedIROwnedArchiveCombinedInputs struct{
 spec *typedIROwnedArchiveCombinedSpec
 raw []byte
 path,root string
 library *typedIROwnedArchiveLibraryInputs
 registrationRaw []byte
 registrationPath string
 opaqueSnapshotRaw []byte
 opaqueSnapshotPath string
}

func typedIROwnedArchiveCombinedDecode(raw []byte)(*typedIROwnedArchiveCombinedSpec,error){
 fail:=func()(*typedIROwnedArchiveCombinedSpec,error){return nil,fmt.Errorf("invalid explicit archived owned combined source candidate")}
 d:=json.NewDecoder(bytes.NewReader(raw));if err:=typedIRManualJSONValue(d);err!=nil{return nil,err}
 if _,err:=d.Token();err!=io.EOF{return fail()}
 var envelope struct{Schema string `json:"schema"`}
 if err:=json.Unmarshal(raw,&envelope);err!=nil{return fail()}
 keys:=[]string{"schema","source_policy","library_manifest_file","library_manifest_sha256","registration_manifest_file","registration_manifest_sha256"}
 if envelope.Schema==typedIROwnedArchiveMaterialSchema{keys=append(keys,"opaque_source_snapshot_file","opaque_source_snapshot_sha256")}
 if _,err:=typedIRDependencyCapsuleKeys(raw,keys...);err!=nil{return nil,err}
 var out typedIROwnedArchiveCombinedSpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if err:=d.Decode(&out);err!=nil{return nil,err}
 if !(out.Schema==typedIROwnedArchiveCombinedSchema&&out.SourcePolicy==typedIROwnedArchiveCombinedPolicy||out.Schema==typedIROwnedArchiveMaterialSchema&&out.SourcePolicy==typedIROwnedArchiveMaterialPolicy)||
 !typedIRManualRelative(out.LibraryManifestFile,".json")||filepath.Base(out.LibraryManifestFile)!=out.LibraryManifestFile||
 !typedIRManualRelative(out.RegistrationManifestFile,".json")||filepath.Base(out.RegistrationManifestFile)!=out.RegistrationManifestFile||
 out.LibraryManifestFile==out.RegistrationManifestFile||!typedIRManualCanonicalDigest(out.LibraryManifestSHA256)||
 !typedIRManualCanonicalDigest(out.RegistrationManifestSHA256){return fail()}
 if out.Schema==typedIROwnedArchiveMaterialSchema{
  if !typedIRManualRelative(out.OpaqueSourceSnapshotFile,".json")||filepath.Base(out.OpaqueSourceSnapshotFile)!=out.OpaqueSourceSnapshotFile||
   !typedIRManualCanonicalDigest(out.OpaqueSourceSnapshotSHA256)||out.OpaqueSourceSnapshotFile==out.LibraryManifestFile||out.OpaqueSourceSnapshotFile==out.RegistrationManifestFile{return fail()}
 }else if out.OpaqueSourceSnapshotFile!=""||out.OpaqueSourceSnapshotSHA256!=""{return fail()}
 return &out,nil
}
func typedIROwnedArchiveCombinedCapture(root,path string,raw []byte)(*typedIROwnedArchiveCombinedInputs,error){
 fail:=func(detail string)(*typedIROwnedArchiveCombinedInputs,error){return nil,fmt.Errorf("unproved exact combined archive source input: %s",detail)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("canonical physical request")}
 physical,err:=filepath.EvalSymlinks(path);if err!=nil||physical!=path{return fail("canonical physical combined request")}
 stat,err:=os.Lstat(path);if err!=nil||!stat.Mode().IsRegular(){return fail("regular physical combined request")}
 current,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(current,raw){return fail("exact stored combined request")}
 spec,err:=typedIROwnedArchiveCombinedDecode(raw);if err!=nil{return nil,err}
 libraryBytes,libraryPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.LibraryManifestFile,spec.LibraryManifestSHA256);if err!=nil{return nil,err}
 library,err:=typedIROwnedArchiveLibraryCapture(root,libraryPath,libraryBytes);if err!=nil{return nil,err}
 registration,registrationPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.RegistrationManifestFile,spec.RegistrationManifestSHA256);if err!=nil{return nil,err}
 reg,err:=typedIRDecodeArchivedOwnedCallableRegistrationSupplement(registration);if err!=nil{return nil,err}
 startup,sp,err:=typedIRReadArchivedOwnedCallableStartupManifest(root,reg);if err!=nil{return nil,err}
 supplement,err:=typedIRDecodeArchivedOwnedStartupSupplement(startup);if err!=nil{return nil,err}
 resource,rp,err:=typedIRReadArchivedOwnedStartupResourceManifest(root,supplement);if err!=nil{return nil,err}
 if rp!=library.sourcePath||!bytes.Equal(resource,library.sourceManifest){return fail("same actual original V11 resource manifest in both explicit inputs")}
 var snapshot []byte;var snapshotPath string
 paths:=[]string{path,libraryPath,registrationPath,sp,rp,library.cargoPath,filepath.Join(root,library.source.Cargo.ManifestFile),filepath.Join(root,library.source.Cargo.LockFile)}
 if spec.Schema==typedIROwnedArchiveMaterialSchema{
  snapshot,snapshotPath,err=typedIROwnedArchiveLibraryReadFile(root,spec.OpaqueSourceSnapshotFile,spec.OpaqueSourceSnapshotSHA256);if err!=nil{return nil,err}
  if len(snapshot)==0{return fail("actual exact retained opaque stock source snapshot")};paths=append(paths,snapshotPath)
 }
 seen:=map[string]bool{}
 for _,p:=range paths{
  if seen[p]{return fail("distinct physical manifest and Cargo inputs")};seen[p]=true
 }
 return &typedIROwnedArchiveCombinedInputs{spec:spec,raw:append([]byte(nil),raw...),path:path,root:root,library:library,registrationRaw:registration,registrationPath:registrationPath,opaqueSnapshotRaw:snapshot,opaqueSnapshotPath:snapshotPath},nil
}
func (in *typedIROwnedArchiveCombinedInputs) recheck()error{
 if in==nil{return fmt.Errorf("missing explicit combined archive input")}
 current,err:=os.ReadFile(in.path);if err!=nil||!bytes.Equal(current,in.raw){return fmt.Errorf("changed actual explicit combined request")}
 now,err:=typedIROwnedArchiveCombinedCapture(in.root,in.path,current);if err!=nil{return err}
 if !reflect.DeepEqual(now,in){return fmt.Errorf("changed exact archived combined input transaction")}
 return nil
}
func(in *typedIROwnedArchiveCombinedInputs) recheckOwned(owned *typedIROwnedV7Input)error{
 if in==nil||in.library==nil||owned==nil||owned.archiveCombined!=in||owned.archiveLibrary!=nil||
 owned.manifest.Schema!=typedIROwnedV13Schema||owned.path!=in.registrationPath||owned.root!=in.root||
 owned.archiveCut==nil||owned.archiveStartup==nil||owned.archiveRegistration==nil||owned.program!=nil||
 owned.archiveResourceManifestPath!=in.library.sourcePath||!bytes.Equal(owned.raw,in.library.sourceManifest)||
 !bytes.Equal(owned.archiveRegistrationRaw,in.registrationRaw)||!reflect.DeepEqual(*owned.archiveCut,in.library.source){
  return fmt.Errorf("different exact combined archive source/hand/startup transaction")
 }
 return in.recheck()
}
func prepareTypedIROwnedArchiveCombinedInput(src,name string)(*typedIROwnedArchiveCombinedInputs,error){
 if name==""{return nil,nil}
 path,raw,err:=typedIRManualInputBytes(&IRProgram{Compiler:&Compiler{root:src}},name);if err!=nil{return nil,nil}
 var envelope struct{Schema string `json:"schema"`}
 if err:=json.Unmarshal(raw,&envelope);err!=nil||envelope.Schema!=typedIROwnedArchiveCombinedSchema&&envelope.Schema!=typedIROwnedArchiveMaterialSchema{return nil,nil}
 return typedIROwnedArchiveCombinedCapture(filepath.Dir(path),path,raw)
}
type typedIROwnedArchiveCombinedRefusal struct{
 Schema string `json:"schema"`
 Stage string `json:"stage"`
 Failure string `json:"failure"`
 Emission string `json:"emission"`
 Observation *typedIROwnedV11CutRefusal `json:"source_observation,omitempty"`
}
func typedIROwnedArchiveCombinedFail(stage string,err error,observation *typedIROwnedV11CutRefusal){
 r:=typedIROwnedArchiveCombinedRefusal{"go2rust-archived-owned-combined-refusal/v1",stage,err.Error(),"refused_no_runnable_or_library_output",observation}
 raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-combined",err.Error())}
 fail("typed-ir-owned-combined",string(raw))
}

func runTypedIROwnedArchiveCombined(src,selector,out string,input *typedIROwnedArchiveCombinedInputs)int{
 if input==nil||input.spec==nil{fail("typed-ir-owned-combined","missing explicit combined archive source input")}
 owned,err:=prepareTypedIROwnedV7Input(src,input.registrationPath)
 if err!=nil{typedIROwnedArchiveCombinedFail("source_acquisition",err,nil)}
 if owned==nil{typedIROwnedArchiveCombinedFail("source_acquisition",fmt.Errorf("missing exact retained original startup supplement"),nil)}
 owned.archiveCombined=input
 if err:=input.recheckOwned(owned);err!=nil{typedIROwnedArchiveCombinedFail("input_custody",err,nil)}
 p,err:=loadTypedIRWithOwnedV7Intent(src,selector,"omit","","","",false,nil,"","",true,owned)
 if err!=nil{typedIROwnedArchiveCombinedFail("source_acquisition",err,nil)}
 if p==nil||p.ownedV7!=owned||owned.program!=nil||p.Entry!=0||p.archiveSource==nil||p.IntBits!=64||p.StockProfile==nil{
  typedIROwnedArchiveCombinedFail("source_acquisition",fmt.Errorf("different actual preintern combined archive source registry"),nil)
 }
 fresh,err:=p.archiveSource.output(out);if err!=nil{typedIROwnedArchiveCombinedFail("fresh_output",err,nil)}
 if _,err:=typedIRSelectedSourceOutput(p.Compiler.root,fresh);err!=nil{typedIROwnedArchiveCombinedFail("fresh_output",err,nil)}
 refused:=owned.observeArchiveSourceCut(p,true)
 observed,ok:=refused.(*typedIROwnedV11CutRefusal)
 if !ok||observed==nil{if refused==nil{refused=fmt.Errorf("missing actual combined source observation")};typedIROwnedArchiveCombinedFail("source_observation",refused,nil)}
 if err:=input.recheckOwned(owned);err!=nil{typedIROwnedArchiveCombinedFail("final_input_custody",err,observed)}
 if err:=typedIROwnedV11RecheckSourceOnly(owned,p);err!=nil{typedIROwnedArchiveCombinedFail("final_source_custody",err,observed)}
 if len(p.Compiler.files)!=0||p.Entry!=0{typedIROwnedArchiveCombinedFail("final_no_output_custody",fmt.Errorf("combined candidate must not generate or publish executable output"),observed)}
 // The explicit successor is currently a nonemitting candidate proof
 // only. Even a complete shared graph and valid source/IR operation
 // binding is not final original startup/effect/observer authority.
 typedIROwnedArchiveCombinedFail("combined_graph_source_ir_candidate",fmt.Errorf("all original startup/effect/observer dispositions and final runnable provider/emitter remain unresolved"),observed)
 return 2
}
