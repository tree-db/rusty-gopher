package compiler

import "testing"

// First fresh exact native and Go-free Rust parity for checked direct
// two-index slice view. The actual descriptor len=3 and cap=5 differ:
// extending high to four or five is legal, but an omitted high still
// defaults to three. Recover observes nilness only.
func TestTypedIRRecoverSliceViewFreshNativeParity(t *testing.T){
 const source=`package main
var observed=make([]int,3,5)
func ordinary(){println("ordinary",recover()==nil)}
func observe(label string,tag int){
 ordinary()
 first:=recover()
 println(label,tag,first!=nil)
 println("again",recover()==nil)
}
func two(tag,lo,hi int){
 defer observe("earlier",tag)
 defer observe("later",tag)
 println("len",tag,len(observed[lo:hi]))
}
func high(tag,hi int){
 defer observe("earlier",tag)
 defer observe("later",tag)
 println("cap",tag,cap(observed[:hi]))
}
func low(tag,lo int){
 defer observe("earlier",tag)
 defer observe("later",tag)
 println("len",tag,len(observed[lo:]))
}
func all(tag int){
 defer observe("earlier",tag)
 defer observe("later",tag)
 println("cap",tag,cap(observed[:]))
}
func main(){
 two(1,0,4);println("after",1)
 two(2,1,5);println("after",2)
 two(3,-1,3);println("after",3)
 two(4,3,2);println("after",4)
 two(5,0,6);println("after",5)
 two(6,0,-1);println("after",6)
 high(7,4);println("after",7)
 high(8,6);println("after",8)
 low(9,2);println("after",9)
 low(10,4);println("after",10)
 all(11);println("after",11)
 println("continued")
}
`
 const expected=`len 1 4
ordinary true
later 1 false
again true
ordinary true
earlier 1 false
again true
after 1
len 2 4
ordinary true
later 2 false
again true
ordinary true
earlier 2 false
again true
after 2
ordinary true
later 3 true
again true
ordinary true
earlier 3 false
again true
after 3
ordinary true
later 4 true
again true
ordinary true
earlier 4 false
again true
after 4
ordinary true
later 5 true
again true
ordinary true
earlier 5 false
again true
after 5
ordinary true
later 6 true
again true
ordinary true
earlier 6 false
again true
after 6
cap 7 5
ordinary true
later 7 false
again true
ordinary true
earlier 7 false
again true
after 7
ordinary true
later 8 true
again true
ordinary true
earlier 8 false
again true
after 8
len 9 1
ordinary true
later 9 false
again true
ordinary true
earlier 9 false
again true
after 9
ordinary true
later 10 true
again true
ordinary true
earlier 10 false
again true
after 10
cap 11 5
ordinary true
later 11 false
again true
ordinary true
earlier 11 false
again true
after 11
continued
`
 typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-slice-view-recover-native",source,"",expected)
}
