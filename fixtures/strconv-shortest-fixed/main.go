package main

import (
	"fmt"
	conv "strconv"
)

func show(x float64) {
	fmt.Println(conv.FormatFloat(x, 'f', -1, 64))
	fmt.Println(x)
	fmt.Println(conv.FormatFloat(x, 'f', 2, 64))
}

func neg(x float64) float64 { return -x }

func main() {
	show(0.0)
	show(neg(0))
	show(2.5)
	show(2.3)
	show(3.5)
	show(-2.5)
	show(0.125)
	show(0.1)
	show(3.125)
	show(100.0)
	show(12000.0)
	show(123.45)
	show(1e-05)
	show(-1e-05)
	// Adjacent representable values straddling the %g thresholds.
	show(9.999999999999999e-05)
	show(-9.999999999999999e-05)
	show(0.0001)
	show(-0.0001)
	show(0.00010000000000000002)
	show(-0.00010000000000000002)
	show(999999.9999999999)
	show(-999999.9999999999)
	show(1000000.0)
	show(-1000000.0)
	show(1000000.0000000001)
	show(-1000000.0000000001)
	show(1000001.25)
	show(125000000.0)
	show(1.25e-08)
	show(123456789012345.3)
}
