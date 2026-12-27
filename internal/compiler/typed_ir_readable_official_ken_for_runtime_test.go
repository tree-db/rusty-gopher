package compiler

import (
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "runtime"
 "strings"
 "testing"
)

// The untouched official counted-loop command runs its passing
// assertion path. This is not a new exceptional-panic behavior test.
func TestTypedIRUntouchedOfficialKenForCurrentCLIParity(t *testing.T){
 if runtime.Version()!="go1.26.3"{t.Skip("requires the pinned Go1.26.3 official test source")}
 raw,err:=os.ReadFile(filepath.Join(runtime.GOROOT(),"test","ken","for.go"))
 if err!=nil{t.Fatal("missing pinned official ken/for.go",err)}
 hash:=sha1.New()
 fmt.Fprintf(hash,"blob %d",len(raw))
 hash.Write([]byte{0})
 hash.Write(raw)
 if got:=fmt.Sprintf("%x",hash.Sum(nil));got!="db35548db8511744778b368bd4a8d8a1702837f7"{t.Fatal("different official source object",got)}
 const module="example.test/official_ken_for"
 source:=map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","for.go":string(raw)}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:map[string]string{module:"official_ken_for"},
  packages:map[string]string{"for.go":module},expectedStderr:"",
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
   const path="src/go/for.rs"
   old:=function(readFile(plain,path))
   now:=function(readFile(readable,path))
   if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
    strings.Count(now,"loop {")!=1||strings.Count(now,"if t_")!=2||
    !strings.Contains(now,"continue;")||!strings.Contains(now,"break;")||readableLocalRawControl(now){
    t.Fatal("actual untouched official counted loop/assertion did not retain checked structured control",now)
   }
  },
 })
}
