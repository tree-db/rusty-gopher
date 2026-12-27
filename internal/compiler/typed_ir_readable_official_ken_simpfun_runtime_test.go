package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// First whole-command parity of the untouched official scalar call test.
// Its original normal assertions pass; this is not exceptional panic coverage.
func TestTypedIRUntouchedOfficialKenSimpfunCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_simpfun"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/simpfun.go","e5dc2b24955bfcc7a09163d383f183af1d6ba25a")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","simpfun.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_simpfun"},
  packages:map[string]string{"simpfun.go":module},expectedStderr:"",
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
   const path="src/go/simpfun.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,name:=range []string{"main","fun"}{
    oldABI,old:=function(oldRaw,name)
    newABI,now:=function(newRaw,name)
    if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
     strings.Count(now,"if t_")!=1||readableLocalRawControl(now){
     t.Fatal("actual official scalar function did not retain its checked structured control",name,now)
    }
   }
   targetABI,_:=function(newRaw,"fun")
   _,mainBody:=function(newRaw,"main")
   if strings.Count(mainBody,"crate::official_ken_simpfun::"+targetABI+"(")!=1{
    t.Fatal("actual structured official caller lost its checked direct target",mainBody)
   }
  },
 })
}
