package compiler

import "testing"

// Distinct actual ordinary command: the direct checked int argument
// is sampled once, including real side effects, and decimal bytes match
// native signed bounds. No broader strconv or named callable grant.
func TestTypedIRStockItoaFreshProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "strconv"
var calls int
func next()int{calls++;return -10-calls}
func decimal(v int)string{return strconv.Itoa(v)}
func main(){
 println(decimal(-9223372036854775808),decimal(-999),decimal(0),decimal(42),decimal(9223372036854775807))
 a:=strconv.Itoa(next())
 b:=strconv.Itoa(next())
 println(a,b,calls)
}
`
 const stderr="-9223372036854775808 -999 0 42 9223372036854775807\n-11 -12 2\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/stock-itoa-ordinary-decimal",func(t *testing.T)string{return source},"",stderr)
}
