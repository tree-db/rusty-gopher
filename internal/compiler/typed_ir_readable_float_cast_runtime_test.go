package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First fresh finite signed quotient/float-to-int witness, with no
// claim about arbitrary float arithmetic or out-of-range conversion.
func TestTypedIRReadableConstantDivideFloatCastCurrentCLIParity(t *testing.T){
 const module="example.test/checked_divide_float_cast"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
func Divide(n int)int{return n/3}
func Reverse(n int)int{return n/-1}
func Cast(f float64)int{return int(f)}
func Mixed(n int,f float64)int{return n/2+int(f)}
func Dynamic(n,d int)int{return n/d}
func FloatAdd(f float64)int{return int(f+1)}
func main(){println(Divide(-8),Divide(8),Reverse(-9),Reverse(-9223372036854775808),Mixed(-7,-2.9),Mixed(7,2.9),Cast(-0.9),Cast(0.9),Cast(-3.75),Cast(3.75),Dynamic(-7,2),FloatAdd(-2.5))}
`,
  },aliases:map[string]string{module:"checked_divide_float_cast"},packages:map[string]string{"main.go":module},
  expectedStderr:"-2 2 9 -9223372036854775808 -5 5 0 0 -3 3 -3 -1\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual bounded quotient/cast declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   rawOld,rawNow:=readFile(plain,path),readFile(readable,path)
   for _,row:=range []struct{name string;structured bool}{{"Divide",true},{"Reverse",true},{"Cast",true},{"Mixed",true},{"Dynamic",false},{"FloatAdd",false},{"main",false}}{
    a,old:=function(rawOld,row.name);b,now:=function(rawNow,row.name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")==row.structured||
     readableLocalRawControl(now){t.Fatal("different actual bounded quotient/cast presentation",row.name,now)}
    if (row.name=="Divide"||row.name=="Reverse"||row.name=="Mixed")&&strings.Count(now,"wrapping_div(")!=1{
     t.Fatal("different actual integer quotient render",row.name,now)
    }
   }
  },
 })
}
