package main

import (
	p "example.org/float/probe"
	"fmt"
	"math"
)

func row(x float64) {
	if math.IsNaN(x) {
		fmt.Println("nan")
		return
	}
	fmt.Printf("%016x\n", math.Float64bits(x))
}
func main() {
	a, b, c, d, e, f := p.Constants()
	for _, x := range []float64{a, b, c, d, e, f} {
		row(x)
	}
	for _, x := range []float64{1.5, -1.5, math.Copysign(0, -1), math.Inf(-1), math.Inf(1), math.NaN(), -math.SmallestNonzeroFloat64} {
		row(p.Floor(x))
	}
	row(p.MulAdd(1+0x1p-27, 1-0x1p-27, -1))
	row(p.Neg(0))
	row(p.Div(0, p.Neg(0)))
	row(p.Div(1, p.Neg(0)))
	row(p.Div(0, -1))
	row(p.Mul(0x1p-1022, 0.5))
	row(p.Mul(math.SmallestNonzeroFloat64, 0.5))
	fmt.Println(p.Cmp(math.NaN(), 0), p.Cmp(2, 0))
}
