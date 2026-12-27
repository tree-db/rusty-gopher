package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First fresh neutral runtime witness for both explicit named-result
// paths and both bool values, plus an adjacent retained bare return.
func TestTypedIRReadableSingleNamedScalarCurrentCLIParity(t *testing.T){
 const module="example.test/named_scalar_result"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
func One(n int)(r int){if n<0{return 2};return n+1}
func Flag(n bool)(r bool){return n}
func Bare(n int)(r int){r=n;return}
func main(){println(One(-2),One(4),Flag(true),Flag(false),Bare(7))}
`,
  },aliases:map[string]string{module:"named_scalar_result"},packages:map[string]string{"main.go":module},
  expectedStderr:"2 5 true false 7\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual neutral named-result declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   rawOld,rawNow:=readFile(plain,path),readFile(readable,path)
   for _,row:=range []struct{name string;structured bool}{{"One",true},{"Flag",true},{"Bare",false}}{
    a,old:=function(rawOld,row.name);b,now:=function(rawNow,row.name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")==row.structured||
     readableLocalRawControl(now){t.Fatal("different actual neutral named-result presentation",row.name,now)}
    if row.name=="One"&&!strings.Contains(now,"if t_"){t.Fatal("missing actual structured two-path named result",now)}
   }
  },
 })
}
