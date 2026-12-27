package compiler

import "testing"

// Fresh maintained direct scalar comparable parity. Raw strings are
// Go value bytes, not calls to the strings package. Float equality
// here is deliberately not the ordered comparator's NaN equivalence.
const typedIRSlicesComparableLinearParityProgram=`package main
import (
    "math"
    "slices"
)
type Sequence uint64
type Sequences []Sequence
type Text string
type Texts []Text
type Scalar interface{~uint64|~int32|~float64|~float32|~string|~bool|~uintptr}
func lookup[S ~[]T,T Scalar](data S,target T)(int,bool){
    return slices.Index(data,target),slices.Contains(data,target)
}
func output(tag,n int,nilInput bool,i int,b bool,j int,c bool){println(tag,n,nilInput,i,b,j,c)}
func seqs(tag int,data Sequences,target Sequence){
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func runes(tag int,data []rune,target rune){
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func doubles(tag int,data []float64,bits uint64){
    target:=math.Float64frombits(bits)
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func singles(tag int,data []float32,bits uint32){
    target:=math.Float32frombits(bits)
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func stringsValue(tag int,data []string,target string){
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func namedStrings(tag int,data Texts,target Text){
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func flags(tag int,data []bool,target bool){
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func words(tag int,data []uintptr,target uintptr){
    i,b:=slices.Index(data,target),slices.Contains(data,target)
    j,c:=lookup(data,target)
    output(tag,len(data),data==nil,i,b,j,c)
    slices.Index(data,target);slices.Contains(data,target)
}
func main(){
    ids:=Sequences{2,9,9,15}
    seqs(1,ids,9)
    seqs(2,ids,2)
    seqs(3,ids,15)
    seqs(4,ids,10)
    backing:=Sequences{1,2,9,9,15,21}
    seqs(5,backing[2:5],9)
    var nilSeq Sequences
    seqs(6,nilSeq,9)
    seqs(7,Sequences{},9)

    r:=[]rune{65,65533,65533,0x10ffff}
    runes(8,r,65533)
    runes(9,r,0x10ffff)
    runes(10,r,66)

    f:=[]float64{
        math.Float64frombits(0xfff8000000000213),
        math.Float64frombits(0x7ff000000000004d),
        math.Float64frombits(0x8000000000000000),
        math.Float64frombits(0x0000000000000000),
        math.Float64frombits(0x7ff0000000000000),
        math.Float64frombits(0xfff0000000000000),
        1.0,1.0,math.Float64frombits(0x0000000000000001),
    }
    doubles(11,f,0xfff8000000000213)
    doubles(12,f,0x7ff000000000004d)
    doubles(13,f,0x0000000000000000)
    doubles(14,f,0x8000000000000000)
    doubles(15,f,0x7ff0000000000000)
    doubles(16,f,0x3ff0000000000000)
    doubles(17,f,0x0000000000000001)

    g:=[]float32{math.Float32frombits(0x7fc00205),math.Float32frombits(0x80000000),math.Float32frombits(0x00000000),math.Float32frombits(0x7f800000),math.Float32frombits(0x00000001)}
    singles(18,g,0x7fc00205)
    singles(19,g,0x00000000)
    singles(20,g,0x7f800000)
    singles(21,g,0x80000001)

    raw:=[]string{"","\xff\x00a","\xff\x00a","a\x00b"}
    stringsValue(22,raw,"\xff\x00a")
    stringsValue(23,raw,"\xff\x00")
    stringsValue(24,raw,"")
    names:=Texts{"outside","\xfe\x00a","\xfe\x00a","tail"}
    view:=names[1:3]
    namedStrings(25,view,"\xfe\x00a")
    namedStrings(26,view,"outside")
    namedStrings(27,view,"\xfe\x00")

    flags(28,[]bool{true,false,true},true)
    flags(29,[]bool{true,false,true},false)
    large:=[]uintptr{1,0x8000000000000000,0x8000000000000000,0xffffffffffffffff}
    words(30,large,0x8000000000000000)
    words(31,large,0xffffffffffffffff)
    words(32,large,0x8000000000000001)
}
`

func TestTypedIRSlicesComparableIndexContainsProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-comparable-linear-search-native",typedIRSlicesComparableLinearParityProgram,32)
}
