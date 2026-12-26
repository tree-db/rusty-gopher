package compiler

import "testing"

// This independent fixture exercises the command-only stock Math
// mapping through actual emitted Rust, comparing exact IEEE bit patterns
// and predicate results rather than a decimal approximation.
const typedIRMathPureProductionProgram = `package main
import "math"
type Reading float64
func signed[T ~float64](value T,y T) uint64 {
    return math.Float64bits(math.Copysign(float64(value),float64(y)))
}
func observe(n uint64,m uint32,sign int){
    x:=math.Float64frombits(n)
    z:=math.Float32frombits(m)
    a:=math.Abs(x)
    y:=math.Inf(sign)
    println(math.Float64bits(x),math.Float32bits(z),math.Float64bits(a),math.Float64bits(y))
    println(math.IsNaN(x),math.IsInf(x,sign),math.IsInf(x,-1),math.IsInf(x,0),math.IsInf(x,1),math.Signbit(x))
    println(math.Float64bits(math.Copysign(x,y)),math.Float64bits(math.Copysign(y,x)),signed(Reading(x),Reading(y)),math.Float64bits(math.NaN()))
    math.Abs(x)
}
func main(){
    observe(0xfff0000000000359,0xff80a135,1)
    observe(0x7ff800000000e077,0x7fc05a51,-1)
    observe(0x8000000000000000,0x80000000,0)
    observe(0,0,-4)
    observe(0x7ff0000000000000,0x7f800000,7)
    observe(0xfff0000000000000,0xff800000,-9)
    observe(0x0000000000000019,0x00000031,-1)
    observe(0xc12bad6789012345,0x42234657,0)
}
`

func TestTypedIRMathPureProductionParity(t *testing.T) {
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-ieee-native",typedIRMathPureProductionProgram,24)
}
