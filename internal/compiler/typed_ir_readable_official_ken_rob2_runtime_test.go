package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First untouched official small recursive S-expression parser.
// This is ordinary whole-command coverage, not a new general pointer,
// method, recursive representation or formatter authorization.
func TestTypedIRUntouchedOfficialKenRob2CurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_rob2"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/rob2.go","4b4410ee859fc8bfa95ba388e84a7e1d398282ed")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","rob2.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_rob2"},
  packages:map[string]string{"rob2.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_main)\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official recursive parser main declaration")}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/rob2.rs"
   oldABI,old:=function(readFile(plain,path))
   newABI,now:=function(readFile(readable,path))
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||!strings.Contains(now,"match pc {")||readableLocalRawControl(now){
    t.Fatal("different original ordinary recursive parser presentation",now)
   }
  },
 })
}
