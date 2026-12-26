package compiler

import "testing"

// Math Min/Max, unlike the predeclared builtins, give a dominant
// signed infinity precedence over NaN. The raw observations include
// that order in both directions and every signed-zero combination.
const typedIRMathMinMaxProductionProgram = `package main
import "math"
type Sample float64
type SampleAlias = Sample
func generic[T ~float64](x,y T)(uint64,uint64) {
    return math.Float64bits(math.Min(float64(x),float64(y))),math.Float64bits(math.Max(float64(x),float64(y)))
}
func observe(a,b uint64){
    x,y:=math.Float64frombits(a),math.Float64frombits(b)
    lo,hi:=generic[SampleAlias](Sample(x),Sample(y))
    println(a,b,math.Float64bits(math.Min(x,y)),math.Float64bits(math.Max(x,y)),lo,hi)
    math.Min(x,y)
    math.Max(x,y)
}
func main(){
    observe(0,0)
    observe(0x8000000000000000,0x8000000000000000)
    observe(0,0x8000000000000000)
    observe(0x8000000000000000,0)
    observe(0x7ff0000000000000,0xfff0000000007501)
    observe(0x7ff000000000234d,0x7ff0000000000000)
    observe(0xfff0000000000000,0x7ff8000000006241)
    observe(0xfff0000000001d17,0xfff0000000000000)
    observe(0xfff0000000004511,0x4008000000000000)
    observe(0xc013400000000000,0x7ff800000000d03b)
    observe(0x7ff0000000006258,0xfff8000000000e73)
    observe(0x7ff0000000000000,0xfff0000000000000)
    observe(0x000000000000003f,0x8000000000000027)
    observe(0x8000000000000000,0x8000000000000035)
    observe(0x3ff3400000000000,0x3ff3400000000000)
    observe(0xc00b800000000000,0xbfd9000000000000)
    observe(0x7fefffffffffffff,0x7ff0000000000000)
    observe(0xffefffffffffffff,0xfff0000000000000)
}
`

func TestTypedIRMathMinMaxProductionParity(t *testing.T) {
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-min-max-native",typedIRMathMinMaxProductionProgram,18)
}
