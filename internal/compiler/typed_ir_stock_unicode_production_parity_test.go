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

// Source-first ordinary classification; the stock selected table module
// is generated only after exact source and local ownership proof.
func TestTypedIRUnicodeOrdinaryCLIParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const sourceHash="0ec94d953e0e0d7db54d24ce938f59dbd4377495d4b39e792606f36c84e98ecd"
 const moduleHash="65a736b34ddb0e460ae730c973c601fb1de44307283f301998982e774ceddab0"
 stderr:=`65 true false false
946 true false false
29483 true false false
65305 false true false
51 false true false
32 false false true
9 false false true
160 false false true
8195 false false true
128578 false false false
233 true false false
`
 if fmt.Sprintf("%x",sha256.Sum256([]byte(stderr)))!="0153967ae0951ac5b06752b5798f62c8819bf96bfb4722ba314eb08a44ab1670"{t.Fatal("different measured native Unicode oracle")}
 fixture:=func(t *testing.T)typedIRNumericParityLinkedFixture{
  root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical Unicode fixture",root,err)}
  source,mod:=[]byte(ordinaryUnicodeClassificationSource),[]byte(ordinaryUnicodeClassificationModule)
  if fmt.Sprintf("%x",sha256.Sum256(source))!=sourceHash||fmt.Sprintf("%x",sha256.Sum256(mod))!=moduleHash{t.Fatal("different measured ordinary Unicode input")}
  inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"unicodeprobe.go"):source}
  for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
  counterpart:="src/go/unicodeprobe.rs";status:=0
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
   data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
   var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
   if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{t.Fatal("different ordinary Unicode manifest",err)}
   row:=m.Files[0]
   if row.Go!="unicodeprobe.go"||row.Rust!=counterpart||row.Package!="example.test/ordinary-unicode-classification"||row.Role!="production"||row.SHA256!=sourceHash{t.Fatal("different source counterpart",row)}
   for _,name:=range []string{counterpart,"src/go_unicode_classify.rs"}{
    if info,err:=os.Lstat(filepath.Join(generated,name));err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing exact Unicode source counterpart",name,err)}
   }
   asset,err:=os.ReadFile(filepath.Join(generated,"src/go_unicode_classify.rs"));if err!=nil||len(asset)!=14725||fmt.Sprintf("%x",sha256.Sum256(asset))!="6a0c49311af997af9dd0e37c68e83f4e5b6198ebf4cb27405b23400f2cd259e3"{t.Fatal("different selected typed Unicode table projection",err)}
   raw,err:=os.ReadFile(filepath.Join(generated,counterpart));if err!=nil||strings.Count(string(raw),"crate::go_unicode_classify::is_")!=3{t.Fatal("different actual Unicode direct call roster",err)}
  }}
 }
 rows:=strings.Count(stderr,"\n")
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&stderr,true,fixture)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&stderr,fixture)})
}
