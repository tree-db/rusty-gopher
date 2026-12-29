package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

// The entire unchanged Go1.26.3 top-level range command, including
// its real channel producer/close and 19 original semantic checks.
// This fixture deliberately uses the default typed naming layout only:
// the previous source-only proof did not test readable naming.
// The existing exact fixture hook requires the actual canonical
// channel runtime's bytes and unique binary linkage without a retained
// native outcome, hand replacement or a new shared harness exception.
func TestTypedIRUntouchedOfficialRangeWholeCommandDefaultParity(t *testing.T){
 const module="example.invalid/official-range"
 const expectedSourceSHA="ab3d1479aa0d07a3ed28c10642a172820ed2be4a008df547af215867bd772c25"
 stderr:=""
 typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,0,"",&stderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
  t.Helper()
  raw:=typedIRReadablePinnedOfficialSource(t,"range.go","3da7d170b58634ae907358f184b1ba15e689325e")
  if len(raw)!=8334||fmt.Sprintf("%x",sha256.Sum256(raw))!=expectedSourceSHA{t.Fatal("different exact original Go range command")}
  root,err:=filepath.Abs(t.TempDir());if err!=nil{t.Fatal(err)}
  root,err=filepath.EvalSymlinks(root);if err!=nil||!filepath.IsAbs(root){t.Fatal("different physical original source root",err)}
  inputs:=map[string][]byte{
   filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.23\n"),
   filepath.Join(root,"main.go"):raw,
  }
  for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
  const counterpart="src/go/main.rs"
  const channelRuntime="src/go_channel.rs"
  return typedIRNumericParityArchiveFixture{
   root:root,inputs:inputs,mainRust:counterpart,
   linkedRust:[]string{"src/main.rs",counterpart,channelRuntime},
   verifyEmission:func(t *testing.T,generated string){
    t.Helper()
    read:=func(rel string)[]byte{
     t.Helper()
     path:=filepath.Join(generated,rel)
     info,e:=os.Lstat(path);if e!=nil||!info.Mode().IsRegular(){t.Fatal("missing physical original generated file",rel,e)}
     actual,e:=filepath.EvalSymlinks(path);if e!=nil||actual!=path{t.Fatal("different physical original generated file",rel,e)}
     data,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
     return data
    }
    if !bytes.Equal(read(channelRuntime),[]byte(genericTypedChannelRuntime))||
     bytes.Count(read("src/main.rs"),[]byte("mod go_channel;\n"))!=1{
     t.Fatal("different actual canonical generated channel runtime")
    }
    body:=read(counterpart)
    for _,marker:=range []string{"crate::go_channel::Chan::make(", ".send((", ".close();"}{
     if !bytes.Contains(body,[]byte(marker)){t.Fatal("missing actual original channel operation",marker)}
    }
   },
  }
 })
}
