package main

import "slices"

type numbers []int
type words []string

type record struct {
	Key int
	Stamp [2]int
}

func main() {
	var absent numbers
	println(slices.Equal(absent, numbers{}),
		slices.Equal(numbers{1, 2}, numbers{1, 2}),
		slices.Equal(numbers{1, 2}, numbers{2, 1}),
		slices.Equal(numbers{1}, numbers{}))

	equal := slices.Equal[numbers, int]
	println(equal(numbers{4, 5}, numbers{4, 5}), equal(numbers{4, 5}, numbers{4, 6}))

	r1 := []record{{Key: 2, Stamp: [2]int{3, 4}}}
	r2 := []record{{Key: 2, Stamp: [2]int{3, 4}}}
	r3 := []record{{Key: 2, Stamp: [2]int{3, 5}}}
	println(slices.Equal(r1, r2), slices.Equal(r1, r3))

	zero := float64(0)
	nan := []float64{zero / zero}
	println(slices.Equal(nan, nan))

	left := numbers{1, 2, 3, 4}
	right := numbers{1, 20, 3, 4}
	leftAlias, rightAlias := left[1:], right[1:]
	calls, trace := 0, 0
	compare := func(a, b int) bool {
		calls++
		trace = trace*10 + a
		if calls == 1 {
			rightAlias[0] = 2
			leftAlias[1] = 7
			left, right = numbers{99}, numbers{88}
		}
		return a == b
	}
	match := slices.EqualFunc(left, right, compare)
	println(match, calls, trace)
	println(left[0], right[0], leftAlias[1], rightAlias[0])

	labelEqual := slices.EqualFunc[numbers, words, int, string]
	mixedCalls := 0
	target := "two"
	mixed := func(a int, b string) bool {
		mixedCalls++
		if a == 1 {
			return b == "one"
		}
		return b == target
	}
	match = labelEqual(numbers{1, 2}, words{"one", "two"}, mixed)
	println(match, mixedCalls)
	match = labelEqual(numbers{1}, words{}, mixed)
	println(match, mixedCalls)

	var emptyWords words
	var noCompare func(int, string) bool
	println(labelEqual(absent, words{}, noCompare),
		labelEqual(numbers{5}, emptyWords, noCompare))
}
