package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First distinct #1662 runtime witness. Normal completion and break
// share the same direct global body/post source, with a continue path.
func TestTypedIRReadableDirectGlobalLoopCurrentCLIParity(t *testing.T){
 const module="example.test/direct_global_loop"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":readableDirectGlobalLoopSource},
  aliases:map[string]string{module:"direct_global_loop"},packages:map[string]string{"main.go":module},
  expectedStderr:"0 0 0\n1\n1 11 1\n2 21 2\n24\n3 34 3\n38\n48 4\n48\n0 0 0\n1\n1 11 1\n2 21 2\n24\n3 34 3\n34 3\n34\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_Run)\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual direct-global loop declaration")}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   a,old:=function(readFile(plain,path));b,now:=function(readFile(readable,path))
   if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    !strings.Contains(now,"loop {")||readableLocalRawControl(now){t.Fatal("different actual structured direct-global loop",now)}
   for _,row:=range []struct{name string;uses int}{{"total",9},{"posts",5}}{
    oldGlobal:=regexp.MustCompile("crate::ir_pkg_[0-9]+_g_main::(s_[0-9]+_g_"+regexp.QuoteMeta(row.name)+")\\.with\\(")
    newGlobal:=regexp.MustCompile("crate::direct_global_loop::(s_[0-9]+_g_"+regexp.QuoteMeta(row.name)+")\\.with\\(")
    x,y:=oldGlobal.FindAllStringSubmatch(old,-1),newGlobal.FindAllStringSubmatch(now,-1)
    if len(x)!=row.uses||len(y)!=row.uses{t.Fatal("different actual direct-global static place count",row.name,x,y)}
    for i:=range x{if x[i][1]!=y[i][1]||x[i][1]!=x[0][1]{t.Fatal("different actual global ABI",row.name)}}
   }
  },
 })
}
