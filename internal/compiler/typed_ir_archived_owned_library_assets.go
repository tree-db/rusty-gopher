package compiler

// Exact user-owned hand assets for the separate compile-only library.
// Assets never acquire generated ownership by being copied into fresh
// output. This routine neither writes output nor invokes Cargo.
import(
 "bytes"
 "fmt"
 "path/filepath"
 "sort"
)

type typedIROwnedArchiveLibraryHandAsset struct{
 Input string `json:"input"`
 Module string `json:"module"`
 Output string `json:"output"`
 SHA256 string `json:"sha256"`
 Bytes int `json:"bytes"`
 raw []byte
 physical string
}
type typedIROwnedArchiveLibraryAssetPlan struct{
 input *typedIROwnedArchiveLibraryInputs
 Rows []typedIROwnedArchiveLibraryHandAsset `json:"hand_assets"`
 CargoManifestSHA256 string `json:"cargo_manifest_sha256"`
 CargoLockSHA256 string `json:"cargo_lock_sha256"`
}
func typedIROwnedArchiveLibraryCaptureAssets(input *typedIROwnedArchiveLibraryInputs)(*typedIROwnedArchiveLibraryAssetPlan,error){
 fail:=func(reason string)(*typedIROwnedArchiveLibraryAssetPlan,error){return nil,fmt.Errorf("unproved explicit archived compile-only hand assets: %s",reason)}
 if input==nil||input.spec==nil||len(input.source.HandAssets)==0{return fail("actual checked library input")}
 if err:=input.recheck();err!=nil{return nil,err}
 plan:=&typedIROwnedArchiveLibraryAssetPlan{input:input,Rows:[]typedIROwnedArchiveLibraryHandAsset{},CargoManifestSHA256:typedIRManualDigest(input.cargo),CargoLockSHA256:typedIRManualDigest(input.lock)}
 modules:=map[string]bool{};paths:=map[string]bool{}
 // Fixed compiler modules are reserved. Generated package names and
 // any additional actual runtime modules are checked against the final
 // output roster in checkOutputs before writing any file.
 for _,name:=range []string{"main","lib","go","generated_resource","typed_ir_runtime","go_memory","go_map","go_callable","go_interface","go_interface_std","go_fmt_scalar","go_string_range","typed_ir_goexit","go_exit","go_memory_types","go_testing","go_test_report","go_channel","go_native_local_resource","go_native_readonly_snapshot","go_native_owned_resource_lifecycle","go_native_visible_byte_input","go_native_derived_copy"}{modules[name]=true}
 for _,asset:=range input.source.HandAssets{
  if asset.Module==""||!typedIROwnedLifecycleRustIdent(asset.Module)||modules[asset.Module]||paths[asset.RustFile]||!typedIRManualRelative(asset.RustFile,".rs"){return fail("canonical distinct nonreserved module/path")}
  if len(asset.Module)>=7&&asset.Module[:7]=="ir_pkg_"{return fail("compiler package module namespace")}
  physical,raw,err:=typedIRManualRustBytes(input.root,asset.RustFile);if err!=nil{return nil,err}
  if physical==""||len(raw)==0||typedIRManualDigest(raw)!=asset.RustSHA256{return fail("actual exact physical hand bytes")}
  modules[asset.Module]=true;paths[asset.RustFile]=true
  plan.Rows=append(plan.Rows,typedIROwnedArchiveLibraryHandAsset{Input:asset.RustFile,Module:asset.Module,Output:"src/"+asset.Module+".rs",SHA256:asset.RustSHA256,Bytes:len(raw),raw:append([]byte(nil),raw...),physical:physical})
 }
 sort.Slice(plan.Rows,func(i,j int)bool{return plan.Rows[i].Output<plan.Rows[j].Output})
 return plan,nil
}
func (a *typedIROwnedArchiveLibraryAssetPlan) checkOutputs(out map[string][]byte)error{
 if a==nil||a.input==nil||out==nil||len(a.Rows)!=len(a.input.source.HandAssets){return fmt.Errorf("missing exact compile-only asset plan")}
 if err:=a.input.recheck();err!=nil{return err}
 if _,ok:=out["Cargo.toml"];ok{return fmt.Errorf("compile-only user Cargo manifest collided with generated output")}
 if _,ok:=out["Cargo.lock"];ok{return fmt.Errorf("compile-only original lock collided with generated output")}
 if _,ok:=out["src/main.rs"];ok{return fmt.Errorf("compile-only library contains a binary target")}
 for _,row:=range a.Rows{
  if row.Output!="src/"+row.Module+".rs"||!typedIRProjectRelative(row.Output)||filepath.Ext(row.Output)!=".rs"{return fmt.Errorf("different actual hand asset output path")}
  if _,ok:=out[row.Output];ok{return fmt.Errorf("compile-only hand asset collided with generated output")}
  physical,raw,err:=typedIRManualRustBytes(a.input.root,row.Input)
  if err!=nil||physical!=row.physical||len(raw)!=row.Bytes||typedIRManualDigest(raw)!=row.SHA256||!bytes.Equal(raw,row.raw){return fmt.Errorf("changed exact compile-only handwritten input")}
 }
 if typedIRManualDigest(a.input.cargo)!=a.CargoManifestSHA256||typedIRManualDigest(a.input.lock)!=a.CargoLockSHA256{return fmt.Errorf("changed exact compile-only Cargo transaction")}
 return nil
}
