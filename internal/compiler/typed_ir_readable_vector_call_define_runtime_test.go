package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// Distinct original short-declaration command: all fresh and mixed
// definitions, old value sampled before a shadow, per-iteration local
// initialization, and legal blank destination fallback.
func TestTypedIRReadableDirectScalarVectorShortDeclarationsCurrentCLIParity(t *testing.T){
 const module="example.test/short_scalar_vector_call"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "sample/sample.go":`package sample
func Pair(n int)(a,b int){print(n);return n+1,n+2}
func Three(n int)(a,b,c int){print(n);return n,n+1,n+2}
`,
   "main.go":`package main
import "example.test/short_scalar_vector_call/sample"
func All(n int)int{a,b:=sample.Pair(n);return a*10+b}
func Mixed(n int)int{a:=n;a,b:=sample.Pair(a);return a*10+b}
func Mixed3(n int)int{a:=n;a,b,c:=sample.Three(a);return a*100+b*10+c}
func Scope(flag bool)int{a:=5;if flag{a,b:=sample.Pair(a);println(a,b)};return a}
func Loop(n int)int{sum:=0;for i:=0;i<n;i++{a,b:=sample.Pair(i);sum+=a*10+b};return sum}
func Blank(n int)int{_,b:=sample.Pair(n);return b}
func main(){println(All(2));println(Mixed(3));println(Mixed3(4));println(Scope(true));println(Scope(false));println(Loop(3));println(Blank(8))}
`,
  },aliases:map[string]string{module:"short_scalar_vector_call",module+"/sample":"sample"},
  packages:map[string]string{"main.go":module,"sample/sample.go":module+"/sample"},
  expectedStderr:"234\n345\n4456\n56 7\n5\n5\n01269\n810\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   fn:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual short vector caller",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,name:=range []string{"All","Mixed","Mixed3","Scope","Loop","Blank"}{
    a,old:=fn(oldRaw,name);b,now:=fn(newRaw,name)
    target:="Pair";if name=="Mixed3"{target="Three"}
    calls:=regexp.MustCompile("crate::sample::s_[0-9]+_g_"+target+"\\(")
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")!=(name=="Blank")||
     len(calls.FindAllStringIndex(now,-1))!=1||readableLocalRawControl(now){t.Fatal("different actual short vector caller presentation",name,now)}
    if name=="Loop"&&!strings.Contains(now,"loop {"){t.Fatal("missing actual structured short declaration loop",now)}
    if name=="Scope"&&!strings.Contains(now,"if t_"){t.Fatal("missing actual structured shadow branch",now)}
   }
  },
 })
}
