package main

import "slices"

type Numbers []int

func main() {
	backing := []int{90, 3, 1, 2, 80}
	view := Numbers(backing[1:4])
	alias := backing[1:4]
	slices.SortFunc(view, func(a, b int) int {
		println(a, b, alias[0])
		backing[0]++
		return a - b
	})
	println(backing[0], backing[1], backing[2], backing[3], backing[4])

	ordered := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}
	calls := 0
	slices.SortFunc(ordered, func(a, b int) int {
		calls++
		return a - b
	})
	println(calls, ordered[0], ordered[13])

	mixed := []int{14, 5, 11, 2, 9, 3, 17, 4, 16, 8, 6, 12, 1, 7, 15, 10, 13}
	slices.SortFunc(mixed, func(a, b int) int { return a - b })
	ok := true
	for i, v := range mixed {
		ok = ok && v == i+1
	}
	println(ok)
}
