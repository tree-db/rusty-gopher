package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// A distinct cross-package command observes the original tuple call
// exactly once, ordered local tuple stores, repeated destinations, and
// loop admission. Short declaration remains the ordinary fallback.
func TestTypedIRReadableDirectScalarVectorAssignmentsCurrentCLIParity(t *testing.T){
 const module="example.test/direct_scalar_vector_call"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "pair/pair.go":`package pair
func Pair(n int)(a,b int){print(n);return n+1,n+2}
func Mixed(n int,flag bool)(a int,b bool,c int){print(n);return n,flag,n+2}
`,
   "main.go":`package main
import "example.test/direct_scalar_vector_call/pair"
func Use(n int)int{var a,b int;a,b=pair.Pair(n);return a*10+b}
func Repeat(n int)int{var a int;a,a=pair.Pair(n);return a}
func Mixed(flag bool,n int){var a,c int;var b bool;a,b,c=pair.Mixed(n,flag);println(a,b,c)}
func Loop(n int)int{var sum,a,b int;for i:=0;i<n;i++{a,b=pair.Pair(i);sum+=a*10+b};return sum}
func Short(n int)int{a,b:=pair.Pair(n);return a+b}
func main(){println(Use(3));println(Repeat(4));Mixed(true,5);Mixed(false,7);println(Loop(3));println(Short(6))}
`,
  },aliases:map[string]string{module:"direct_scalar_vector_call",module+"/pair":"pair"},
  packages:map[string]string{"main.go":module,"pair/pair.go":module+"/pair"},
  expectedStderr:"345\n46\n55 true 7\n77 false 9\n01269\n615\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   fn:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual vector caller",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,name:=range []string{"Use","Repeat","Mixed","Loop","Short"}{
    a,old:=fn(oldRaw,name);b,now:=fn(newRaw,name)
    target:="Pair";if name=="Mixed"{target="Mixed"}
    calls:=regexp.MustCompile("crate::pair::s_[0-9]+_g_"+target+"\\(")
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")!=(name=="Short")||
     len(calls.FindAllStringIndex(now,-1))!=1||readableLocalRawControl(now){t.Fatal("different actual vector caller presentation",name,now)}
    if name=="Loop"&&!strings.Contains(now,"loop {"){t.Fatal("missing actual structured vector call loop",now)}
   }
  },
 })
}
