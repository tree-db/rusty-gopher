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

// Source-first ordinary Concat; the selected owner proves fresh local
// descriptor and scalar copy semantics before any ordinary Rust run.
func TestTypedIRSlicesConcatOrdinaryCLIParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const sourceHash="92d564e5c68af654d194c289958d82cc5bd43205522bcdd1e980cd2200e4f607"
 const moduleHash="743328bd2211ed7235bd06486ab64469144d90ddd7f85581d38f917f03ecca40"
 stderr:=`4 false
3
4
7
9
99 3
0 true
2 false alpha beta
new beta
`
 if fmt.Sprintf("%x",sha256.Sum256([]byte(stderr)))!="af14b6ad3af34c223f817cdb19ebf9902652aacbc5501a5703b403823e09a441"{t.Fatal("different measured native Concat oracle")}
 fixture:=func(t *testing.T)typedIRNumericParityLinkedFixture{
  root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical Concat fixture",root,err)}
  source,mod:=[]byte(typedIRSlicesConcatOriginal),[]byte("module example.test/ordinary-slices-concat\n\ngo 1.26.3\n")
  if fmt.Sprintf("%x",sha256.Sum256(source))!=sourceHash||fmt.Sprintf("%x",sha256.Sum256(mod))!=moduleHash{t.Fatal("different measured ordinary Concat input")}
  inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"concatprobe.go"):source}
  for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
  counterpart:="src/go/concatprobe.rs";status:=0
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
   data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
   var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
   if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{t.Fatal("different ordinary Concat manifest",err)}
   row:=m.Files[0]
   if row.Go!="concatprobe.go"||row.Rust!=counterpart||row.Package!="example.test/ordinary-slices-concat"||row.Role!="production"||row.SHA256!=sourceHash{t.Fatal("different source counterpart",row)}
   info,err:=os.Lstat(filepath.Join(generated,counterpart));if err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing ordinary Concat source counterpart",err)}
   raw,err:=os.ReadFile(filepath.Join(generated,counterpart));if err!=nil{t.Fatal(err)}
   for _,marker:=range []string{"let _g_concat_pack","if _g_concat_size == 0","Slice::literal(_g_concat_values)","Slice::default()"}{if strings.Count(string(raw),marker)!=2{t.Fatal("different actual Concat direct copy and nil owner roster",marker)}}
  }}
 }
 rows:=strings.Count(stderr,"\n")
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&stderr,true,fixture)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&stderr,fixture)})
}
