package compiler

import "testing"

// First fresh raw-byte runtime witness for the independently qualified
// canonical strings.Index source provider. All observations include
// exact lengths and byte offset, including UTF-8 interior bytes and
// invalid sequences that a Unicode/lossy conversion would conflate.
func TestTypedIRStockStringIndexFreshNativeParity(t *testing.T){
    const source=`package main
import "strings"
func observe(tag int,hay,needle string){
    println(tag,len(hay),len(needle),strings.Index(hay,needle))
    strings.Index(hay,needle)
}
func main(){
    observe(1,"","")
    observe(2,"","x")
    observe(3,"abc","")
    observe(4,"abc","abcd")
    observe(5,"ababa","aba")
    observe(6,"zzababa","aba")
    observe(7,"a\x00\xffb\x00\xff","\x00\xff")
    observe(8,"\xff\xfe","\xfe\xff")
    observe(9,"éβé","\xa9\xce")
    view:="ab\xff\xfez"
    observe(10,view[1:4],"\xff\xfe")
    observe(11,view[1:4],"\xff")
    observe(12,"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab","aaaaaaaab")
    observe(13,"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab","aaaaaaaac")
    observe(14,"\x00","\x00")
    observe(15,"\xef\xbf\xbd","\xff")
    observe(16,"\xff","\xef\xbf\xbd")
    observe(17,"foo"+"\x00bar","\x00b")
    observe(18,"\x80\xff\xfe","\x80\xff\xfe")
}
`
    const expected=`1 0 0 0
2 0 1 -1
3 3 0 0
4 3 4 -1
5 5 3 0
6 7 3 2
7 6 2 1
8 2 2 -1
9 6 2 1
10 3 2 1
11 3 1 1
12 41 9 32
13 41 9 -1
14 1 1 0
15 3 1 -1
16 1 3 -1
17 7 2 3
18 3 3 0
`
    typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-string-index-native",source,"",expected)
}
