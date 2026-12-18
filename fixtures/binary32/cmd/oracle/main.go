package main

import (
	"bin32.test"
	"fmt"
	"math"
)

func norm32(f float32) uint32 {
	if f != f {
		return 0x7fc00000
	}
	return math.Float32bits(f)
}
func norm64(f float64) uint64 {
	if f != f {
		return 0x7ff8000000000000
	}
	return math.Float64bits(f)
}
func main() {
	cases := []uint64{0, 1, 0x8000000000000000, 0x7ff8000000000001, 0x7ff0000000000001, 0xfff0000000000001, 0x7ff0000000000000, 0xfff0000000000000}
	for _, x := range []float64{0x1p-150, 0x1p-149, 0x1p-126, 0x1.000001p0, 0x1.fffffep127, 0x1.ffffffp127, 16777217} {
		bits := math.Float64bits(x)
		cases = append(cases, bits-1, bits, bits+1, bits|(1<<63))
	}
	for i := uint64(0); i < 4096; i++ {
		cases = append(cases, i*0x9e3779b185ebca87)
	}
	for _, b := range cases {
		x := math.Float64frombits(b)
		r, c, o := bin32.Fill(make([]float32, 2), x)
		fmt.Printf("%016x %08x %016x %t %016x\n", b, norm32(r.Weight), norm64(c), o, norm64(bin32.Alias(x, 1)))
	}
}
