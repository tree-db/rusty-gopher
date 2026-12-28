package compiler

import "testing"

// Distinct canonical stock strings.Cut source-first acceptance probe.
// Exact ordinary values include raw invalid UTF-8 and a separator
// starting inside a UTF-8 sequence; compare bytes, not rune indices.
func TestTypedIRStockStringsCutFreshSourceFirst(t *testing.T){
 const source=`package main
import "strings"
func row(name,s,sep,wantBefore,wantAfter string,want bool){
    before,after,found:=strings.Cut(s,sep)
    println(name,len(before),len(after),found,before==wantBefore,after==wantAfter,found==want)
}
func split(s,sep string)(string,string,bool){return strings.Cut(s,sep)}
var sampled int
func sample(n int,s string)string{sampled=sampled*10+n;return s}
func main(){
    row("single","key=value","=","key","value",true)
    row("first-repeat","a::b::c","::","a","b::c",true)
    row("absent","whole","?","whole","",false)
    row("empty-sep","abc","","","abc",true)
    row("both-empty","","","","",true)
    row("empty-source","","=","","",false)
    row("leading",":rest",":","","rest",true)
    row("trailing","last:",":","last","",true)
    row("unicode","α☃β☃γ","☃","α","β☃γ",true)
    row("inside-rune","é","\xa9","\xc3","",true)
    row("invalid-bytes","a\xffb\xffc","\xff","a","b\xffc",true)
    row("nul","a\x00z","\x00","a","z",true)
    row("long-needle","abc","abcd","abc","",false)
    a,b,ok:=split("left/right","/")
    println("forward",a,b,ok)
    _,tail,ok:=strings.Cut("direct=tail","=")
    println("partial",tail,ok)
    a,b,ok=strings.Cut(sample(1,"x:y"),sample(2,":"))
    println("sampled",a,b,ok,sampled)
    strings.Cut(sample(3,"ignored"),sample(4,","))
    println("discarded",sampled)
}
`
 const expected=`single 3 5 true true true true
first-repeat 1 4 true true true true
absent 5 0 false true true true
empty-sep 0 3 true true true true
both-empty 0 0 true true true true
empty-source 0 0 false true true true
leading 0 4 true true true true
trailing 4 0 true true true true
unicode 2 7 true true true true
inside-rune 1 0 true true true true
invalid-bytes 1 3 true true true true
nul 1 1 true true true true
long-needle 3 0 false true true true
forward left right true
partial tail true
sampled x y true 12
discarded 1234
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-strings-cut-fresh",func(t *testing.T)string{return source},"",expected)
}
