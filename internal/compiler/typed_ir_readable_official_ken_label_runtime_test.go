package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// First actual runtime witness of the untouched pinned official command.
// The only added input is the ordinary module envelope; label.go bytes
// come from the authenticated Go test directory, never a transcription.
func TestTypedIRUntouchedOfficialKenLabelCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_label"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/label.go","fcb3e611d9d6a62ab3f9bb5fed3d7da035c4b3ca")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","label.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_label"},
  packages:map[string]string{"label.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_main\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official main declaration")}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   const path="src/go/label.rs"
   old:=function(readFile(plain,path))
   now:=function(readFile(readable,path))
   if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    strings.Count(now,"loop {")!=1||strings.Count(now,"if t_")!=4||
    !strings.Contains(now,"continue;")||!strings.Contains(now,"break;")||readableLocalRawControl(now){
    t.Fatal("actual untouched official program did not retain its checked structured control",now)
   }
  },
 })
}
