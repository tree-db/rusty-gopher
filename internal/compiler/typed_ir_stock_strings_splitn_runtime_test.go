package compiler

import "testing"

// Independent ordinary slice-return observations. The returned mutable
// slice has exact Go nilness, length/capacity and zero spare elements.
// Its own alias and append operations use the actual generated Go backing.
func TestTypedIRStockStringsSplitNProductionParity(t *testing.T){
 const source=`package main
import "strings"
func split(s,sep string,n int)[]string{return strings.SplitN(s,sep,n)}
func row(label,s,sep string,n,capacity int,want []string){
    got:=split(s,sep,n)
    same:=len(got)==len(want)
    if same{
        for i:=0;i<len(got);i++{if got[i]!=want[i]{same=false}}
    }
    println(label,got==nil,len(got),cap(got),same,(got==nil)==(want==nil),cap(got)==capacity)
}
var sampled int
func value(n int,s string)string{sampled=sampled*10+n;return s}
func size(n,k int)int{sampled=sampled*10+n;return k}
func second(a,b string)string{return b}
func main(){
    row("nil","a:b",":",0,0,nil)
    row("non-overlap","aaaa","aa",-1,3,[]string{"","",""})
    row("negative","x:y:z",":",-9,3,[]string{"x","y","z"})
    row("one","x:y:z",":",1,1,[]string{"x:y:z"})
    row("remainder","x:y:z",":",2,2,[]string{"x","y:z"})
    row("clamp","z","q",900,2,[]string{"z"})
    row("spare","a::b","::",7,5,[]string{"a","b"})
    row("boundary",":x:",":",-1,3,[]string{"","x",""})
    row("empty","",":",5,1,[]string{""})
    row("empty-non-nil","","",-2,0,[]string{})
    row("empty-nil","","",0,0,nil)
    row("unicode","😀\xffa","",-1,3,[]string{"😀","\xff","a"})
    row("rune-remainder","😀\xffa","",2,2,[]string{"😀","\xffa"})
    row("rune-one","😀\xffa","",1,1,[]string{"😀\xffa"})
    row("malformed","\xe2\x82x","",-1,3,[]string{"\xe2","\x82","x"})
    row("inside-rune","界\xff","\x95",-1,2,[]string{"\xe7","\x8c\xff"})
    a:=strings.SplitN("q:r",":",8)
    all:=a[:cap(a)]
    println("spare-zero",len(all),all[2]=="",all[3]=="")
    a[0]="new"
    b:=append(a,"added")
    println("alias",len(b),cap(b),all[0],all[2],all[3]=="")
    c:=append(b,"full","beyond")
    c[0]="new-backing"
    println("growth",len(c),c[0],b[0],all[2])
    got:=strings.SplitN(second(value(1,"ignored"),value(2,"a|b|c")),value(3,"|"),size(4,2))
    println("sampled",got[0],got[1],sampled)
    strings.SplitN(value(5,"unused"),value(6,"!"),size(7,0))
    println("discarded",sampled)
    left,right,found:=strings.Cut("a:b",":")
    println("mixed",left,right,found,strings.Index("a:b",":"))
}
`
 const expected=`nil true 0 0 true true true
non-overlap false 3 3 true true true
negative false 3 3 true true true
one false 1 1 true true true
remainder false 2 2 true true true
clamp false 1 2 true true true
spare false 2 5 true true true
boundary false 3 3 true true true
empty false 1 1 true true true
empty-non-nil false 0 0 true true true
empty-nil true 0 0 true true true
unicode false 3 3 true true true
rune-remainder false 2 2 true true true
rune-one false 1 1 true true true
malformed false 3 3 true true true
inside-rune false 2 2 true true true
spare-zero 4 true true
alias 3 4 new added true
growth 5 new-backing new added
sampled a b|c 1234
discarded 1234567
mixed a b true 1
`
 typedIRNumericProductionParityExactHeapSourceFirst(t,"example.invalid/ordinary-stock-strings-splitn-exact-parity",func(t *testing.T)string{return source},"",expected)
}
