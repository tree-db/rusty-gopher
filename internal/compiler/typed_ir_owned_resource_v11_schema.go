package compiler

// First explicit archived source resource-cut manifest. The source
// author and prebind stage authenticate checked original declarations,
// exact hand assets, and ABI shape; no arbitrary provider, source
// omission, callback, startup or hand-module execution follows.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "go/token"
 "io"
)

const typedIROwnedV11Schema="go2rust-manual-adapters/v11"
const typedIROwnedV11SourcePolicy="ordinary-archived-owned-cut-v1"

type typedIROwnedV11HandAsset struct{
 RustFile string `json:"rust_file"`
 RustSHA256 string `json:"rust_sha256"`
 Module string `json:"module"`
}
type typedIROwnedV11CargoInput struct{
 ManifestFile string `json:"manifest_file"`
 ManifestSHA256 string `json:"manifest_sha256"`
 LockFile string `json:"lock_file"`
 LockSHA256 string `json:"lock_sha256"`
}
type typedIROwnedV11ByteInput struct{
 Parameter int `json:"parameter"`
 Mode string `json:"mode"`
 Maximum int `json:"maximum"`
}
type typedIROwnedV11AdapterSpec struct{
 Owner string `json:"owner"`
 ID string `json:"id"`
 Function string `json:"function"`
 Mode string `json:"mode"`
 Hand string `json:"hand"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 DeclarationSHA256 string `json:"declaration_sha256"`
 BodySHA256 string `json:"body_sha256"`
 ABISHA256 string `json:"abi_sha256"`
 ProjectedFields []typedIROwnedProjectionFieldSpec `json:"projected_fields,omitempty"`
 ByteInputs []typedIROwnedV11ByteInput `json:"byte_inputs,omitempty"`
 ResultPolicy string `json:"result_policy"`
}
type typedIROwnedV11Manifest struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 Resource typedIROwnedV7ResourceSpec `json:"resource"`
 Child typedIROwnedV10ChildSpec `json:"child"`
 HandAssets []typedIROwnedV11HandAsset `json:"hand_assets"`
 Cargo typedIROwnedV11CargoInput `json:"cargo"`
 Adapters []typedIROwnedV11AdapterSpec `json:"adapters"`
 ErrorRoots []typedIROwnedV7RootSpec `json:"error_roots"`
}

func typedIROwnedV11Decode(raw []byte)(typedIROwnedV11Manifest,error){
 var m typedIROwnedV11Manifest
 fail:=func()(typedIROwnedV11Manifest,error){return typedIROwnedV11Manifest{},fmt.Errorf("invalid explicit archived owned source cut manifest")}
 d:=json.NewDecoder(bytes.NewReader(raw))
 if err:=typedIRManualJSONValue(d);err!=nil{return m,err}
 if _,err:=d.Token();err!=io.EOF{return fail()}
 fields,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","resource","child","hand_assets","cargo","adapters","error_roots")
 if err!=nil{return m,err}
 if _,err=typedIRDependencyCapsuleKeys(fields["resource"],"package","type","go_file","go_sha256","type_sha256","rust_file","rust_sha256","state");err!=nil{return m,err}
 if _,err=typedIRDependencyCapsuleKeys(fields["child"],"package","type","go_file","go_sha256","type_sha256","state");err!=nil{return m,err}
 if _,err=typedIRDependencyCapsuleKeys(fields["cargo"],"manifest_file","manifest_sha256","lock_file","lock_sha256");err!=nil{return m,err}
 if err=typedIRDependencyCapsuleArray(fields["hand_assets"],"rust_file","rust_sha256","module");err!=nil{return m,err}
 if err=typedIRDependencyCapsuleArray(fields["error_roots"],"variable","go_file","go_sha256","declaration_sha256","rhs_sha256");err!=nil{return m,err}
 var rows []json.RawMessage
 if err=json.Unmarshal(fields["adapters"],&rows);err!=nil||rows==nil{return fail()}
 for _,raw:=range rows{
  var shape map[string]json.RawMessage
  if err=json.Unmarshal(raw,&shape);err!=nil||shape==nil{return fail()}
  keys:=[]string{"owner","id","function","mode","hand","go_file","go_sha256","declaration_sha256","body_sha256","abi_sha256","result_policy"}
  var mode string;if err=json.Unmarshal(shape["mode"],&mode);err!=nil{return m,err}
  switch mode{
  case "construct_owned_projected":keys=append(keys,"projected_fields")
  case "read_owned_observed","read_scalar_error","derive_interface":keys=append(keys,"byte_inputs")
  case "operate_void":
   if _,ok:=shape["byte_inputs"];ok{keys=append(keys,"byte_inputs")}
  }
  if _,err=typedIRDependencyCapsuleKeys(raw,keys...);err!=nil{return m,err}
  if x,ok:=shape["projected_fields"];ok{if err=typedIRDependencyCapsuleArray(x,"name","mode");err!=nil{return m,err}}
  if x,ok:=shape["byte_inputs"];ok{
   var inputs []json.RawMessage
   if err=json.Unmarshal(x,&inputs);err!=nil||inputs==nil{return fail()}
   for _,input:=range inputs{
    keys,e:=typedIRDependencyCapsuleKeys(input,"parameter","mode","maximum");if e!=nil{return m,e}
    for _,k:=range []string{"parameter","maximum"}{var value *int;if e=json.Unmarshal(keys[k],&value);e!=nil||value==nil{return fail()}}
   }
  }
 }
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err=d.Decode(&m);err!=nil{return m,err}
 if m.Schema!=typedIROwnedV11Schema||m.SourcePolicy!=typedIROwnedV11SourcePolicy{return fail()}
 validNominal:=func(pkg,n,file,sha,decl,state string)bool{
  return typedIRExternalPackagePath(pkg)&&token.IsIdentifier(n)&&n!="_"&&typedIRManualRelative(file,".go")&&
  typedIRManualCanonicalDigest(sha)&&typedIRManualCanonicalDigest(decl)&&typedIROwnedLifecycleRustIdent(state)
 }
 r,ch:=m.Resource,m.Child
 if !validNominal(r.Package,r.Type,r.GoFile,r.GoSHA256,r.TypeSHA256,r.State)||
 !validNominal(ch.Package,ch.Type,ch.GoFile,ch.GoSHA256,ch.TypeSHA256,ch.State)||r.Package==ch.Package&&r.Type==ch.Type||r.State==ch.State||
 !typedIRManualRelative(r.RustFile,".rs")||!typedIRManualCanonicalDigest(r.RustSHA256){return fail()}
 files,modules:=map[string]bool{},map[string]bool{}
 mainHand:=false
 for _,x:=range m.HandAssets{
  if !typedIRManualRelative(x.RustFile,".rs")||!typedIRManualCanonicalDigest(x.RustSHA256)||!typedIROwnedLifecycleRustIdent(x.Module)||files[x.RustFile]||modules[x.Module]{return fail()}
  files[x.RustFile]=true;modules[x.Module]=true
  if x.Module=="hand_operations"{if x.RustFile!=r.RustFile||x.RustSHA256!=r.RustSHA256{return fail()};mainHand=true}
 }
 if !mainHand{return fail()}
 cargo:=m.Cargo
 if !typedIRProjectRelative(cargo.ManifestFile)||!typedIRProjectRelative(cargo.LockFile)||cargo.ManifestFile==cargo.LockFile||
 !typedIRManualCanonicalDigest(cargo.ManifestSHA256)||!typedIRManualCanonicalDigest(cargo.LockSHA256){return fail()}
 ids,hands:=map[string]bool{},map[string]bool{}
 counts:=map[string]int{}
 for _,a:=range m.Adapters{
  if a.ID==""||ids[a.ID]||!token.IsIdentifier(a.Function)||a.Function=="_"||a.Function=="main"||a.Function=="init"||
  !typedIRManualRelative(a.GoFile,".go")||!typedIRManualCanonicalDigest(a.GoSHA256)||!typedIRManualCanonicalDigest(a.DeclarationSHA256)||
  !typedIRManualCanonicalDigest(a.BodySHA256)||!typedIRManualCanonicalDigest(a.ABISHA256){return fail()}
  switch a.Owner{
  case "parent":
   switch a.Mode{case "construct_owned_projected","read_owned_observed","read_scalar_error","derive_interface","retire_idempotent_checked":default:return fail()}
  case "child":
   switch a.Mode{case "observe_scalar","operate_void","generated_method","observe_error","retire_checked","read_view_single":default:return fail()}
  default:return fail()
  }
  switch a.Mode{
  case "construct_owned_projected":if a.ResultPolicy!="owned_pointer"||len(a.ProjectedFields)==0{return fail()}
  case "read_owned_observed":if a.ResultPolicy!="observer_owned_bytes"||len(a.ByteInputs)!=1{return fail()}
  case "read_scalar_error":if a.ResultPolicy!="scalar_error"||len(a.ByteInputs)!=1{return fail()}
  case "derive_interface":if a.ResultPolicy!="selected_concrete_with_runtime_guard"||len(a.ByteInputs)!=2{return fail()}
  case "retire_idempotent_checked","retire_checked","observe_error":if a.ResultPolicy!="source_error_roots"{return fail()}
  case "observe_scalar":if a.ResultPolicy!="scalar"{return fail()}
  case "operate_void":if a.ResultPolicy!="void"{return fail()}
  case "read_view_single":if a.ResultPolicy!="transient_readonly_observer"{return fail()}
  case "generated_method":if a.ResultPolicy!="original_generated_delegate"&&a.ResultPolicy!="original_generated_owned_copy"{return fail()}
  }
  if a.Mode=="generated_method"{if a.Hand!=""{return fail()}}else{
   if hands[a.Hand]||!typedIRManualLocalResourceRole(a.Hand)||!typedIROwnedLifecycleRustIdent(a.Hand){return fail()};hands[a.Hand]=true
  }
  bp:=map[int]bool{}
  for _,b:=range a.ByteInputs{
   if b.Parameter<0||b.Maximum<=0||b.Maximum>64*1024*1024||bp[b.Parameter]||
    (b.Mode!="synchronous_readonly"&&b.Mode!="retained_fresh_bound"){return fail()}
   if (a.Mode=="derive_interface")!=(b.Mode=="retained_fresh_bound"){return fail()}
   bp[b.Parameter]=true
  }
  if a.Mode!="construct_owned_projected"&&a.ProjectedFields!=nil{return fail()}
  fields:=map[string]bool{}
  for _,f:=range a.ProjectedFields{
   if !token.IsIdentifier(f.Name)||f.Name=="_"||fields[f.Name]{return fail()};fields[f.Name]=true
   switch f.Mode{case "raw_string_bytes","value_scalar","zero_nil_slice","zero_false":default:return fail()}
  }
  ids[a.ID]=true;counts[a.Owner+":"+a.Mode]++
 }
 if counts["parent:construct_owned_projected"]!=1||counts["parent:derive_interface"]==0||counts["parent:retire_idempotent_checked"]!=1||
 counts["parent:read_owned_observed"]==0||counts["parent:read_scalar_error"]==0||counts["child:generated_method"]==0||counts["child:retire_checked"]!=1{return fail()}
 roots:=map[string]bool{}
 for _,root:=range m.ErrorRoots{
  if !token.IsIdentifier(root.Variable)||!typedIROwnedLifecycleRustIdent(root.Variable)||roots[root.Variable]||
   !typedIRManualRelative(root.GoFile,".go")||!typedIRManualCanonicalDigest(root.GoSHA256)||
   !typedIRManualCanonicalDigest(root.DeclarationSHA256)||!typedIRManualCanonicalDigest(root.RHSSHA256){return fail()}
  roots[root.Variable]=true
 }
 if len(roots)==0{return fail()}
 return m,nil
}
