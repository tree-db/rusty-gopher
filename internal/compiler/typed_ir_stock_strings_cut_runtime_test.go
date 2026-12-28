package compiler

import "testing"

// Independent first-match raw byte semantics and actual tuple use. No
// UTF-8 repair or comparison of only printable decoded strings.
func TestTypedIRStockStringsCutProductionParity(t *testing.T){
 const source=`package main
import "strings"
func split(s,sep string)(string,string,bool){return strings.Cut(s,sep)}
func row(name,s,sep,left,right string,want bool){
    a,b,ok:=split(s,sep)
    println(name,len(a),len(b),ok,a==left,b==right,ok==want)
}
var sampled int
func record(n int,s string)string{sampled=sampled*10+n;return s}
func selectText(a,b string)string{return b}
func main(){
    row("assignment","abc=123","=","abc","123",true)
    row("first","one||two||three","||","one","two||three",true)
    row("overlap","aaaaa","aaa","","aa",true)
    row("missing","untouched","/","untouched","",false)
    row("empty-separator","rest","","","rest",true)
    row("empty-both","","","","",true)
    row("empty-input","","?","","",false)
    row("leading","--abc","--","","abc",true)
    row("trailing","abc--","--","abc","",true)
    row("nonascii","x日本y日本z","日本","x","y日本z",true)
    row("mid-rune","界","\x95","\xe7","\x8c",true)
    row("invalid","\xff\xfeA\xff\xfeB","\xff\xfe","","A\xff\xfeB",true)
    row("nul","ab\x00c\x00","\x00","ab","c\x00",true)
    row("longer","a","aa","a","",false)
    a,b,ok:=strings.Cut(selectText(record(1,"ignored"),record(2,"left/right")),record(3,"/"))
    println("nested",a,b,ok,sampled)
    _,tail,ok:=strings.Cut("key:tail",":")
    println("partial",tail,ok)
    strings.Cut(record(4,"ignore"),record(5,"?"))
    println("discarded",sampled)
    p,q,yes:=strings.Cut("\xffa\x00b","\x00")
    left,right:=[]byte(p),[]byte(q)
    println("raw-slices",len(left),int(left[0]),int(left[1]),len(right),int(right[0]),yes)
    println("mixed-index",strings.Index("one||two","||"))
}
`
 const expected=`assignment 3 3 true true true true
first 3 10 true true true true
overlap 0 2 true true true true
missing 9 0 false true true true
empty-separator 0 4 true true true true
empty-both 0 0 true true true true
empty-input 0 0 false true true true
leading 0 3 true true true true
trailing 3 0 true true true true
nonascii 1 8 true true true true
mid-rune 1 1 true true true true
invalid 0 4 true true true true
nul 2 2 true true true true
longer 1 0 false true true true
nested left right true 123
partial tail true
discarded 12345
raw-slices 2 255 97 1 98 true
mixed-index 3
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-strings-cut-exact-parity",func(t *testing.T)string{return source},"",expected)
}
