package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// Distinct first execution of the four evaluated/folded operand
// source controls, with both signs and bool outcomes. The earlier
// effectful/vector fixture remains unchanged.
func TestTypedIRReadableNamedResultEvaluatedOperandsCurrentCLIParity(t *testing.T){
 const module="example.test/named_result_evaluated_operands"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
func Folded(n int)(a,b int){return n+(1+2),3*4}
func Unary(n int,flag bool)(a int,b bool){return -n,!flag}
func FoldedUnary(n int)(a,b int){return n+(-2),-(3*4)}
func Unevaluated(n int)(a,b int){return len([1]int{-n}),len([2]int{n+1,n*2})}
func main(){
 x,y:=Folded(-4);println(x,y)
 x,y=Folded(7);println(x,y)
 n,b:=Unary(-8,true);println(n,b)
 n,b=Unary(5,false);println(n,b)
 x,y=FoldedUnary(-3);println(x,y)
 x,y=FoldedUnary(9);println(x,y)
 x,y=Unevaluated(-9);println(x,y)
 x,y=Unevaluated(9223372036854775807);println(x,y)
}
`,
  },aliases:map[string]string{module:"named_result_evaluated_operands"},packages:map[string]string{"main.go":module},
  expectedStderr:"-1 12\n10 12\n8 false\n-5 true\n-5 -12\n7 -12\n1 2\n1 2\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual named operand declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,name:=range []string{"Folded","Unary","FoldedUnary","Unevaluated","main"}{
    a,old:=function(oldRaw,name);b,now:=function(newRaw,name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||readableLocalRawControl(now){
     t.Fatal("different actual evaluated operand source presentation",name,now)
    }
   }
   _,main:=function(newRaw,"main")
   for _,name:=range []string{"Folded","Unary","FoldedUnary","Unevaluated"}{
    marker:=regexp.MustCompile("crate::named_result_evaluated_operands::s_[0-9]+_g_"+name+"\\(")
    if len(marker.FindAllStringIndex(main,-1))!=2{t.Fatal("different actual original operand call census",name,main)}
   }
  },
 })
}
