package compiler

import "testing"

// Fresh ordinary signed conversion calls through the actual canonical
// stock strconv owner. This first source-first observation only consumes
// the returned numeric result and whether the error is nil; no fmt or
// other provider can mask the actual first boundary.
func TestTypedIRStockSignedParseFreshSourceFirst(t *testing.T){
 const source=`package main
import "strconv"
func main(){
 a,e:=strconv.Atoi("-123")
 println(a,e==nil)
 b,e:=strconv.ParseInt("-0x80",0,8)
 println(b,e==nil)
 a,e=strconv.Atoi("bad")
 println(a,e==nil)
 b,e=strconv.ParseInt("128",10,8)
 println(b,e==nil)
}
`
 const stderr="-123 true\n-128 true\n0 false\n127 false\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-signed-parse-source-first",func(t *testing.T)string{return source},"",stderr)
}
