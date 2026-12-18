package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	p "example.org/slice-compound"
)

func outcome(f func()) (tag string) {
	tag = "ok"
	defer func() {
		if r := recover(); r != nil {
			text := fmt.Sprint(r)
			switch {
			case strings.Contains(text, "index out of range"):
				tag = "bounds"
			case strings.Contains(text, "divide by zero"):
				tag = "divide"
			case strings.Contains(text, "negative shift"):
				tag = "shift"
			default:
				panic(r)
			}
		}
	}()
	f()
	return
}

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		var flavor string
		var i, op int
		if _, err := fmt.Fscan(in, &flavor, &i, &op); err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		if flavor == "s" {
			var x, v int8
			var count int
			if _, err := fmt.Fscan(in, &x, &v, &count); err != nil {
				panic(err)
			}
			a := []int8{x, 37}
			status := outcome(func() { p.Signed(a, i, v, count, op) })
			fmt.Println(flavor, status, a[0], a[1])
		} else {
			var x, v, count uint64
			if _, err := fmt.Fscan(in, &x, &v, &count); err != nil {
				panic(err)
			}
			a := []uint64{x, 37}
			status := outcome(func() { p.Unsigned(a, i, v, count, op) })
			fmt.Println(flavor, status, a[0], a[1])
		}
	}
	a := []int{1, 2}
	t := []int{0}
	for _, i := range []int{0, -1, 8} {
		a[0], t[0] = 1, 0
		tag := outcome(func() { p.ViaCalls(a, t, i) })
		fmt.Println("calls", tag, t[0], a[0], a[1])
	}
	t[0] = 0
	tag := outcome(func() { p.ViaCalls(nil, t, 0) })
	fmt.Println("nil", tag, t[0])
	a[0], t[0] = 1, 0
	tag = outcome(func() { p.FreeTrap(a, 8, 0) })
	fmt.Println("free", tag, a[0])
	tag = outcome(func() { p.RequiredTrap(a, t, 8, 0) })
	fmt.Println("required", tag, t[0], a[0])
	tag = outcome(func() { p.HiddenRHS(a, 8, 0) })
	fmt.Println("hidden rhs", tag, a[0])
	tag = outcome(func() { p.HiddenIndex(a, t, 0) })
	fmt.Println("hidden index", tag, t[0], a[0])
	a[0], a[1] = 1, 6
	p.SharedRead(a, 0, 1)
	fmt.Println("shared", a[0], a[1])

	f := []float64{1.5, math.Copysign(0, -1), 1, math.Inf(1)}
	p.Float(f, 0, 2.5, 0)
	p.Float(f, 1, 2, 3)
	p.Float(f, 2, 0, 3)
	p.Float(f, 3, 0, 2)
	fmt.Printf("float %016x %016x %016x %t\n", math.Float64bits(f[0]), math.Float64bits(f[1]), math.Float64bits(f[2]), math.IsNaN(f[3]))
	w := p.Words{65535}
	p.WordStore(w, 0, 65280)
	b := make([]byte, 2)
	for _, i := range []int{0, 4, 7, 9, 11, 15} {
		p.Pack(b, i)
	}
	fmt.Println("named/pack", w[0], b[0], b[1])
}
