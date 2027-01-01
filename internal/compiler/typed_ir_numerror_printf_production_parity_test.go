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

// Independent two-package ordinary command: one actual source forwarding
// tuple, repeated success/syntax/range inputs, and separate scalar and
// returned-error formatted arguments. No original CLI or source is used.
const typedIRNumErrorPrintfOrdinaryModule = "example.invalid/ordinary-radix-report"
const typedIRNumErrorPrintfOrdinaryMain = `package main
import (
 "fmt"
 "example.invalid/ordinary-radix-report/decode"
)
var heading = "base seven"
func main() {
 fmt.Printf("kind:%s\n", heading)
 for _, input := range [3]string{"10", "7", "100000000000000000000000000000"} {
  number, problem := decode.Number(input)
  fmt.Printf("input:%s\n", input)
  fmt.Printf("value:%d\n", number)
  fmt.Printf("status:%v\n", problem)
 }
 fmt.Println("done")
}
`
const typedIRNumErrorPrintfOrdinaryLibrary = `package decode
import "strconv"
func Number(s string) (uint64,error) { return strconv.ParseUint(s,7,64) }
`

func TestTypedIRNumErrorPrintfOrdinaryProductionParity(t *testing.T) {
 typedIRFlagOrdinaryRequireProfile(t)
 const stdout = "kind:base seven\n"+
  "input:10\nvalue:7\nstatus:<nil>\n"+
  "input:7\nvalue:0\nstatus:strconv.ParseUint: parsing \"7\": invalid syntax\n"+
  "input:100000000000000000000000000000\nvalue:18446744073709551615\nstatus:strconv.ParseUint: parsing \"100000000000000000000000000000\": value out of range\n"+
  "done\n"
 stderr:=""
 typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(stderr,"\n"),stdout,&stderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
  root,e:=filepath.EvalSymlinks(t.TempDir())
  if e!=nil||!filepath.IsAbs(root){t.Fatal("missing canonical independent source root",e)}
  const module=typedIRNumErrorPrintfOrdinaryModule
  files:=map[string]string{
   "main.go":typedIRNumErrorPrintfOrdinaryMain,
   "decode/value.go":typedIRNumErrorPrintfOrdinaryLibrary,
  }
  inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.26.0\n")}
  for path,source:=range files {
   name:=filepath.Join(root,filepath.FromSlash(path))
   if e=os.MkdirAll(filepath.Dir(name),0700);e!=nil{t.Fatal(e)}
   inputs[name]=[]byte(source)
  }
  for path,raw:=range inputs{if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}}
  return typedIRNumericParityLinkedFixture{
   root:root,inputs:inputs,mainRust:"src/go/main.rs",
   linkedRust:[]string{"src/go/main.rs","src/go/decode/value.rs"},
   verifyEmission:func(t *testing.T,out string){
    raw,e:=os.ReadFile(filepath.Join(out,"go2rust-manifest.json"))
    var m struct{Schema,Backend string;Files []Entry}
    if e!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=2{
     t.Fatal("different independent two-package manifest",e)
    }
    seen:=map[string]bool{}
    for _,r:=range m.Files{
     source,ok:=files[r.Go]
     pkg:=module
     if r.Go=="decode/value.go"{pkg+="/decode"}
     want:="src/go/"+strings.TrimSuffix(r.Go,".go")+".rs"
     if !ok||seen[r.Go]||r.Role!="production"||r.Package!=pkg||r.Rust!=want||r.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source))){
      t.Fatal("different actual independent source mapping",r)
     }
     seen[r.Go]=true
     if info,e:=os.Lstat(filepath.Join(out,want));e!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual linked source",want,e)}
    }
    for _,name:=range []string{"src/go_interface_std.rs","src/go_fmt_scalar.rs"}{
     if info,e:=os.Lstat(filepath.Join(out,name));e!=nil||!info.Mode().IsRegular(){t.Fatal("missing existing ordinary native formatter asset",name,e)}
    }
   },
  }
 })
}
