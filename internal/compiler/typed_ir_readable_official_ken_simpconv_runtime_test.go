package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First unchanged official named-integer and float conversion command.
// Ordinary whole-command compatibility is distinct from admitting
// general local float or named-cast structured presentation.
func TestTypedIRUntouchedOfficialKenSimpconvCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_simpconv"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/simpconv.go","22cad2ad0e44a9808424d03edc18cba53aaff2db")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","simpconv.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_simpconv"},
  packages:map[string]string{"simpconv.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_main)\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official conversion main declaration")}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/simpconv.rs"
   oldABI,old:=function(readFile(plain,path))
   newABI,now:=function(readFile(readable,path))
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||!strings.Contains(now,"match pc {")||readableLocalRawControl(now){
    t.Fatal("different original ordinary conversion presentation",now)
   }
  },
 })
}
