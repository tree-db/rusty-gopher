package compiler

import "testing"

// Fresh native and Go-free Rust remainder witness; includes the signed
// minimum / -1 special value and both signs of a nonzero denominator.
// Only Go panic nilness and defer order are observed, not payload identity.
func TestTypedIRRecoverIntegerRemainderFreshNativeParity(t *testing.T){
 const source=`package main
type word uint64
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
 println("signed-rem",a%b)
}
func unsigned(a,b word){
 defer observe("unsigned-first")
 defer observe("unsigned-last")
 println("unsigned-rem",a%b)
}
func main(){
 signed(-7,3)
 signed(7,-3)
 signed(-7,-3)
 signed(-9223372036854775808,-1)
 signed(7,0)
 unsigned(17,3)
 unsigned(8,0)
 println("continued")
}
`
 const expected=`signed-rem -1
ordinary true
signed-last false
again true
ordinary true
signed-first false
again true
signed-rem 1
ordinary true
signed-last false
again true
ordinary true
signed-first false
again true
signed-rem -1
ordinary true
signed-last false
again true
ordinary true
signed-first false
again true
signed-rem 0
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
unsigned-rem 2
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
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-integer-remainder-recover-native",source,"",expected)
}
