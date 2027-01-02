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

// Source-first ordinary Join; checked descriptor and separator samples
// own the direct normal-success byte result before any ordinary Rust run.
func TestTypedIRStringsJoinOrdinaryCLIParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const sourceHash="61ff94c3d1db9894f3c3503a394063bc29630c77f15dff6b7fc1e4f55017bc20"
 const moduleHash="6b7d85f2c6eb07705f9b2ffef7c3003929f964e2c305ea9750df352f516dc047"
 stderr:=`0 
0 
4 solo
10 one::three
13 猫·é·🙂
6 abcdef
`
 if fmt.Sprintf("%x",sha256.Sum256([]byte(stderr)))!="0d8e40672463bb2c7c95ca2fa0d7f20e02530181e6889817537c871520d52596"{t.Fatal("different measured native Join oracle")}
 fixture:=func(t *testing.T)typedIRNumericParityLinkedFixture{
  root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical Join fixture",root,err)}
  source,mod:=[]byte(typedIRStringsJoinOriginal),[]byte(typedIRStringsJoinModule)
  if fmt.Sprintf("%x",sha256.Sum256(source))!=sourceHash||fmt.Sprintf("%x",sha256.Sum256(mod))!=moduleHash{t.Fatal("different measured ordinary Join input")}
  inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"joinprobe.go"):source}
  for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
  counterpart:="src/go/joinprobe.rs";status:=0
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
   data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
   var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
   if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{t.Fatal("different ordinary Join manifest",err)}
   row:=m.Files[0]
   if row.Go!="joinprobe.go"||row.Rust!=counterpart||row.Package!="example.test/ordinary-strings-join"||row.Role!="production"||row.SHA256!=sourceHash{t.Fatal("different source counterpart",row)}
   info,err:=os.Lstat(filepath.Join(generated,counterpart));if err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing ordinary Join source counterpart",err)}
   raw,err:=os.ReadFile(filepath.Join(generated,counterpart));if err!=nil{t.Fatal(err)}
   for _,marker:=range []string{"let __rg_elems = &(","__rg_n == 0","__rg_n == 1","__rg_out.extend_from_slice(__rg_sep)","__rg_out.extend_from_slice(&__rg_part)"}{if strings.Count(string(raw),marker)!=1{t.Fatal("different actual Join raw-byte and empty/singleton owner roster",marker)}}
  }}
 }
 rows:=strings.Count(stderr,"\n")
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&stderr,true,fixture)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&stderr,fixture)})
}
