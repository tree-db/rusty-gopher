package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// First whole-command witness for untouched signed/unsigned division
// and remainder. The original assertion path terminates silently;
// no division-by-zero or exceptional panic behavior is claimed.
func TestTypedIRUntouchedOfficialKenDivmodCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_divmod"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/divmod.go","f1bd56ec66b85143316214eccc499aeba0816b1e")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","divmod.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_divmod"},
  packages:map[string]string{"divmod.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_main)\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official main declaration")}
    m:=matches[0]
    body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/divmod.rs"
   oldABI,old:=function(readFile(plain,path))
   newABI,now:=function(readFile(readable,path))
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    strings.Count(now,"if t_")!=74||readableLocalRawControl(now){
    t.Fatal("different actual combined short-circuit structure",now)
   }
   for _,marker:=range []string{"wrapping_div(","wrapping_rem("}{
    if strings.Count(old,marker)!=70||strings.Count(now,marker)!=70{
     t.Fatal("different actual preserved arithmetic renderer census",marker)
    }
   }
  },
 })
}
