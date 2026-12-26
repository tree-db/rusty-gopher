package compiler

import "testing"

// Independent production pair for the two new mapped APIs. The raw
// inputs include different payloads and finite rounding thresholds from
// the separate native-only characterization.
const typedIRMathSqrtRoundProductionProgram = `package main
import "math"
type Scalar float64
type ScalarAlias = Scalar
func generic[T ~float64](x T)(uint64,uint64){
    y:=float64(x)
    return math.Float64bits(math.Sqrt(y)),math.Float64bits(math.Round(y))
}
func observe(n uint64){
    x:=math.Float64frombits(n)
    a,b:=generic[ScalarAlias](Scalar(x))
    println(n,math.Float64bits(math.Sqrt(x)),math.Float64bits(math.Round(x)),a,b)
    math.Sqrt(x)
    math.Round(x)
}
func main(){
    rows:=[...]uint64{
        0,0x8000000000000000,0x000000000000003b,0x800000000000003b,
        0x3ff7ffffffffffff,0x3ff8000000000000,0x3ff8000000000001,
        0xbff7ffffffffffff,0xbff8000000000000,0xbff8000000000001,
        0x4004000000000000,0xc004000000000000,
        0x4008000000000000,0x4022000000000000,
        0x432ffffffffffffd,0xc32ffffffffffffd,
        0x4330000000000001,0xc330000000000001,
        0x7ff0000000000000,0xfff0000000000000,
        0x7ff000000000a531,0xfff0000000006d57,
        0x7ff800000001aa73,0xfff80000000009be,
    }
    for _,n:=range rows{observe(n)}
}
`

func TestTypedIRMathSqrtRoundProductionParity(t *testing.T) {
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-sqrt-round-native",typedIRMathSqrtRoundProductionProgram,24)
}
