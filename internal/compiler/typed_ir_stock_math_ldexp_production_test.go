package compiler

import "testing"

// Independent raw-bit scaling observations, including signed wrapping
// exponent additions and denormal rounding boundaries.
const typedIRMathLdexpProductionProgram = `package main
import "math"
type ScaleSample float64
type ScaleAlias = ScaleSample
func scaled[T ~float64](x T,e int)uint64 {
    return math.Float64bits(math.Ldexp(float64(x),e))
}
func observe(bits uint64,e int){
    x:=math.Float64frombits(bits)
    println(bits,e,math.Float64bits(math.Ldexp(x,e)),scaled[ScaleAlias](ScaleSample(x),e))
    math.Ldexp(x,e)
}
func main(){
    observe(0x0000000000000000,-9223372036854775808)
    observe(0x8000000000000000,-1075)
    observe(0x7ff0000000000000,9223372036854775807)
    observe(0xfff0000000000000,-9223372036854775808)
    observe(0x7ff80000000d1a7b,-1200)
    observe(0xfff8000000008c35,7)
    observe(0x7ff00000000093a1,1024)
    observe(0xfff000000000b723,-1075)
    observe(0x0000000000000001,0)
    observe(0x8000000000000001,1)
    observe(0x000fffffffffffff,1)
    observe(0x800fffffffffffff,-1)
    observe(0x0010000000000000,-1)
    observe(0x8010000000000000,-53)
    observe(0x0010000000000001,-53)
    observe(0x8010000000000001,-53)
    observe(0x3ff0000000000000,-1075)
    observe(0x3ff8000000000000,-1075)
    observe(0xbff0000000000000,-1075)
    observe(0xbff8000000000000,-1075)
    observe(0x3ff0000000000000,1023)
    observe(0x3fffffffffffffff,1023)
    observe(0x3ff0000000000000,1024)
    observe(0xbff4000000000000,1024)
    observe(0x7fefffffffffffff,-1)
    observe(0xffefffffffffffff,1)
    observe(0x3fd4c00000000000,-14)
    observe(0xc00a000000000000,11)
    observe(0x4000000000000000,9223372036854775807)
    observe(0x3fe0000000000000,-9223372036854775808)
    observe(0x0000000000000001,-9223372036854775808)
    observe(0x8000000000000003,9223372036854775807)
    observe(0x0000000000000001,1074)
    observe(0x8000000000000001,1074)
    observe(0x0000000000000003,-1)
    observe(0x0000000000000005,-1)
}
`

func TestTypedIRMathLdexpProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-ldexp-native",typedIRMathLdexpProductionProgram,36)
}
