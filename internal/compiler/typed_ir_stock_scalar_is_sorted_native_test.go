package compiler

import "testing"

// Fresh maintained IsSorted parity: direct and generic boolean results
// on the same descriptor, plus valid discarded direct calls. Inputs
// expose raw byte strings and ordered float corner cases, including
// view-relative bounds that exclude unsorted outside values.
const typedIRDirectScalarIsSortedParityProgram=`package main
import("slices";"math")
type ReachabilityField string
type Fields []ReachabilityField
type Ordinal int64
type Ordinals []Ordinal
type Token uintptr
type Tokens []Token
type Ordered interface{~uint64|~int64|~uintptr|~string|~float32|~float64}
func genericSorted[S ~[]E,E Ordered](x S)bool{return slices.IsSorted(x)}
func fieldsRow(tag int,x Fields){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func rawRow(tag int,x []string){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func numbersRow(tag int,x []uint64){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func ordinalsRow(tag int,x Ordinals){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func wordRow(tag int,x Tokens){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func floatsRow(tag int,x []float64){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func floats32Row(tag int,x []float32){
    println(tag,len(x),cap(x),x==nil,slices.IsSorted(x),genericSorted(x))
    slices.IsSorted(x)
}
func main(){
    var absent Fields
    fieldsRow(1,absent)
    fieldsRow(2,Fields{})
    fieldsRow(3,Fields{"\xff"})
    fieldsRow(4,Fields{"\x00","a","\xff","\xff\x00"})
    fieldsRow(5,Fields{"\xff","\x00","a"})
    backing:=Fields{"z","a","b","b","a"}
    fieldsRow(6,backing[1:4])
    rawRow(7,[]string{"a","a\x00","\xff"})
    rawRow(8,[]string{"a\x00","a"})
    numbersRow(9,[]uint64{0,9223372036854775808,18446744073709551615,18446744073709551615})
    numbersRow(10,[]uint64{9223372036854775808,7})
    numericBacking:=[]uint64{3,1,2,2,0}
    numbersRow(11,numericBacking[1:4])
    ordinalsRow(12,Ordinals{-9223372036854775808,-2,0,9223372036854775807})
    ordinalsRow(13,Ordinals{9223372036854775807,-9223372036854775808})
    wordRow(14,Tokens{0,0x8000000000000000,0xffffffffffffffff})
    wordRow(15,Tokens{0xffffffffffffffff,0x8000000000000000})
    nanA:=math.Float64frombits(0x7ff8000000001234)
    nanB:=math.Float64frombits(0xfff8000000004321)
    negZero:=math.Float64frombits(0x8000000000000000)
    negInf:=math.Float64frombits(0xfff0000000000000)
    posInf:=math.Float64frombits(0x7ff0000000000000)
    floatsRow(16,[]float64{nanA,nanB,negInf,negZero,0,posInf})
    floatsRow(17,[]float64{negInf,0,nanA})
    floatsRow(18,[]float64{0,negZero})
    floatsRow(19,[]float64{nanB,nanA})
    floatsRow(20,[]float64{posInf,negInf})
    nan32:=math.Float32frombits(0x7fc01234)
    negZero32:=math.Float32frombits(0x80000000)
    negInf32:=math.Float32frombits(0xff800000)
    posInf32:=math.Float32frombits(0x7f800000)
    floats32Row(21,[]float32{nan32,nan32,negInf32,negZero32,0,posInf32})
    floats32Row(22,[]float32{0,nan32})
}
`

func TestTypedIRDirectScalarIsSortedProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-scalar-is-sorted-native",typedIRDirectScalarIsSortedParityProgram,22)
}
