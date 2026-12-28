package compiler

import "testing"

// Independent source-first ordinary stock slice-return boundary. Exact
// contents, nilness, length, capacity, mutation and backing aliasing,
// including raw invalid UTF-8 and an empty separator.
func TestTypedIRStockStringsSplitNFreshSourceFirst(t *testing.T){
 const source=`package main
import "strings"
func check(label,text,sep string,n,wcap int,want []string){
    got:=strings.SplitN(text,sep,n)
    equal:=len(got)==len(want)
    if equal{
        for i:=0;i<len(want);i++{if got[i]!=want[i]{equal=false}}
    }
    println(label,got==nil,len(got),cap(got),equal,(got==nil)==(want==nil),cap(got)==wcap)
}
var sampled int
func text(n int,s string)string{sampled=sampled*10+n;return s}
func count(n,value int)int{sampled=sampled*10+n;return value}
func main(){
    check("zero","a,b",",",0,0,nil)
    check("all","a,b,,c",",",-1,4,[]string{"a","b","","c"})
    check("negative","a,b",",",-7,2,[]string{"a","b"})
    check("one","a,b,c",",",1,1,[]string{"a,b,c"})
    check("remainder","a,b,c",",",2,2,[]string{"a","b,c"})
    check("cap-clamp","a",",",999,2,[]string{"a"})
    check("spare-cap","a,b",",",999,4,[]string{"a","b"})
    check("leading-trailing",",a,",",",-1,3,[]string{"","a",""})
    check("empty-input","","/",-1,1,[]string{""})
    check("empty-both","","",-1,0,[]string{})
    check("empty-zero","","",0,0,nil)
    check("utf8-all","a\xff界\xfez","",-1,5,[]string{"a","\xff","界","\xfe","z"})
    check("utf8-remainder","a\xff界\xfez","",3,3,[]string{"a","\xff","界\xfez"})
    check("inside-rune","é\xffa","\xa9",-1,2,[]string{"\xc3","\xffa"})
    a:=strings.SplitN("a,b",",",9)
    full:=a[:cap(a)]
    println("zero-spare",len(full),full[2]=="",full[3]=="")
    a[0]="changed"
    b:=append(a,"tail")
    println("alias",len(b),cap(b),full[0],full[2],full[3]=="")
    got:=strings.SplitN(text(1,"x:y:z"),text(2,":"),count(3,2))
    println("sampled",got[0],got[1],sampled)
    strings.SplitN(text(4,"unused"),text(5,":"),count(6,1))
    println("discarded",sampled)
}
`
 const expected=`zero true 0 0 true true true
all false 4 4 true true true
negative false 2 2 true true true
one false 1 1 true true true
remainder false 2 2 true true true
cap-clamp false 1 2 true true true
spare-cap false 2 4 true true true
leading-trailing false 3 3 true true true
empty-input false 1 1 true true true
empty-both false 0 0 true true true
empty-zero true 0 0 true true true
utf8-all false 5 5 true true true
utf8-remainder false 3 3 true true true
inside-rune false 2 2 true true true
zero-spare 4 true true
alias 3 4 changed tail true
sampled x y:z 123
discarded 123456
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-strings-splitn-fresh",func(t *testing.T)string{return source},"",expected)
}
