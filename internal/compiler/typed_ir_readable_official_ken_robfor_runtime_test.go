package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// First actual whole-command witness of untouched official robfor.
// Its original loop assertions pass; no exceptional panic claim.
func TestTypedIRUntouchedOfficialKenRobforCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_robfor"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/robfor.go","c6a420b39d7125b07c71dd9c8ab9255ef69059a7")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","robfor.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_robfor"},
  packages:map[string]string{"robfor.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official function declaration",name)}
    m:=matches[0]
    body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/robfor.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,name:=range []string{"main","assertequal"}{
    oldABI,old:=function(oldRaw,name)
    newABI,now:=function(newRaw,name)
    if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||readableLocalRawControl(now){
     t.Fatal("actual official function did not retain its checked structure",name,now)
    }
   }
   helperABI,helperBody:=function(newRaw,"assertequal")
   _,mainBody:=function(newRaw,"main")
   if strings.Count(mainBody,"loop {")!=5||strings.Count(mainBody,"wrapping_rem(")!=1||
    strings.Count(mainBody,"crate::official_ken_robfor::"+helperABI+"(")!=5||
    !strings.Contains(mainBody,"continue")||!strings.Contains(mainBody,"break")||
    strings.Count(helperBody,"if t_")!=1||!strings.Contains(helperBody,".extend_from_slice("){
    t.Fatal("actual five structured loop/direct string/remainder/source markers differ",mainBody,helperBody)
   }
  },
 })
}
