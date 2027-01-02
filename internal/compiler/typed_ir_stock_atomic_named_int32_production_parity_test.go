package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

// The exact ordinary no-copy named Int32 local/direct field fixture,
// measured with the selected Go1.26.3 profile. No concurrency or broader
// sync/Once/RWMutex authority follows from this bounded source test.
func TestTypedIROrdinaryNamedInt32ProductionParity(t *testing.T){
 const module=`module example.invalid/named-int32-neutral

go 1.26.3
`
 const source=`package main
import "sync/atomic"
type cell struct { number atomic.Int32 }
func main(){
 var local atomic.Int32
 var record cell
 println(local.Load(),record.number.Load())
 local.Store(-7)
 record.number.Store(19)
 println(local.Add(3),record.number.Add(-4))
 println(local.CompareAndSwap(-4,8),record.number.CompareAndSwap(15,-3))
 println(local.CompareAndSwap(-4,0),record.number.CompareAndSwap(15,0))
 println(local.Load(),record.number.Load())
 println(record.number.Add(4),local.Add(-10))
 println(local.Load(),record.number.Load())
}
`
 const expected=`0 0
-4 15
true true
false false
8 -3
1 -2
-2 1
`
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   golden:=expected
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,7,"",&golden,true,func(t *testing.T) typedIRNumericParityArchiveFixture{
    root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil||!filepath.IsAbs(root){t.Fatal("different exact fixture root",e)}
    inputs:=map[string][]byte{}
    for name,raw:=range map[string]string{"go.mod":module,"main.go":source}{
     expectedSHA:=map[string]string{"go.mod":"5665d7e8cf3bdf45c3bcdc96e72dc4275793d3f0e1f122a6b7d1d0b93d68935c","main.go":"932e346b45a6057a3795cfc3cb891f3149b697cea5916e995574820fe6cf2865"}[name]
     if fmt.Sprintf("%x",sha256.Sum256([]byte(raw)))!=expectedSHA{t.Fatal("different exact fixture",name)}
     path:=filepath.Join(root,name);if e=os.WriteFile(path,[]byte(raw),0600);e!=nil{t.Fatal(e)};inputs[path]=[]byte(raw)
    }
    status:=0
    return typedIRNumericParityArchiveFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs"},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,dir string){
     raw,e:=os.ReadFile(filepath.Join(dir,"src","go","main.rs"));if e!=nil{t.Fatal(e)}
     if bytes.Count(raw,[]byte("let slot = receiver.deref_place().field(1,"))!=16||bytes.Count(raw,[]byte("slot.load().wrapping_add(arguments.0)"))!=4||bytes.Count(raw,[]byte("let matched = slot.load() == arguments.0"))!=4{t.Fatal("different actual named Int32 ordinary source roster")}
    }}
   },"",readable)
  })
 }
}
