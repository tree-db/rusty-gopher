package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// First whole-command witness of untouched official global/shadow
// source. Its original normal assertion passes; no worker/panic grant.
func TestTypedIRUntouchedOfficialKenSimpvarCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_simpvar"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/simpvar.go","c6eefbb5addb431c485492917509c3569076ac90")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","simpvar.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_simpvar"},
  packages:map[string]string{"simpvar.go":module},expectedStderr:"",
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
   const path="src/go/simpvar.rs"
   oldABI,old:=function(readFile(plain,path))
   newABI,now:=function(readFile(readable,path))
   if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    strings.Count(now,"if t_")!=1||readableLocalRawControl(now){t.Fatal("different actual combined global structure",now)}
   for _,row:=range []struct{name string;uses int}{{"x",5},{"y",3}}{
    oldGlobal:=regexp.MustCompile("crate::ir_pkg_[0-9]+_g_main::(s_[0-9]+_g_"+regexp.QuoteMeta(row.name)+")\\.with\\(")
    newGlobal:=regexp.MustCompile("crate::official_ken_simpvar::(s_[0-9]+_g_"+regexp.QuoteMeta(row.name)+")\\.with\\(")
    a,b:=oldGlobal.FindAllStringSubmatch(old,-1),newGlobal.FindAllStringSubmatch(now,-1)
    if len(a)!=row.uses||len(b)!=row.uses{t.Fatal("different actual global place access count",row.name,a,b)}
    for i:=range a{if a[i][1]!=b[i][1]||a[i][1]!=a[0][1]{t.Fatal("different actual unqualified global identity",row.name,a,b)}}
   }
  },
 })
}
