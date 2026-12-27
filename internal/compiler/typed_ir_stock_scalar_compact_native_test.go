package compiler

import "testing"

// First fresh maintained Compact native/Go-free Rust D/R parity.
// Each mutation row observes returned len/cap/nil and first/last value,
// all six original backing slots, and all four original view slots
// through a preexisting alias after mutation. The two sentinels and
// exact removed-tail zero stay visible. No expected results in input.
const typedIRDirectScalarCompactParityProgram=`package main
import("slices";"math")
type FileID uint32
type IDs []FileID
type Signed int64
type Signeds []Signed
type Token uintptr
type Tokens []Token
type Label string
type Labels []Label
func genericCompact[S ~[]E,E comparable](x S) S {return slices.Compact(x)}
func code(s string)uint64{
    value:=uint64(len(s))
    for i:=0;i<len(s);i++{value=value*257+uint64(s[i])+1}
    return value
}
func idsRow(tag int,data IDs,generic bool){
    view:=data[1:5]
    alias:=view
    result:=view
    if generic{result=genericCompact(alias)}else{result=slices.Compact(view)}
    println(tag,len(result),cap(result),result==nil,data[0],data[1],data[2],data[3],data[4],data[5],alias[0],alias[1],alias[2],alias[3],result[0],result[len(result)-1])
}
func signedRow(tag int,data Signeds,generic bool){
    view:=data[1:5]
    alias:=view
    result:=view
    if generic{result=genericCompact(alias)}else{result=slices.Compact(view)}
    println(tag,len(result),cap(result),result==nil,data[0],data[1],data[2],data[3],data[4],data[5],alias[0],alias[1],alias[2],alias[3],result[0],result[len(result)-1])
}
func wordRow(tag int,data Tokens,generic bool){
    view:=data[1:5]
    alias:=view
    result:=view
    if generic{result=genericCompact(alias)}else{result=slices.Compact(view)}
    println(tag,len(result),cap(result),result==nil,data[0],data[1],data[2],data[3],data[4],data[5],alias[0],alias[1],alias[2],alias[3],result[0],result[len(result)-1])
}
func labelRow(tag int,data Labels,generic bool){
    view:=data[1:5]
    alias:=view
    result:=view
    if generic{result=genericCompact(alias)}else{result=slices.Compact(view)}
    println(tag,len(result),cap(result),result==nil,code(string(data[0])),code(string(data[1])),code(string(data[2])),code(string(data[3])),code(string(data[4])),code(string(data[5])),code(string(alias[0])),code(string(alias[1])),code(string(alias[2])),code(string(alias[3])),code(string(result[0])),code(string(result[len(result)-1])))
}
func floatRow(tag int,data []float64,generic bool){
    view:=data[1:5]
    alias:=view
    result:=view
    if generic{result=genericCompact(alias)}else{result=slices.Compact(view)}
    println(tag,len(result),cap(result),result==nil,math.Float64bits(data[0]),math.Float64bits(data[1]),math.Float64bits(data[2]),math.Float64bits(data[3]),math.Float64bits(data[4]),math.Float64bits(data[5]),math.Float64bits(alias[0]),math.Float64bits(alias[1]),math.Float64bits(alias[2]),math.Float64bits(alias[3]),math.Float64bits(result[0]),math.Float64bits(result[len(result)-1]))
}
func booleanRow(tag int,data []bool,generic bool){
    view:=data[1:5]
    alias:=view
    result:=view
    if generic{result=genericCompact(alias)}else{result=slices.Compact(view)}
    println(tag,len(result),cap(result),result==nil,data[0],data[1],data[2],data[3],data[4],data[5],alias[0],alias[1],alias[2],alias[3],result[0],result[len(result)-1])
}
func main(){
    var absent IDs
    a:=slices.Compact(absent)
    println(1,len(a),cap(a),a==nil)
    b:=genericCompact(absent)
    println(2,len(b),cap(b),b==nil)
    c:=slices.Compact(IDs{})
    println(3,len(c),cap(c),c==nil)
    d:=genericCompact(IDs{})
    println(4,len(d),cap(d),d==nil)
    idsRow(5,IDs{91,7,7,9,9,81},false)
    idsRow(6,IDs{91,7,7,9,9,81},true)
    idsRow(7,IDs{92,7,9,7,9,82},false)
    idsRow(8,IDs{92,7,9,7,9,82},true)
    idsRow(9,IDs{93,7,7,7,7,83},false)
    idsRow(10,IDs{93,7,7,7,7,83},true)
    signedRow(11,Signeds{-91,-9223372036854775808,-9223372036854775808,9223372036854775807,9223372036854775807,-81},false)
    signedRow(12,Signeds{-91,-9223372036854775808,-9223372036854775808,9223372036854775807,9223372036854775807,-81},true)
    wordRow(13,Tokens{51,0x8000000000000000,0x8000000000000000,0xffffffffffffffff,0xffffffffffffffff,61},false)
    wordRow(14,Tokens{51,0x8000000000000000,0x8000000000000000,0xffffffffffffffff,0xffffffffffffffff,61},true)
    labelRow(15,Labels{"L","\xff\x00","\xff\x00","\x00","","R"},false)
    labelRow(16,Labels{"L","\xff\x00","\xff\x00","\x00","","R"},true)
    booleanRow(17,[]bool{false,true,true,false,false,true},false)
    booleanRow(18,[]bool{false,true,true,false,false,true},true)
    floatRow(19,[]float64{53,math.Float64frombits(0x8000000000000000),math.Float64frombits(0),math.Float64frombits(0xfff8000000001234),math.Float64frombits(0xfff8000000001234),63},false)
    floatRow(20,[]float64{53,math.Float64frombits(0x8000000000000000),math.Float64frombits(0),math.Float64frombits(0xfff8000000001234),math.Float64frombits(0xfff8000000001234),63},true)
}
`

func TestTypedIRDirectScalarCompactProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-scalar-compact-native",typedIRDirectScalarCompactParityProgram,20)
}
