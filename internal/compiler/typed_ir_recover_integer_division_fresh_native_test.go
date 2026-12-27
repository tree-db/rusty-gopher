package compiler

import "testing"

// First fresh native and Go-free Rust witness for the exact private
// integer division panic class. No dynamic panic value is inspected.
func TestTypedIRRecoverIntegerDivisionFreshNativeParity(t *testing.T){
 const source=`package main
func ordinary(){println("ordinary",recover()==nil)}
func observe(label string){
 ordinary()
 first:=recover()
 println(label,first!=nil)
 println("again",recover()==nil)
}
func signed(a,b int){
 defer observe("signed-first")
 defer observe("signed-last")
 println("signed",a/b)
}
func unsigned(a,b uint64){
 defer observe("unsigned-first")
 defer observe("unsigned-last")
 println("unsigned",a/b)
}
func main(){
 signed(-7,3)
 signed(-9223372036854775808,-1)
 signed(7,0)
 unsigned(17,3)
 unsigned(8,0)
 println("continued")
}
`
 const expected=`signed -2
ordinary true
signed-last false
again true
ordinary true
signed-first false
again true
signed -9223372036854775808
ordinary true
signed-last false
again true
ordinary true
signed-first false
again true
ordinary true
signed-last true
again true
ordinary true
signed-first false
again true
unsigned 5
ordinary true
unsigned-last false
again true
ordinary true
unsigned-first false
again true
ordinary true
unsigned-last true
again true
ordinary true
unsigned-first false
again true
continued
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-integer-division-recover-native",source,"",expected)
}
