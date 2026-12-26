package main

import "math"

type Value float64
type ValueAlias = Value
func bitsOf[T ~float64](v T)uint64{return math.Float64bits(float64(v))}
func measure(raw uint64,narrow uint32,signSource uint64,k int){
    f:=math.Float64frombits(raw)
    g:=math.Float32frombits(narrow)
    s:=math.Float64frombits(signSource)
    println(math.Float64bits(f),math.Float32bits(g),math.IsNaN(f),math.IsInf(f,0),math.IsInf(f,1),math.IsInf(f,-1),math.Signbit(f))
    println(math.Float64bits(math.Abs(f)),math.Float64bits(math.Copysign(f,s)),math.Float64bits(math.Inf(k)),math.Float64bits(math.NaN()),bitsOf[ValueAlias](Value(f)))
    math.Abs(f)
}
func main(){
    measure(0x0000000000000000,0x00000000,0x8000000000000000,0)
    measure(0x8000000000000000,0x80000000,0x0000000000000000,1)
    measure(0x7ff0000000000000,0x7f800000,0x8000000000000000,-1)
    measure(0xfff0000000000000,0xff800000,0x0000000000000000,0)
    measure(0x7ff800000000019a,0x7fc000a1,0xfff8000000000111,17)
    measure(0xfff0000000000123,0xff800013,0x7ff0000000000001,-17)
    measure(0x0000000000000001,0x80000001,0x8000000000000000,2)
    measure(0x7fefffffffffffff,0x7f7fffff,0x0000000000000000,-2)
}
