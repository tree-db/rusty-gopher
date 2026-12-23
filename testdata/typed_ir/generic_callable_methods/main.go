package main

import "unseen.test/callablemethods/ops"

type Mapper func(int) int

func main() {
	c := &ops.Counter[int]{N:5}
	wrapped := ops.Embedded[int]{Counter:c}
	value := wrapped.Value
	add := wrapped.Add
	expr := ops.Embedded[int].Add
	println(value(), add(2,3), expr(wrapped,4), c.N)

	same := []int{7,8}
	replace := ops.Embedded[int].ReplaceFirst
	println(replace(wrapped,same...), same[0], same[1], add())

	relay := wrapped.Relay()
	println(relay(2), relay(4), c.N)

	var id func(string) string = ops.Identity
	println(id("ok"), ops.Fold([]int64{1,2,3},"",func(s string,n int64) string {
		if n==2 { return s+"B" }
		return s+"A"
	}))

	var mapper Mapper
	println(mapper==nil)
	mapper=func(n int) int {
		if n==0 {return 1}
		return n * mapper(n-1)
	}
	println(mapper(5))
}
