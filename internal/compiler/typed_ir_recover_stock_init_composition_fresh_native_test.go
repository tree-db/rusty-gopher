package compiler

import "testing"

// Distinct full ordinary programs using the two previously source-qualified
// compositions. Actual original Go and generated Go-free Rust debug/release
// must agree byte-for-byte, including the checked recovery ordering and
// live canonical stock scans on both the main and deferred paths.
func TestTypedIRRecoverStockAndDescriptorInitializerFreshNative(t *testing.T){
 const shared=`package main
import "strings"
func observe(tag int,s string){
 first:=recover()
 println("defer",tag,strings.Index(s,"x"),first!=nil,recover()==nil)
}
`
 t.Run("direct_index",func(t *testing.T){
 const body=`
var buffer=make([]byte,4)
func probe(tag,i int,s string){
 defer observe(tag,s)
 println("index",tag,buffer[i])
}
func main(){
 probe(1,0,"ax");println("after",1)
 probe(2,3,"xxx");println("after",2)
 probe(3,4,"zzz");println("after",3)
 probe(4,-1,"x");println("after",4)
 println("stock",strings.Index("zzx","x"),strings.Index("abc",""),strings.Index("abc","z"))
}
`
 const expected=`index 1 0
defer 1 1 false true
after 1
index 2 0
defer 2 0 false true
after 2
defer 3 -1 true true
after 3
defer 4 0 true true
after 4
stock 2 0 -1
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/recover-stock-init-index-native",shared+body,"",expected)
 })
 t.Run("direct_view_observation",func(t *testing.T){
 const body=`
var buffer=make([]byte,4,7)
func length(tag,low,high int,s string){
 defer observe(tag,s)
 println("len",tag,len(buffer[low:high]))
}
func capacity(tag,high int,s string){
 defer observe(tag,s)
 println("cap",tag,cap(buffer[:high]))
}
func main(){
 length(1,1,6,"ax");println("after",1)
 length(2,7,7,"xxx");println("after",2)
 length(3,0,8,"zzz");println("after",3)
 length(4,-1,4,"x");println("after",4)
 length(5,5,4,"z");println("after",5)
 capacity(6,7,"xx");println("after",6)
 capacity(7,-1,"");println("after",7)
 println("stock",strings.Index("zzx","x"),strings.Index("abc",""),strings.Index("abc","z"))
}
`
 const expected=`len 1 5
defer 1 1 false true
after 1
len 2 0
defer 2 0 false true
after 2
defer 3 -1 true true
after 3
defer 4 0 true true
after 4
defer 5 -1 true true
after 5
cap 6 7
defer 6 0 false true
after 6
defer 7 -1 true true
after 7
stock 2 0 -1
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/recover-stock-init-view-native",shared+body,"",expected)
 })
}
