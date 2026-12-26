package compiler

// Explicit compile-only archived owned library request. This schema is
// separate from executable/maintenance profiles and the existing source
// observation wrappers. It authorizes neither execution nor omission
// of original startup effects. All selected startup roots remain an
// explicit unresolved ledger, no binary target or public entrypoint.
import(
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "strings"
)

const typedIROwnedArchiveLibrarySchema="go2rust-archived-owned-library/v1"
const typedIROwnedArchiveLibraryPolicy="compile-only-private-entry-no-startup-authority/v1"

type typedIROwnedArchiveLibraryOperation struct{
 Declaration string `json:"declaration"`
 ABISHA256 string `json:"checked_source_abi_sha256"`
 Hand string `json:"hand"`
 StateAccess string `json:"state_access"`
}
type typedIROwnedArchiveLibrarySpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 ResourceManifestFile string `json:"resource_manifest_file"`
 ResourceManifestSHA256 string `json:"resource_manifest_sha256"`
 CargoLibraryFile string `json:"cargo_library_manifest_file"`
 CargoLibrarySHA256 string `json:"cargo_library_manifest_sha256"`
 NilCopyMaximum int64 `json:"nil_copy_maximum"`
 Operations []typedIROwnedArchiveLibraryOperation `json:"operations"`
}

func typedIROwnedArchiveLibraryDecode(raw []byte)(*typedIROwnedArchiveLibrarySpec,error){
 fail:=func()(*typedIROwnedArchiveLibrarySpec,error){return nil,fmt.Errorf("invalid explicit archived owned compile-only library request")}
 d:=json.NewDecoder(bytes.NewReader(raw));if err:=typedIRManualJSONValue(d);err!=nil{return nil,err}
 if _,err:=d.Token();err!=io.EOF{return fail()}
 top,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","resource_manifest_file","resource_manifest_sha256","cargo_library_manifest_file","cargo_library_manifest_sha256","nil_copy_maximum","operations")
 if err!=nil{return nil,err}
 var maximum *int64
 if err:=json.Unmarshal(top["nil_copy_maximum"],&maximum);err!=nil||maximum==nil||*maximum<=0||*maximum>64*1024*1024{return fail()}
 var entries []json.RawMessage
 if err:=json.Unmarshal(top["operations"],&entries);err!=nil||len(entries)==0||len(entries)>256{return fail()}
 for _,entry:=range entries{
  if _,err:=typedIRDependencyCapsuleKeys(entry,"declaration","checked_source_abi_sha256","hand","state_access");err!=nil{return nil,err}
 }
 var out typedIROwnedArchiveLibrarySpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if err:=d.Decode(&out);err!=nil{return nil,err}
 if out.Schema!=typedIROwnedArchiveLibrarySchema||out.SourcePolicy!=typedIROwnedArchiveLibraryPolicy||!typedIRManualRelative(out.ResourceManifestFile,".json")||
 filepath.Base(out.ResourceManifestFile)!=out.ResourceManifestFile||!typedIRManualCanonicalDigest(out.ResourceManifestSHA256)||
 !typedIRProjectRelative(out.CargoLibraryFile)||filepath.Base(out.CargoLibraryFile)!=out.CargoLibraryFile||!strings.HasSuffix(out.CargoLibraryFile,".toml")||
 !typedIRManualCanonicalDigest(out.CargoLibrarySHA256)||out.NilCopyMaximum!=*maximum{return fail()}
 seen:=map[string]bool{};hands:=map[string]bool{}
 for _,op:=range out.Operations{
  if op.Declaration==""||seen[op.Declaration]||!typedIRManualCanonicalDigest(op.ABISHA256)||hands[op.Hand]||!typedIROwnedLifecycleRustIdent(op.Hand)||!typedIRManualLocalResourceRole(op.Hand){return fail()}
  switch op.StateAccess{
  case "construct_owner","owner_read","owner_read_derive","owner_retire","parent_read_child_read","parent_read_child_write","child_retire":
  default:return fail()
  }
  seen[op.Declaration]=true;hands[op.Hand]=true
 }
 return &out,nil
}

func typedIROwnedArchiveLibraryReadFile(root,relative,sha string)([]byte,string,error){
 if err:=typedIROwnedV11PhysicalInput(root,relative,sha);err!=nil{return nil,"",err}
 physical:=filepath.Join(root,filepath.FromSlash(relative))
 raw,err:=os.ReadFile(physical);if err!=nil{return nil,"",err}
 if typedIRManualDigest(raw)!=sha{return nil,"",fmt.Errorf("changed explicit archived compile-only input")}
 return raw,physical,nil
}

