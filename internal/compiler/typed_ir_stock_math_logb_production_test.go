package compiler

import "testing"

// Independent raw-bit binary exponent observations, including the
// subnormal/normal transition and Go's 32-bit Ilogb sentinels.
const typedIRMathLogbProductionProgram = `package main
import "math"
type Sample float64
type SampleAlias = Sample
func generic[T ~float64](x T)(uint64,int) {
    y:=float64(x)
    return math.Float64bits(math.Logb(y)),math.Ilogb(y)
}
func observe(n uint64){
    x:=math.Float64frombits(n)
    a,b:=generic[SampleAlias](Sample(x))
    println(n,math.Float64bits(math.Logb(x)),math.Ilogb(x),a,b)
    math.Logb(x)
    math.Ilogb(x)
}
func main(){
    rows:=[...]uint64{
        0,0x8000000000000000,1,0x8000000000000001,
        0x000000000000004b,0x800000000000009d,
        0x000fffffffffffff,0x800fffffffffffff,
        0x0010000000000000,0x8010000000000000,
        0x0010000000000001,0x0020000000000000,
        0x3fdfffffffffffff,0x3fe0000000000000,
        0x3fefffffffffffff,0x3ff0000000000000,
        0xbff3000000000000,0x4000000000000000,
        0x7fdfffffffffffff,0xffefffffffffffff,
        0x7ff0000000000000,0xfff0000000000000,
        0x7ff8000000004d21,0xfff000000000a719,
        0x7ff00000000020b3,0xfff800000000c511,
    }
    for _,n:=range rows{observe(n)}
}
`

func TestTypedIRMathLogbProductionParity(t *testing.T) {
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-logb-native",typedIRMathLogbProductionProgram,26)
}
