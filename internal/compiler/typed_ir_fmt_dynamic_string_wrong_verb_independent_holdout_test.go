package compiler

import (
 "fmt"
 "strings"
 "testing"
)

// Independent distinct holdout for exact ordinary plain wrong-verb string
// diagnostics, not a map-specific grant or a copy of the all-verbs test.
// Source value is returned by a separate frame, then sampled for both
// correct and wrong directives. Exact streams preserve malformed UTF-8.
func TestTypedIRFmtDynamicStringWrongVerbIndependentHoldout(t *testing.T) {
 t.Run("actual_native_and_generated",func(t *testing.T){
  const source=`package main
import "fmt"
func choose(n int) string {
 if n==0 { return "" }
 if n==1 { return "α\xff\x00Z" }
 return "a b"
}
func show(n int) {
 s:=choose(n)
 println(fmt.Sprintf("[%g][%d][%t][%f]|%s|%q|%T",s,s,s,s,s,s,s))
}
func main() { show(0);show(1);show(2) }
`
  const expected = "[%!g(string=)][%!d(string=)][%!t(string=)][%!f(string=)]||\"\"|string\n" +
   "[%!g(string=α\xff\x00Z)][%!d(string=α\xff\x00Z)][%!t(string=α\xff\x00Z)][%!f(string=α\xff\x00Z)]|α\xff\x00Z|\"α\\xff\\x00Z\"|string\n" +
   "[%!g(string=a b)][%!d(string=a b)][%!t(string=a b)][%!f(string=a b)]|a b|\"a b\"|string\n"
  typedIRNumericProductionParityExactStreams(t,"example.invalid/independent-string-wrong-verb-holdout",source,"",expected)
 })
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,c:=range []struct{directive,typ string}{
  {"%+d","string"},{"%5t","string"},{"%.1f","string"},{"%d","Word"},
 }{
  t.Run(c.directive+"/"+c.typ,func(t *testing.T){
   source:=`package main
import "fmt"
type Word string
func choose(s `+c.typ+`) `+c.typ+` { return s }
func render(s `+c.typ+`) string { return fmt.Sprintf(`+fmt.Sprintf("%q",c.directive)+`,choose(s)) }
func main(){println(render("held"))}
`
   p:=readableStraightActualSource(t,source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil{err=emitTypedIR(p,q)}
   if err==nil||!strings.Contains(err.Error(),"typed-ir native fmt directive for dynamic"){
    t.Fatal("independent adjacent wrong-verb source acquired unsupported authority",err)
   }
  })
 }
}
