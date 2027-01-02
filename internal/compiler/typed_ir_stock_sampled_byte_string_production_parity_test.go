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

// Exact sampled byte-string conversion input, checked before any linked
// execution. Retains the ordinary valid observed native six-result oracle.
func TestTypedIRStockSampledByteStringOrdinarySourceFirst(t *testing.T) {
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 root:=filepath.Join("..","..","testdata","typed_ir","ordinary_sampled_byte_string")
 pins:=map[string]struct{n int;hash string}{
 "actual-evidence.json":{10186,"98261d9d3b35f7ba5004695125ed84b3c423cb439b123457ff5a29b8cb3f051d"},
"expected.stderr":{100,"c720da742832149c51d2f1834a2c431a4850cd5462980dcc45e9977b028d3fc4"},
"go.mod.txt":{63,"4a7282deb657d197ae2b242fdfab55c9b3c988470a66f6594deb3ebbd1bf66cb"},
"main.go.txt":{394,"74cc88002428246bd045452ea69e3786fe2557b32fd55e6c289f42d3f8b8c823"},
"native.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
"native.stdout":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
"receipt.json":{13897,"eee91419b37f9cc3727f4f31fdbe40cb3b8bff436cdd19efba25e91528b0423c"},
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
 stderr:=string(read(t,"expected.stderr"));if strings.Count(stderr,"\n")!=6||!strings.HasSuffix(stderr,"\n"){t.Fatal("different six native rows")}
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
   row:=m.Files[0];if row.Go!="main.go"||row.Rust!=counterpart||row.Package!="example.invalid/ordinary-sampled-byte-string"||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source)){t.Fatal("different exact source counterpart",row)}
   path:=filepath.Join(generated,counterpart);info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing exact counterpart",err)}
   raw,err:=os.ReadFile(path);if err!=nil||strings.Count(string(raw),"go_parse_float_core::parse_float")!=1||strings.Count(string(raw),"t_2 = (t_1).to_vec();")!=1{t.Fatal("different sampled conversion/ParseFloat source",err)}
  }}
 }
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,6,"",&stderr,true,fixture)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,6,"",&stderr,fixture)})
}
