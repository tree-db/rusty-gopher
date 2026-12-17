package main

import (
	"example.net/rangecheck/scan"
	"fmt"
)

func main() {
	s := []int64{10, 20, 30, 40}
	backing := s
	for i, v := range scan.Observe("snapshot", s) {
		if i == 0 {
			s = []int64{90}
			backing[0] = 11
			backing[1] = 21
		}
		if i == 1 {
			backing[2] = 31
		}
		fmt.Println("visit", i, v)
	}
	fmt.Println("after", len(s), s[0], backing[0], backing[1], backing[2])
	sumI := 0
	for i := range scan.Observe("indices", backing) {
		sumI += i
	}
	sumV := int64(0)
	for _, v := range backing[1:3] {
		sumV += v
	}
	fmt.Println("blank", sumI, sumV)
	var n []int64
	oi, ov := -9, int64(-8)
	for oi, ov = range scan.Observe("nil", n) {
		fmt.Println("unexpected")
	}
	fmt.Println("empty", oi, ov)
	for oi, ov = range backing {
		if oi == 1 {
			break
		}
	}
	fmt.Println("assigned", oi, ov)
	var k uint8
	for k = range 3 {
		fmt.Println("typed", k)
	}
	count := 0
	for range -2 {
		count++
	}
	for range 2 {
		count++
	}
	fmt.Println("count", count, "nested", scan.Nested())
	for i, r := range "aé🙂" {
		fmt.Println("rune", i, r)
	}
}
