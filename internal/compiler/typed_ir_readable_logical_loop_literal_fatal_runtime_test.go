package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// Distinct fresh runtime command, not a replay of source-only examples.
// The logical AND loop runs each termination route before the literal
// panic is actually executed. Both ordinary and readable emitted
// programs must naturally exit 2 with the same exact canonical stream.
func TestTypedIRReadableLogicalLoopLiteralFatalCurrentCLIParity(t *testing.T){
 const module="example.test/readable_logical_loop_literal_fatal"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
func ForCond(n int)int{var d int=3;sum:=0;for i:=0;i<n&&i/d<2;i++{sum+=i};return sum}
func Both(){panic("first");print("after")}
func main(){println(ForCond(3),ForCond(7));Both()}
`,
  },aliases:map[string]string{module:"readable_logical_loop_literal_fatal"},packages:map[string]string{"main.go":module},
  expectedStderr:"3 15\npanic: first\n",expectedExit:2,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    t.Helper()
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual logical/fatal declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   oldRaw,newRaw:=readFile(plain,"src/go/main.rs"),readFile(readable,"src/go/main.rs")
   for _,name:=range []string{"ForCond","Both"}{
    oldABI,old:=function(oldRaw,name)
    newABI,now:=function(newRaw,name)
    if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||readableLocalRawControl(now){
     t.Fatal("different actual checked presentation",name,now)
    }
    if name=="ForCond"&&(!strings.Contains(now,"loop {")||!strings.Contains(now,"wrapping_div(")){t.Fatal("actual structured short-circuit loop missing",now)}
    if name=="Both"&&strings.Count(now,"std::process::exit(2)")!=1{t.Fatal("actual structured literal fatal missing",now)}
   }
  },
 })
}
