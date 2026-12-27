package compiler

import "testing"

// First distinct native and Go-free Rust parity witness for the
// checked immutable global slice index panic marker. The actual
// ordinary generated descriptor supplies the length. Only recovery
// nilness is observed; no dynamic error value/traceback claim.
func TestTypedIRRecoverSliceIndexFreshNativeParity(t *testing.T){
 const source=`package main
var observed=make([]int,3)
func ordinary(){println("ordinary",recover()==nil)}
func observe(label string,i int){
 ordinary()
 first:=recover()
 println(label,i,first!=nil)
 println("again",recover()==nil)
}
func index(i int){
 defer observe("earlier",i)
 defer observe("later",i)
 println("read",i,observed[i])
}
func main(){
 index(0);println("after",0)
 index(2);println("after",2)
 index(-1);println("after",-1)
 index(3);println("after",3)
 println("continued")
}
`
 const expected=`read 0 0
ordinary true
later 0 false
again true
ordinary true
earlier 0 false
again true
after 0
read 2 0
ordinary true
later 2 false
again true
ordinary true
earlier 2 false
again true
after 2
ordinary true
later -1 true
again true
ordinary true
earlier -1 false
again true
after -1
ordinary true
later 3 true
again true
ordinary true
earlier 3 false
again true
after 3
continued
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-slice-index-recover-native",source,"",expected)
}
