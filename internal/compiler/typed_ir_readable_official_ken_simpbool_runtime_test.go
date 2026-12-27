package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First unchanged official bool/pointer normal-command witness.
// Its original assertion path terminates silently; no exceptional
// panic, alias or general pointer behavior is claimed.
func TestTypedIRUntouchedOfficialKenSimpboolCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_simpbool"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/simpbool.go","ab2ecc21aad7603ebb3c9c3f85a34bc54a6ca993")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","simpbool.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_simpbool"},
  packages:map[string]string{"simpbool.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_main)\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official bool main declaration")}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/simpbool.rs"
   oldABI,old:=function(readFile(plain,path))
   newABI,now:=function(readFile(readable,path))
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    strings.Count(now,"if t_")!=76||readableLocalRawControl(now){
    t.Fatal("different actual combined original typed boolean memory structure",now)
   }
  },
 })
}
