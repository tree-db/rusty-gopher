package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First untouched official whole-command witness for ordinary named
// scalar results. Other functions retain their measured fallback.
func TestTypedIRUntouchedOfficialKenRobfuncCurrentCLIParity(t *testing.T){
 const module="example.test/official_ken_robfunc"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/robfunc.go","885267e30c2a613a1cda64c18b81cb017d8047ba")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","robfunc.go":string(raw)}
  },aliases:map[string]string{module:"official_ken_robfunc"},
  packages:map[string]string{"robfunc.go":module},expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual official function declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/robfunc.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,row:=range []struct{name string;structured bool}{
    {"assertequal",true},{"f1",true},{"f2",true},{"f3",true},{"f4",false},{"f5",true},
    {"f6",true},{"f7",false},{"f8",false},{"f9",false},{"m10",false},{"main",false},
   }{
    a,old:=function(oldRaw,row.name);b,now:=function(newRaw,row.name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")==row.structured||
     readableLocalRawControl(now){t.Fatal("different actual official source presentation",row.name,now)}
   }
  },
 })
}
