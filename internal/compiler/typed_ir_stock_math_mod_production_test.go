package compiler

import "testing"

// Independent raw-bit finite/special remainder observations. The
// extreme finite ratios and subnormal divisors exercise actual Go's
// aligned-divisor algorithm against the native Rust remainder.
const typedIRMathModProductionProgram = `package main
import "math"
type ModSample float64
type ModAlias = ModSample
func residual[T ~float64](x,y T)uint64{
    return math.Float64bits(math.Mod(float64(x),float64(y)))
}
func observe(a,b uint64){
    x,y:=math.Float64frombits(a),math.Float64frombits(b)
    println(a,b,math.Float64bits(math.Mod(x,y)),residual[ModAlias](ModSample(x),ModSample(y)))
    math.Mod(x,y)
}
func main(){
    observe(0x0000000000000000,0x4004000000000000)
    observe(0x8000000000000000,0xc004000000000000)
    observe(0x3ff6000000000000,0x0000000000000000)
    observe(0xbff6000000000000,0x8000000000000000)
    observe(0x7ff0000000000000,0x4008000000000000)
    observe(0xfff0000000000000,0x7ff0000000000000)
    observe(0x7ff8000000004c25,0x4004000000000000)
    observe(0xfff000000000d731,0xc004000000000000)
    observe(0x3ff6000000000000,0xfff800000000a9e3)
    observe(0xbff6000000000000,0x7ff00000000071d5)
    observe(0x3ff6a00000000000,0x7ff0000000000000)
    observe(0xc027b00000000000,0xfff0000000000000)
    observe(0x8000000000000000,0x7ff0000000000000)
    observe(0x7ff000000000a215,0xfff800000000c671)
    observe(0x4016000000000000,0x4000000000000000)
    observe(0xc016000000000000,0x4000000000000000)
    observe(0x4016000000000000,0xc000000000000000)
    observe(0xc016000000000000,0xc000000000000000)
    observe(0x3fd9000000000000,0x4006000000000000)
    observe(0xbfd9000000000000,0xc006000000000000)
    observe(0x4028000000000000,0x4008000000000000)
    observe(0xc028000000000000,0xc008000000000000)
    observe(0x4340000000000001,0x4008000000000000)
    observe(0x0000000000000001,0x0000000000000001)
    observe(0x8000000000000001,0x0000000000000001)
    observe(0x0000000000000005,0x0000000000000002)
    observe(0x8000000000000007,0x8000000000000003)
    observe(0x000fffffffffffff,0x0010000000000000)
    observe(0x0010000000000000,0x000fffffffffffff)
    observe(0x8010000000000000,0x0000000000000003)
    observe(0x7fefffffffffffff,0x0000000000000001)
    observe(0x7fefffffffffffff,0x0000000000000003)
    observe(0xffefffffffffffff,0x8000000000000005)
    observe(0x7fefffffffffffff,0x0010000000000003)
    observe(0xffefffffffffffff,0x3fd5555555555555)
    observe(0x3ff0000000000001,0x3ff0000000000000)
    observe(0x3fefffffffffffff,0x3ff0000000000000)
    observe(0x3fd3333333333333,0x3fb999999999999a)
    observe(0x7fd0000000000001,0x000730d67819e8d2)
    observe(0x8010000000000001,0x0010000000000000)
}
`

func TestTypedIRMathModProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-mod-native",typedIRMathModProductionProgram,40)
}
