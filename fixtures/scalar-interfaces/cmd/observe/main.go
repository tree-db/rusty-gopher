package main

import (
	"fmt"
	"math"

	a "example.invalid/scalariface"
)

func catch(f func() int) (v int, did bool) {
	defer func() { did = recover() != nil }()
	v = f()
	return
}
func floatValue(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	return fmt.Sprintf("%016x", math.Float64bits(f))
}

func main() {
	for i := 0; i < 129; i++ {
		n, change := i*31-23, 99-i
		before, after, through := a.SharedMark(n, change)
		fmt.Printf("alias %d %d %d\n", before, after, through)
		for k := 1; k <= 4; k++ {
			m := a.New(k, n)
			copy := a.Echo(m)
			v := a.Step(copy, change)
			fmt.Printf("step %d %t %d %d\n", k, a.Nil(copy), v, a.Read(m))
		}
	}
	for k := 0; k < 5; k++ {
		m := a.New(k, 75)
		t := []int{0}
		got, did := catch(func() int { return a.Invoke(m, t) })
		fmt.Printf("invoke %d %t %d %t %d\n", k, a.Nil(m), got, did, t[0])
	}
	t := []int{0}
	_, did := catch(func() int {
		x, y := a.Sequenced(a.New(3, 15), t, 0)
		return x + y
	})
	fmt.Printf("sequenced %t %d\n", did, t[0])
	for _, d := range []float64{0.0, math.Copysign(0, -1), -1, 1, 2, math.Inf(1), math.NaN()} {
		t := []int{0}
		x, y, z, u := a.FloatFields(2, 8, d, t)
		fmt.Printf("float %s %s %s %s %d\n", floatValue(x), floatValue(y), floatValue(z), floatValue(u), t[0])
	}
}