// Compare exact bytes to a narrowly supported source Cargo shape. The
// caller supplies both manifests. We neither rewrite dependency specs
// nor infer a Cargo dependency/provider. A new library has no binary
// target; the original lock is copied exactly. Absolute paths or extra
// target tables are not synthesized or silently accepted.
func typedIROwnedArchiveLibraryCargoFor(original,library []byte)error{
 fail:=func()error{return fmt.Errorf("unproved exact compile-only Cargo target transformation")}
 s:=string(original)
 if strings.Count(s,"\n[[bin]]\n")!=1||strings.Count(s,"\nautobins = false\n")!=1||strings.Contains(s,"[lib]")||
 strings.Contains(s,"autoexamples")||strings.Contains(s,"autotests")||strings.Contains(s,"autobenches"){return fail()}
 i:=strings.Index(s,"\n[[bin]]\n");prefix,tail:=s[:i+1],s[i+1:]
 lines:=strings.Split(tail,"\n")
 if len(lines)!=4||lines[0]!="[[bin]]"||!strings.HasPrefix(lines[1],"name = \"")||!strings.HasSuffix(lines[1],"\"")||
 lines[2]!="path = \"src/main.rs\""||lines[3]!=""{return fail()}
 target:=strings.TrimSuffix(strings.TrimPrefix(lines[1],"name = \""),"\"")
 if target==""{return fail()};for _,r:=range target{if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_'){return fail()}}
 // The generated library has no binary target; the prior autobins=false
 // remains exact. Fresh output contains only inventoried compiler-owned
 // files and exact hand modules; the host builds --lib only.
 want:=prefix+"[lib]\npath = \"src/lib.rs\"\n"
 if !bytes.Equal(library,[]byte(want)){return fail()}
 // This initial simple prior Cargo profile has a closed lexical
 // subset, not a blacklist of TOML spellings. Equivalent quoted,
 // dotted, indented, alternate table or multiline syntax is refused
 // rather than interpreted: no hidden package.build or extra target.
 if !typedIROwnedArchiveLibraryCargoPrefix(prefix){return fail()}
 return nil
}

// Only the exact initial simple package/dependencies table grammar is
// admitted. This is deliberately not a general TOML parser. Original
// bytes are never normalized or rewritten except the exact target
// suffix checked above; unsupported TOML shapes refuse.
func typedIROwnedArchiveLibraryCargoPrefix(prefix string)bool{
 lines:=strings.Split(prefix,"\n")
 if len(lines)<2||lines[0]!="[package]"||lines[len(lines)-1]!=""{return false}
 bare:=func(s string)bool{
  if s==""{return false};for _,r:=range s{if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_'){return false}};return true
 }
 quoted:=func(s string)bool{
  if len(s)<3||s[0]!='"'||s[len(s)-1]!='"'{return false}
  for _,r:=range s[1:len(s)-1]{if r<0x20||r>0x7e||r=='"'||r=='\\'{return false}}
  return true
 }
 dependency:=func(s string)bool{
  if quoted(s){return true}
  if !strings.HasPrefix(s,"{ ")||!strings.HasSuffix(s," }"){return false}
  body:=s[2:len(s)-2];seen:=map[string]bool{}
  for _,item:=range strings.Split(body,", "){
   fields:=strings.SplitN(item," = ",2);if len(fields)!=2||seen[fields[0]]{return false}
   seen[fields[0]]=true
   switch fields[0]{
   case "package","path","version":if !quoted(fields[1])||strings.Contains(fields[1],","){return false}
   case "default-features":if fields[1]!="false"&&fields[1]!="true"{return false}
   default:return false
   }
  }
  return seen["path"]||seen["version"]
 }
 seenPackage,seenDependency:=map[string]bool{},map[string]bool{}
 dependencies:=false
 for _,line:=range lines[1:len(lines)-1]{
  if line==""{continue}
  if line=="[dependencies]"{
   if dependencies||!seenPackage["name"]||!seenPackage["version"]||!seenPackage["edition"]||!seenPackage["autobins"]{return false}
   dependencies=true;continue
  }
  if strings.TrimSpace(line)!=line{return false}
  fields:=strings.SplitN(line," = ",2)
  if len(fields)!=2||!bare(fields[0]){return false}
  key,value:=fields[0],fields[1]
  if dependencies{
   if key=="build"||seenDependency[key]||!dependency(value){return false}
   seenDependency[key]=true;continue
  }
  if seenPackage[key]{return false};seenPackage[key]=true
  switch key{
  case "name","version","edition":if !quoted(value){return false}
  case "autobins","publish":if value!="false"{return false}
  default:return false
  }
 }
 return dependencies
}

func typedIROwnedArchiveLibraryOperationMode(spec typedIROwnedV11AdapterSpec,mode string)bool{
 switch spec.Mode{
 case "construct_owned_projected":return spec.Owner=="parent"&&mode=="construct_owner"
 case "read_owned_observed","read_scalar_error":return spec.Owner=="parent"&&mode=="owner_read"
 case "derive_interface":return spec.Owner=="parent"&&mode=="owner_read_derive"
 case "retire_idempotent_checked":return spec.Owner=="parent"&&mode=="owner_retire"
 case "observe_scalar","observe_error":return spec.Owner=="child"&&mode=="parent_read_child_read"
 case "read_view_single":return spec.Owner=="child"&&(mode=="parent_read_child_read"||mode=="parent_read_child_write")
 case "operate_void":return spec.Owner=="child"&&mode=="parent_read_child_write"
 case "retire_checked":return spec.Owner=="child"&&mode=="child_retire"
 default:return false
 }
}

type typedIROwnedArchiveLibraryInputs struct{
 spec *typedIROwnedArchiveLibrarySpec
 raw []byte
 path string
 root string
 sourceManifest []byte
 sourcePath string
 source typedIROwnedV11Manifest
 cargo []byte
 cargoPath string
 lock []byte
 byID map[string]typedIROwnedArchiveLibraryOperation
}

func typedIROwnedArchiveLibraryCapture(root,path string,raw []byte)(*typedIROwnedArchiveLibraryInputs,error){
 fail:=func(reason string)(*typedIROwnedArchiveLibraryInputs,error){return nil,fmt.Errorf("unproved explicit archived compile-only inputs: %s",reason)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("physical current library request")}
 physical,err:=filepath.EvalSymlinks(path)
 if err!=nil||physical!=path{return fail("canonical physical library request")}
 stat,err:=os.Lstat(path);if err!=nil||!stat.Mode().IsRegular(){return fail("regular physical library request")}
 current,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(current,raw){return fail("exact stored library request bytes")}
 spec,err:=typedIROwnedArchiveLibraryDecode(raw);if err!=nil{return nil,err}
 sourceBytes,sourcePath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.ResourceManifestFile,spec.ResourceManifestSHA256);if err!=nil{return nil,err}
 source,err:=typedIROwnedV11Decode(sourceBytes);if err!=nil{return nil,err}
 if err:=typedIROwnedV11CheckAssets(root,source);err!=nil{return nil,err}
 cargo,cargoPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.CargoLibraryFile,spec.CargoLibrarySHA256);if err!=nil{return nil,err}
 original,originalPath,err:=typedIROwnedArchiveLibraryReadFile(root,source.Cargo.ManifestFile,source.Cargo.ManifestSHA256);if err!=nil{return nil,err}
 lock,lockPath,err:=typedIROwnedArchiveLibraryReadFile(root,source.Cargo.LockFile,source.Cargo.LockSHA256);if err!=nil{return nil,err}
 seenPaths:=map[string]bool{}
 for _,x:=range []string{path,sourcePath,cargoPath,originalPath,lockPath}{if seenPaths[x]{return fail("distinct explicit manifest/Cargo input paths")};seenPaths[x]=true}
 if err:=typedIROwnedArchiveLibraryCargoFor(original,cargo);err!=nil{return nil,err}
 rows:=map[string]typedIROwnedArchiveLibraryOperation{}
 for _,row:=range spec.Operations{rows[row.Declaration]=row}
 expected:=0
 for _,op:=range source.Adapters{
  if op.Mode=="generated_method"{if _,exists:=rows[op.ID];exists{return fail("original generated declaration cannot become hand-owned")};continue}
  expected++
  row,ok:=rows[op.ID]
  if !ok||row.ABISHA256!=op.ABISHA256||row.Hand!=op.Hand||!typedIROwnedArchiveLibraryOperationMode(op,row.StateAccess){return fail("complete explicit original hand operation and state-access ABI")}
 }
 if expected==0||expected!=len(rows){return fail("exact complete original hand operation roster")}
 return &typedIROwnedArchiveLibraryInputs{spec:spec,raw:append([]byte(nil),raw...),path:path,root:root,sourceManifest:sourceBytes,sourcePath:sourcePath,source:source,cargo:cargo,cargoPath:cargoPath,lock:lock,byID:rows},nil
}
func (p *typedIROwnedArchiveLibraryInputs) recheck()error{
 if p==nil{return fmt.Errorf("missing archived compile-only input snapshot")}
 current,err:=os.ReadFile(p.path);if err!=nil||!bytes.Equal(current,p.raw){return fmt.Errorf("changed explicit archived compile-only request")}
 now,err:=typedIROwnedArchiveLibraryCapture(p.root,p.path,current)
 if err!=nil{return err}
 if !reflect.DeepEqual(now,p){return fmt.Errorf("changed archived compile-only input transaction")}
 return nil
}
