package compiler

import "testing"

// Fresh distinct signed shift witness: exact nonnegative shift behavior,
// large signed shift counts and two negative-count language panic cases.
// Only defer order and recover nilness, not panic payload identity.
func TestTypedIRRecoverSignedShiftFreshNativeParity(t *testing.T){
 const source=`package main
type word int16
type count int8
func ordinary(){println("ordinary",recover()==nil)}
func observe(label string){
 ordinary()
 first:=recover()
 println(label,first!=nil)
 println("again",recover()==nil)
}
func left(a int,b int16){
 defer observe("left-first")
 defer observe("left-last")
 println("left",a<<b)
}
func right(a word,b count){
 defer observe("right-first")
 defer observe("right-last")
 println("right",a>>b)
}
func main(){
 left(3,2)
 left(-3,2)
 left(1,64)
 left(7,-1)
 right(-9,2)
 right(-8,16)
 right(8,16)
 right(13,0)
 right(8,-2)
 println("continued")
}
`
 const expected=`left 12
ordinary true
left-last false
again true
ordinary true
left-first false
again true
left -12
ordinary true
left-last false
again true
ordinary true
left-first false
again true
left 0
ordinary true
left-last false
again true
ordinary true
left-first false
again true
ordinary true
left-last true
again true
ordinary true
left-first false
again true
right -3
ordinary true
right-last false
again true
ordinary true
right-first false
again true
right -1
ordinary true
right-last false
again true
ordinary true
right-first false
again true
right 0
ordinary true
right-last false
again true
ordinary true
right-first false
again true
right 13
ordinary true
right-last false
again true
ordinary true
right-first false
again true
ordinary true
right-last true
again true
ordinary true
right-first false
again true
continued
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-signed-shift-recover-native",source,"",expected)
}
