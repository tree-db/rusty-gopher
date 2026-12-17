package main

import (
	"example.net/appendcheck/growth"
	"fmt"
)

func main() {
	base := []int{1, 2, 3, 4}
	seen := base[1:]
	reuse := growth.Join(base[:1], base[2:4])
	fmt.Println("reuse", seen[0], seen[1], seen[2], reuse[0], reuse[1], reuse[2], len(seen), cap(reuse))
	detached := growth.Join(base[:1:1], base[1:3])
	detached[1] = 99
	reuse[1] = 7
	fmt.Println("detached", seen[0], detached[1], detached[2], len(detached), cap(detached))
	var z []int
	e := []int{}
	fmt.Println("empty", append(z, e...) == nil, append(e, z...) == nil, append(z) == nil)
	self := []int{5, 6}
	expanded := append(self, self...)
	expanded[2] = 88
	fmt.Println("self", self[0], self[1], expanded[0], expanded[1], expanded[2], expanded[3])
	x := make([]int, 1, 3)
	y := growth.Fixed(x, 9)
	fmt.Println("fixed", len(x), len(y), x[:2][1], cap(y))
	for _, n := range []int{0, 1, 2, 3, 31, 32, 33, 63, 64, 65, 254, 255, 256, 257, 511, 512, 1023, 1024, 2047, 2048, 4094, 4095, 4096, 32766, 32767, 32768} {
		fmt.Println("cap", n, growth.IntCap(n), growth.StringCap(n), growth.BoolCap(n), growth.UintCap(n))
	}
	buf := []int{0, 1, 2, 3}
	q := append(buf, 4, 5, 6, 7, 8, 9)
	qs := append(buf, []int{4, 5, 6, 7, 8, 9}...)
	fmt.Println("batched", len(q), cap(q), len(qs), cap(qs), q[9], qs[9])
	aliased := make([]int, 2, 4)
	aliased[1] = 2
	wide := aliased[:4]
	wide[2] = 8
	wide[3] = 9
	result := append(tap("dest", aliased), wide[1:3]...)
	fmt.Println("right-overlap", result[2], result[3])
	fixedDst := tap("fixed", aliased)
	first := num("first", 77)
	second := num("second", wide[2])
	via := append(fixedDst, first, second)
	fmt.Println("ordered", via[2], via[3])
	for _, n := range []int{32, 33, 36, 512, 513, 576, 2047, 2048, 2049, 32768, 32769} {
		fmt.Println("spread-cap", n, growth.BytesSpread(n), growth.StringSpread(n))
	}
}
func tap(tag string, s []int) []int { fmt.Println("eval", tag); return s }
func num(tag string, x int) int     { fmt.Println("eval", tag); return x }
