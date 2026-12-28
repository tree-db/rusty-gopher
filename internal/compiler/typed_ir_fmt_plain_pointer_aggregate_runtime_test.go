package compiler

import "testing"

// Distinct fresh command checks typed nil pointers, live pointee
// mutation after interface boxing, pointer rebinding without changing
// the old box, and the existing ordinary default formatting route.
// Actual production CLI source admission first, then one native oracle and ordinary
// Go-free Rust debug/release; no readable-layout grant.
func TestTypedIRFmtPlainPointerAggregateProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "fmt"
type Record struct{N int; Flag bool}
func main(){
 var r *Record
 var a *[2]int
 println(fmt.Sprintf("%v|%v",r,a))
 r=&Record{1,true}
 a=&[2]int{3,4}
 var rb any=r
 var ab any=a
 println(fmt.Sprintf("%v|%v",rb,ab))
 r.N=-7
 r.Flag=false
 a[1]=9
 println(fmt.Sprintf("%v|%v",rb,ab))
 r=&Record{42,true}
 println(fmt.Sprintf("%v|%v",rb,r))
 fmt.Println(rb,ab)
}
`
 const stdout="&{-7 false} &[3 9]\n"
 const stderr="<nil>|<nil>\n&{1 true}|&[3 4]\n&{-7 false}|&[3 9]\n&{-7 false}|&{42 true}\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/plain-pointer-aggregate-fmt",func(t *testing.T)string{return source},stdout,stderr)
}
