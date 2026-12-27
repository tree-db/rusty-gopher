package compiler

import "testing"

// First distinct native and Go-free Rust witness for the sealed
// canonical byte Index in the scalar named recovery transaction.
func TestTypedIRRecoverCanonicalIndexFreshNativeParity(t *testing.T){
 const source=`package main
import "strings"
func ordinary(){println("ordinary",recover()==nil)}
func sample(label,hay,needle string){
 ordinary()
 first:=recover()
 println(label,strings.Index(hay,needle),first!=nil)
 println("again",recover()==nil)
}
func normal(){
 hay:="a\x00\xffb"
 defer sample("normal-first",hay,"\xff")
 hay="later"
 defer sample("normal-last",hay,"")
 hay="changed"
}
func crashed(){
 hay:="abc"
 defer sample("panic-first",hay,"too long")
 hay="\xffx\xff"
 defer sample("panic-last",hay,"\xff")
 hay="changed"
 panic("fresh canonical recovery")
}
func main(){normal();crashed();println("continued",strings.Index("abc","z"))}
`
 const expected=`ordinary true
normal-last 0 false
again true
ordinary true
normal-first 2 false
again true
ordinary true
panic-last 0 true
again true
ordinary true
panic-first -1 false
again true
continued -1
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-canonical-index-recover-native",source,"",expected)
}
