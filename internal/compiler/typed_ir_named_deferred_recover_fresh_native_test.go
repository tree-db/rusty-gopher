package compiler

import "testing"

// First distinct native/Go-free Rust witness for the checked named
// direct defer-only context. The original recover2 is not executed.
func TestTypedIRNamedDeferredRecoveryFreshNativeParity(t *testing.T){
 const source=`package main
func ordinary(){println("ordinary",recover()==nil)}
func sample(a,b int,flag bool,label string){
 ordinary()
 first:=recover()
 println(label,a,b,flag,first!=nil)
 println("second",recover()==nil)
}
func normal(){
 v:=17
 defer sample(v,1,true,"normal-earlier")
 v=20
 defer sample(v,2,false,"normal-later")
 v=90
}
func crashed(){
 v:=31
 defer sample(v,3,true,"panic-earlier")
 v=40
 defer sample(v,4,false,"panic-later")
 v=98
 panic("fresh named defer marker")
}
func main(){normal();crashed();println("continued")}
`
 const expected=`ordinary true
normal-later 20 2 false false
second true
ordinary true
normal-earlier 17 1 true false
second true
ordinary true
panic-later 40 4 false true
second true
ordinary true
panic-earlier 31 3 true false
second true
continued
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-named-deferred-recover-native",source,"",expected)
}
