package compiler

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

// Use the measured ordinary, no-reflect concrete local-family program without
// changing its module, source, layout, or native output expectation.
// Required Core uses the existing mandatory Rust profile flag;
// Go-only optional fast feedback still runs the separate graph regression.
func TestTypedIRConcreteLocalGenericFamilyProductionParity(t *testing.T){
 required:=os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,required)
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{
  if required{t.Fatal("required actual Go1.26.3 Linux/amd64 parity profile")}
  t.Skip("optional ordinary parity profile")
 }
 if !required&&(os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"){
  t.Skip("Go-only optional feedback; mandatory Core qualifies linked Rust")
 }
 sourceDir,err:=filepath.EvalSymlinks(filepath.Join("..","..","testdata","typed_ir","concrete_local_generic_family"))
 if err!=nil{t.Fatal(err)}
 sourceDir,err=filepath.Abs(sourceDir);if err!=nil{t.Fatal(err)}
 pins:=map[string]struct{size int;sha string}{
  "neutral.go":{600,"ffba080c10abaaabcd6d043a57fd4515af705fa759c2594add436d118db08d0a"},
  "go.mod":{64,"7aecd35469e0cf53b54704de20380cb29b5f584daae128b569288b5c1a0223a1"},
 }
 read:=func(t *testing.T,root string)map[string][]byte{
  t.Helper()
  rows:=map[string][]byte{}
  for name,pin:=range pins{
   path:=filepath.Join(root,name)
   physical,e:=filepath.EvalSymlinks(path);if e!=nil||physical!=path{t.Fatal("different physical source leaf",path,e)}
   info,e:=os.Lstat(path);if e!=nil||!info.Mode().IsRegular(){t.Fatal("different regular source leaf",path,e)}
   raw,e:=os.ReadFile(path)
   if e!=nil||len(raw)!=pin.size||fmt.Sprintf("%x",sha256.Sum256(raw))!=pin.sha{t.Fatal("different exact measured source input",name,e)}
   rows[name]=raw
  }
  return rows
 }
 entries,err:=os.ReadDir(sourceDir);if err!=nil||len(entries)!=len(pins){t.Fatal("different durable fixture roster",err)}
 original:=read(t,sourceDir)
 t.Cleanup(func(){
  rows:=read(t,sourceDir);entries,e:=os.ReadDir(sourceDir);if e!=nil||len(entries)!=len(pins){t.Fatal("changed durable fixture roster",e)}
  for name,raw:=range original{if !bytes.Equal(rows[name],raw){t.Fatal("changed durable source",name)}}
 })
 want:="11 23 37 41 43\n11 23 37 41 43\n11 23 37 41 43\n"
 for _,layout:=range []string{"default","readable"}{
  t.Run(layout,func(t *testing.T){
   factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
    root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical exact fixture root",e)}
    inputs:=map[string][]byte{}
    for name,raw:=range original{
     path:=filepath.Join(root,name);if e:=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
     inputs[path]=raw
    }
    check:=func(){
     t.Helper()
     rows:=read(t,root);entries,e:=os.ReadDir(root);if e!=nil||len(entries)!=len(pins){t.Fatal("changed exact ordinary source roster",e)}
     for name,raw:=range original{
      info,e:=os.Lstat(filepath.Join(root,name))
      if e!=nil||info.Mode().Perm()!=0600||!bytes.Equal(rows[name],raw){t.Fatal("changed exact ordinary source",name,e)}
     }
    }
    check();t.Cleanup(check)
    const counterpart="src/go/neutral.rs"
    linked:=[]string{"src/go/neutral.rs","src/go_callable.rs","src/go_exit.rs","src/go_fmt_scalar.rs","src/go_interface.rs","src/go_interface_std.rs","src/go_map.rs","src/go_memory.rs","src/go_memory_types.rs","src/go_string_range.rs","src/ir_pkg_1_g_main.rs","src/main.rs","src/typed_ir_runtime.rs"}
    if layout=="readable"{linked=[]string{"src/concrete_local_family_neutral.rs","src/go/neutral.rs","src/go_callable.rs","src/go_exit.rs","src/go_fmt_scalar.rs","src/go_interface.rs","src/go_interface_std.rs","src/go_map.rs","src/go_memory.rs","src/go_memory_types.rs","src/go_string_range.rs","src/main.rs","src/typed_ir_runtime.rs"}}
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:linked,verifyEmission:func(t *testing.T,generated string){
     raw,e:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
     var m struct{Schema,Backend string;NotSelected json.RawMessage `json:"not_selected"`;Files []Entry}
     if e!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||!bytes.Equal(bytes.TrimSpace(m.NotSelected),[]byte("[]"))||len(m.Files)!=1{t.Fatal("different exact ordinary source manifest",e)}
     row:=m.Files[0]
     if row.Go!="neutral.go"||row.Rust!=counterpart||row.Package!="example.invalid/concrete-local-family-neutral"||row.Role!="production"||row.SHA256!=pins["neutral.go"].sha{t.Fatal("different exact ordinary Go counterpart",row)}
     info,e:=os.Lstat(filepath.Join(generated,counterpart));if e!=nil||!info.Mode().IsRegular(){t.Fatal("missing physical ordinary counterpart",e)}
     irRaw,e:=os.ReadFile(filepath.Join(generated,"go2rust-typed-ir.json"))
     var ir struct{Schema,Backend string;LegacyFallback bool `json:"legacy_fallback"`;Files,Packages int;OriginalTestRoots int `json:"original_test_roots"`}
     if e!=nil||json.Unmarshal(irRaw,&ir)!=nil||ir.Schema!="go2rust-typed-ir/v1"||ir.Backend!="typed-ir"||ir.LegacyFallback||ir.Files!=1||ir.Packages!=1||ir.OriginalTestRoots!=0{t.Fatal("different ordinary typed-ir receipt",e)}
    }}
   }
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,3,"",&want,true,factory,"",layout=="readable")
  })
 }
}
