package compiler

import "testing"

// Fresh maintained ordinary runtime parity (source product independently
// qualified on 88f5f2b5). No external expected result is input to the
// compiler; the unchanged hardened helper compares actual native Go
// bytes/status to Go-free generated Rust in both build profiles.
const typedIRNumericBinarySearchParityProgram=`package main
import (
    "math"
    "slices"
)
type Ordinal int16
type Ordinals []Ordinal
type Measure32 float32
type Scalar interface{~uint32|~int16|~uint64|~float32|~float64}
func lookup[S ~[]T,T Scalar](x S,target T)(int,bool){return slices.BinarySearch(x,target)}
func emit(tag,n int,nilInput bool,i int,found bool,j int,genericFound bool){
    println(tag,n,nilInput,i,found,j,genericFound)
}
func fileIDs(tag int,x []uint32,target uint32){
    i,b:=slices.BinarySearch(x,target)
    j,c:=lookup(x,target)
    emit(tag,len(x),x==nil,i,b,j,c)
    slices.BinarySearch(x,target)
}
func ordinals(tag int,x Ordinals,target Ordinal){
    i,b:=slices.BinarySearch[Ordinals,Ordinal](x,target)
    j,c:=lookup(x,target)
    emit(tag,len(x),x==nil,i,b,j,c)
    slices.BinarySearch(x,target)
}
func highIDs(tag int,x []uint64,target uint64){
    i,b:=slices.BinarySearch(x,target)
    j,c:=lookup(x,target)
    emit(tag,len(x),x==nil,i,b,j,c)
    slices.BinarySearch(x,target)
}
func f64(tag int,x []float64,target uint64){
    t:=math.Float64frombits(target)
    i,b:=slices.BinarySearch(x,t)
    j,c:=lookup(x,t)
    emit(tag,len(x),x==nil,i,b,j,c)
    slices.BinarySearch(x,t)
}
func f32(tag int,x []Measure32,target uint32){
    t:=Measure32(math.Float32frombits(target))
    i,b:=slices.BinarySearch(x,t)
    j,c:=lookup(x,t)
    emit(tag,len(x),x==nil,i,b,j,c)
    slices.BinarySearch(x,t)
}
func raw32(bits uint32) Measure32{return Measure32(math.Float32frombits(bits))}
func main(){
    ids:=[]uint32{1,7,7,4294967295}
    fileIDs(1,ids,0)
    fileIDs(2,ids,1)
    fileIDs(3,ids,7)
    fileIDs(4,ids,8)
    fileIDs(5,ids,4294967295)
    var absent []uint32
    fileIDs(6,absent,4)
    fileIDs(7,[]uint32{},4)

    ord:=Ordinals{-32768,-2,-2,5,32767}
    ordinals(8,ord,-32768)
    ordinals(9,ord,-3)
    ordinals(10,ord,-2)
    ordinals(11,ord,6)
    ordinals(12,ord,32767)
    backing:=Ordinals{-30,-4,-4,6,55}
    view:=backing[1:4]
    ordinals(13,view,-4)
    ordinals(14,view,-30)
    ordinals(15,view,55)
    ordinals(16,view,1)

    high:=[]uint64{0,9223372036854775808,9223372036854775808,18446744073709551615}
    highIDs(17,high,0)
    highIDs(18,high,1)
    highIDs(19,high,9223372036854775808)
    highIDs(20,high,9223372036854775809)
    highIDs(21,high,18446744073709551615)

    binary64:=[]float64{
        math.Float64frombits(0xfff8000000000123),
        math.Float64frombits(0x7ff0000000000037),
        math.Float64frombits(0xfff0000000000000),
        -1.0,
        math.Float64frombits(0x8000000000000000),
        math.Float64frombits(0x0000000000000000),
        1.0,
        math.Float64frombits(0x7ff0000000000000),
    }
    f64(22,binary64,0x7ff8000000000442)
    f64(23,binary64,0xfff0000000000055)
    f64(24,binary64,0xfff0000000000000)
    f64(25,binary64,0x8000000000000000)
    f64(26,binary64,0x0000000000000000)
    f64(27,binary64,0x8000000000000001)
    f64(28,binary64,0x0000000000000001)
    f64(29,binary64,0x7ff0000000000000)
    f64(30,binary64,0x4000000000000000)

    binary32:=[]Measure32{
        raw32(0xffc00209),raw32(0x7f800055),raw32(0xff800000),
        -1.0,raw32(0x80000000),raw32(0x00000000),1.0,raw32(0x7f800000),
    }
    f32(31,binary32,0x7fc00177)
    f32(32,binary32,0xff800029)
    f32(33,binary32,0x80000000)
    f32(34,binary32,0x00000000)
    f32(35,binary32,0xff800000)
    f32(36,binary32,0x7f800000)
    f32(37,binary32,0x00000001)
    f32(38,binary32,0x80000001)
}
`

func TestTypedIRNumericBinarySearchProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-numeric-binary-search-native",typedIRNumericBinarySearchParityProgram,38)
}
