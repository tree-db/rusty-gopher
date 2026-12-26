package compiler

import "testing"

// The two directed-adjacency APIs differ from generic C nextafter on
// equal signed zeros: the original Go operand, not its target, survives.
const typedIRMathNextafterProductionProgram = `package main
import "math"
type Wide float64
type WideAlias = Wide
type Narrow float32
type NarrowAlias = Narrow
func generic64[T ~float64](x,y T)uint64 {
    return math.Float64bits(math.Nextafter(float64(x),float64(y)))
}
func generic32[T ~float32](x,y T)uint32 {
    return math.Float32bits(math.Nextafter32(float32(x),float32(y)))
}
func observe(a,b uint64,c,d uint32){
    x,y:=math.Float64frombits(a),math.Float64frombits(b)
    u,v:=math.Float32frombits(c),math.Float32frombits(d)
    println(a,b,math.Float64bits(math.Nextafter(x,y)),generic64[WideAlias](Wide(x),Wide(y)))
    println(c,d,math.Float32bits(math.Nextafter32(u,v)),generic32[NarrowAlias](Narrow(u),Narrow(v)))
    math.Nextafter(x,y)
    math.Nextafter32(u,v)
}
func main(){
    observe(0,0x8000000000000000,0,0x80000000)
    observe(0x8000000000000000,0,0x80000000,0)
    observe(0,0xbff0000000000000,0,0xbf800000)
    observe(0x8000000000000000,0x3ff0000000000000,0x80000000,0x3f800000)
    observe(1,0,1,0)
    observe(0x8000000000000001,0x8000000000000000,0x80000001,0x80000000)
    observe(0x7fefffffffffffff,0x7ff0000000000000,0x7f7fffff,0x7f800000)
    observe(0xffefffffffffffff,0xfff0000000000000,0xff7fffff,0xff800000)
    observe(0x7ff0000000000000,0,0x7f800000,0)
    observe(0xfff0000000000000,0,0xff800000,0)
    observe(0x3ff2000000000000,0x4002000000000000,0x3f900000,0x40100000)
    observe(0xbff2000000000000,0xc002000000000000,0xbf900000,0xc0100000)
    observe(0xc035abc000000000,0xc035abc000000000,0xc1ad5e00,0xc1ad5e00)
    observe(0x7ff800000000b965,0x3ff0000000000000,0x7fc09b65,0x3f800000)
    observe(0x3ff0000000000000,0xfff0000000000873,0x3f800000,0xff800873)
    observe(0xfff0000000009b19,0x7ff8000000003105,0xff809b19,0x7fc03105)
}
`

func TestTypedIRMathNextafterProductionParity(t *testing.T) {
    typedIRNumericProductionParity(t,"example.invalid/ordinary-math-nextafter-native",typedIRMathNextafterProductionProgram,32)
}
