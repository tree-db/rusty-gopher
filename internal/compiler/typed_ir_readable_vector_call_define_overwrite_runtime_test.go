package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// A fresh independent three-result short-declaration command where
// both existing destinations change, and the new destination occupies
// each source ordinal. The call prints the original sampled arguments.
func TestTypedIRReadableDirectScalarVectorMixedOverwriteCurrentCLIParity(t *testing.T){
 const module="example.test/short_vector_mixed_overwrite"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "sample/sample.go":`package sample
func Sample(a,b int)(x,y,z int){print(a,":",b,":");return a+10,b+20,a+b}
`,
   "main.go":`package main
import "example.test/short_vector_mixed_overwrite/sample"
func Tail(n int)int{a,b:=n,n+1;a,b,c:=sample.Sample(a,b);return a*100+b*10+c}
func Middle(n int)int{a,c:=n,n+2;a,b,c:=sample.Sample(a,c);return a*100+b*10+c}
func Head(n int)int{b,c:=n,n+3;a,b,c:=sample.Sample(b,c);return a*100+b*10+c}
func main(){println(Tail(4));println(Middle(3));println(Head(2))}
`,
  },aliases:map[string]string{module:"short_vector_mixed_overwrite",module+"/sample":"sample"},
  packages:map[string]string{"main.go":module,"sample/sample.go":module+"/sample"},
  expectedStderr:"4:5:1659\n3:5:1558\n2:5:1457\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   fn:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual mixed overwrite caller",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   call:=regexp.MustCompile("crate::sample::s_[0-9]+_g_Sample\\(")
   for _,name:=range []string{"Tail","Middle","Head"}{
    a,old:=fn(oldRaw,name);b,now:=fn(newRaw,name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
     len(call.FindAllStringIndex(now,-1))!=1||readableLocalRawControl(now){
     t.Fatal("different actual mixed overwrite caller representation",name,now)
    }
   }
  },
 })
}
