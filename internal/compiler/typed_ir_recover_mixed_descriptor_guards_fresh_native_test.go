package compiler

import "testing"

// Fresh whole-program native and Go-free Rust debug/release parity for the
// distinct checked index/view composition. Both direct observations sample
// the actual read-only descriptor in source order. The first failing trap
// must stop the body at that point; deferred recovery is consumed once.
func TestTypedIRRecoverMixedDescriptorGuardsFreshNative(t *testing.T){
 t.Run("canonical_stock_and_two_argument_initializer",func(t *testing.T){
 const source=`package main
import "strings"
var data=make([]byte,4)
func observe(tag int,s string){first:=recover();println("defer",tag,strings.Index(s,"x"),first!=nil,recover()==nil)}
func indexFirst(tag,i,lo,hi int,s string){
 defer observe(tag,s)
 println("index",tag,data[i])
 println("view",tag,len(data[lo:hi]))
 println("body",tag)
}
func viewFirst(tag,lo,hi,i int,s string){
 defer observe(tag,s)
 println("view",tag,len(data[lo:hi]))
 println("index",tag,data[i])
 println("body",tag)
}
func main(){
 indexFirst(1,1,1,3,"ax");println("after",1)
 indexFirst(2,4,0,2,"xxx");println("after",2)
 indexFirst(3,0,2,1,"z");println("after",3)
 viewFirst(4,0,4,3,"x");println("after",4)
 viewFirst(5,-1,3,1,"");println("after",5)
 viewFirst(6,0,1,-1,"ax");println("after",6)
 indexFirst(7,0,0,5,"x");println("after",7)
 viewFirst(8,4,4,0,"z");println("after",8)
 println("stock",strings.Index("zzx","x"),strings.Index("abc",""),strings.Index("abc","z"))
}
`
 const expected=`index 1 0
view 1 2
body 1
defer 1 1 false true
after 1
defer 2 0 true true
after 2
index 3 0
defer 3 -1 true true
after 3
view 4 4
index 4 0
body 4
defer 4 0 false true
after 4
defer 5 -1 true true
after 5
view 6 1
defer 6 1 true true
after 6
index 7 0
defer 7 0 true true
after 7
view 8 0
index 8 0
body 8
defer 8 -1 false true
after 8
stock 2 0 -1
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/recover-mixed-stock-init-native",source,"",expected)
 })
 t.Run("local_two_argument_initializer_without_stock",func(t *testing.T){
 const source=`package main
var data=make([]int,3)
func observe(tag int){first:=recover();println("defer",tag,first!=nil,recover()==nil)}
func combo(tag,i,hi int){defer observe(tag);println("pair",data[i],len(data[:hi]))}
func main(){
 combo(1,0,3);println("after",1)
 combo(2,3,1);println("after",2)
 combo(3,0,4);println("after",3)
 combo(4,2,0);println("after",4)
}
`
 const expected=`pair 0 3
defer 1 false true
after 1
defer 2 true true
after 2
defer 3 true true
after 3
pair 0 0
defer 4 false true
after 4
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/recover-mixed-local-native",source,"",expected)
 })
}
