package compiler

import (
 "bytes"
 "testing"
)

// Distinct ordinary multi-package interface identity neutral. Same
// source package name is not a dynamic type identity; equal underlying
// representations cannot merge separate package-owned named types.
// Typed nil pointers retain their concrete key. Distinct incomparable
// dynamic types compare false before any underlying equality callback.
func TestTypedIRCrossPackageInterfaceNominalComparisonParity(t *testing.T){
 const module="example.test/interface_identity_probe"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import east "example.test/interface_identity_probe/east/values"
import west "example.test/interface_identity_probe/west/values"
func main(){
 a,b,c,d:=east.Box(7),east.Box(7),west.Box(7),east.Box(8)
 println(a==b,a==c,a==d,a==any(7))
 p,q,r:=east.NilWord(),east.NilWord(),west.NilWord()
 var none any
 println(p==q,p==r,p==none,none==nil)
 println(east.BagBox()==west.BagBox())
}
`,
  "east/values/value.go":`package tokens
type Word int
type Bag struct{ Values []int }
func Box(n int)any{return Word(n)}
func NilWord()any{var p *Word;return p}
func BagBox()any{return Bag{Values:[]int{1}}}
`,
  "west/values/value.go":`package tokens
type Word int
type Bag struct{ Values []int }
func Box(n int)any{return Word(n)}
func NilWord()any{var p *Word;return p}
func BagBox()any{return Bag{Values:[]int{1}}}
`,
 }
 // Same ordinary public layouts, actual whole command Go and Go-free
 // Rust debug/release only after both translations are admitted.
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,
  aliases:map[string]string{module:"interface_identity_probe",module+"/east/values":"east_values_tokens",module+"/west/values":"west_values_tokens"},
  packages:map[string]string{"main.go":module,"east/values/value.go":module+"/east/values","west/values/value.go":module+"/west/values"},
  expectedStderr:"true false false false\ntrue false false true\nfalse\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    if !bytes.Contains(readFile(dir,"src/go/main.rs"),[]byte(".go_equal(")){
     t.Fatal("missing actual ordinary dynamic interface equality")
    }
    for _,path:=range []string{"src/go/east/values/value.rs","src/go/west/values/value.rs"}{
     if len(readFile(dir,path))==0{t.Fatal("missing actual mapped package-owned source",path)}
    }
   }
  },
 })
}
