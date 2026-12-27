package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First untouched official multi-result witness. Production CLI source
// and unchanged ABI are checked before native execution by the helper.
func TestTypedIRUntouchedOfficialKenMfuncCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_mfunc"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/mfunc.go","ef2499194f7add8299c3e8b4a636b765c17acc3f")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","mfunc.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_mfunc"},packages:map[string]string{"mfunc.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official multi-result declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/mfunc.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   oldABI,old:=function(oldRaw,"simple");newABI,now:=function(newRaw,"simple")
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    !strings.Contains(now,"return (")||readableLocalRawControl(now){t.Fatal("different actual official ordered named vector body",now)}
   a,oldMain:=function(oldRaw,"main");b,newMain:=function(newRaw,"main")
   if a!=b||!strings.Contains(oldMain,"match pc {")||strings.Contains(newMain,"match pc {")||
    strings.Count(newMain,"crate::official_ken_mfunc::"+newABI+"(")!=1||readableLocalRawControl(newMain){
    t.Fatal("different actual structured tuple-call assignment",newMain)
   }
  },
 })
}
