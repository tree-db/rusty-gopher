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

// Exact ordinary valid unary bytes.TrimSpace subview input, checked before
// linked execution. Retains the observed eight-row native alias/nil oracle.
func TestTypedIRStockBytesTrimSpaceOrdinarySourceFirst(t *testing.T) {
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 root:=filepath.Join("..","..","testdata","typed_ir","ordinary_bytes_trimspace")
 pins:=map[string]struct{n int;hash string}{
 "go.mod.txt":{66,"38aa806548796567c50bab80e8f7692c11b29231e9d875c4f65f530c671226e7"},
 "main.go.txt":{917,"a739c834f31f1039d0768c21e73ec558f156c5172a79bf4938b97aaa38277cd1"},
 "expected.stderr":{243,"1516ec7d38dd616c36a0aadccd7e975722f4e0e5e0fe17bbaba831d51369ce6e"},
 "native.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
 "native.stdout":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
 "receipt.json":{13875,"d591cf06d03b5af470d52a58f4bb2c87e7066084671bda6ff68a68c2c23caa26"},
 "actual-evidence.json":{10021,"f8abc23ef5cf8b8674fe4ba329ed861056790b5968e0200d5ad95e28f89b20e7"},
 }
 read:=func(t *testing.T,name string)[]byte{
  t.Helper()
  pin,ok:=pins[name];if !ok{t.Fatal("unknown exact fixture member",name)}
  path:=filepath.Join(root,name)
  info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular()||info.Size()!=int64(pin.n){t.Fatal("different fixture member",name,err)}
  b,err:=os.ReadFile(path);if err!=nil||len(b)!=pin.n||fmt.Sprintf("%x",sha256.Sum256(b))!=pin.hash{t.Fatal("different fixture bytes",name,err)}
  return b
 }
 for _,name:=range []string{"actual-evidence.json","receipt.json","native.status","native.stdout"}{_ = read(t,name)}
 stderr:=string(read(t,"expected.stderr"));if strings.Count(stderr,"\n")!=8||!strings.HasSuffix(stderr,"\n"){t.Fatal("different eight native rows")}
 fixture:=func(t *testing.T)typedIRNumericParityLinkedFixture{
  temp,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(temp){t.Fatal("noncanonical fixture",temp,err)}
  mod,source:=read(t,"go.mod.txt"),read(t,"main.go.txt")
  inputs:=map[string][]byte{filepath.Join(temp,"go.mod"):mod,filepath.Join(temp,"main.go"):source}
  for name,b:=range inputs{if err:=os.WriteFile(name,b,0600);err!=nil{t.Fatal(err)}}
  status:=0;counterpart:="src/go/main.rs"
  return typedIRNumericParityLinkedFixture{root:temp,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart}, ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
   data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
   var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
   if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1||len(m.NotSelected)!=0{t.Fatal("different source manifest",err)}
   row:=m.Files[0];if row.Go!="main.go"||row.Rust!=counterpart||row.Package!="example.invalid/ordinary-byte-trimspace-neutral"||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source)){t.Fatal("different exact source counterpart",row)}
   path:=filepath.Join(generated,counterpart);info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing exact counterpart",err)}
   raw,err:=os.ReadFile(path);if err!=nil||strings.Count(string(raw),"__rg_input.view(Some(__rg_begin as i64), Some(__rg_end as i64), None)")!=1||strings.Count(string(raw),"else { crate::go_memory::Slice::<u8>::default() }")!=1{t.Fatal("different alias-preserving bytes.TrimSpace source",err)}
  }}
 }
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,8,"",&stderr,true,fixture)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,8,"",&stderr,fixture)})
}
