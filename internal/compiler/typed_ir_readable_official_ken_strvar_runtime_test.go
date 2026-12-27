package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First unchanged official nested struct-valued and global-pointer
// normal command. This is ordinary whole-command coverage, not a
// grant from the separate fresh-local pointer readability receipt.
func TestTypedIRUntouchedOfficialKenStrvarCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_strvar"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/strvar.go","4d511fe6735db22b1ebc46d8161d232157f8e154")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","strvar.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_strvar"},
  packages:map[string]string{"strvar.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_main)\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official struct-var main declaration")}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/strvar.rs"
   oldABI,old:=function(readFile(plain,path))
   newABI,now:=function(readFile(readable,path))
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||!strings.Contains(now,"match pc {")||readableLocalRawControl(now){
    t.Fatal("different original ordinary nested struct-variable presentation",now)
   }
  },
 })
}
