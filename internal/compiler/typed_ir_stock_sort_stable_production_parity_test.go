package compiler

import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Ordinary stable interface parity: only the two direct checked Sort sites
// in the existing measured callback fixture change to Stable. The exact
// native trace includes receiver mutations, stable equal-key order, and
// every Len/Less/Swap call. Source ownership is checked before runtime.
func TestTypedIRStockSortStableOrdinaryCLIParity(t *testing.T) {
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const sourceHash="5d6c5eae5c0df542a6b6f73af779c02a6d952add13bd4c1e0b8f64629881a9ee"
 const moduleHash="f7ad8c31437dd5be702edb00ddad1295d2e22f47b22b1e71a74ed1523fed2806"
 evidence,err:=os.ReadFile(filepath.Join("..","..","testdata","typed_ir","ordinary_sort_stable_interface","actual-evidence.json"))
 if err!=nil||fmt.Sprintf("%x",sha256.Sum256(evidence))!="bc040efae2bd184120f7530b211b44702673b35c495a8a432d983a5a10a4d39a"{t.Fatal("different measured Stable evidence",err)}
 var oracle struct{NativeStderr string `json:"nativeStderr"`}
 if json.Unmarshal(evidence,&oracle)!=nil{t.Fatal("different Stable trace evidence")}
 stderr:=oracle.NativeStderr
 if len(stderr)!=32097||strings.Count(stderr,"\n")!=4095||fmt.Sprintf("%x",sha256.Sum256([]byte(stderr)))!="44553d467b254501592dc411de20c1c27821926677db1e6b1b333d8bda68506e"{t.Fatal("different measured native Stable trace")}
 fixture:=func(t *testing.T)typedIRNumericParityLinkedFixture{
  root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical Stable fixture",root,err)}
  if strings.Count(typedIRStockSortInterfaceParityProgram,"sort.Sort(")!=2{t.Fatal("different existing direct interface fixture")}
  source:=[]byte(strings.ReplaceAll(typedIRStockSortInterfaceParityProgram,"sort.Sort(","sort.Stable("))
  mod:=[]byte("module example.invalid/ordinary-stock-stable-interface\n\ngo 1.26.3\n")
  if fmt.Sprintf("%x",sha256.Sum256(source))!=sourceHash||fmt.Sprintf("%x",sha256.Sum256(mod))!=moduleHash{t.Fatal("different measured Stable fixture")}
  inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"main.go"):source}
  for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
  counterpart:="src/go/main.rs";status:=0
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
   data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
   var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
   if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{t.Fatal("different Stable source manifest",err)}
   row:=m.Files[0]
   if row.Go!="main.go"||row.Rust!=counterpart||row.Package!="example.invalid/ordinary-stock-stable-interface"||row.Role!="production"||row.SHA256!=sourceHash{t.Fatal("different Stable source counterpart",row)}
   info,err:=os.Lstat(filepath.Join(generated,counterpart));if err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing Stable source counterpart",err)}
   raw,err:=os.ReadFile(filepath.Join(generated,counterpart));if err!=nil||strings.Count(string(raw),"go_sort_stable_interface::stable_interface")!=2{t.Fatal("different exact Stable owner marker census",err)}
   asset,err:=os.ReadFile(filepath.Join(generated,"src/go_sort_stable_interface.rs"));if err!=nil||fmt.Sprintf("%x",sha256.Sum256(asset))!="36d9717fffbcab6c29ee576ca632f8bacf16b4e5f7ba0d4fb3fbf3a592804fa6"{t.Fatal("different selected Stable algorithm asset",err)}
   if _,err=os.Lstat(filepath.Join(generated,"src/go_sort_interface.rs"));!os.IsNotExist(err){t.Fatal("unexpected ordinary Sort asset in Stable-only source",err)}
  }}
 }
 rows:=strings.Count(stderr,"\n")
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&stderr,true,fixture)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&stderr,fixture)})
}
