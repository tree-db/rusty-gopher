package main

import (
	"fmt"
	"iter"
	"slices"
)

func numbers(yield func(int) bool) {
	for _, n := range [3]int{4, 6, 9} {
		if !yield(n) {
			return
		}
	}
}

func empty(yield func(int) bool) {}

func main() {
	var seq iter.Seq[int] = numbers
	data := slices.Collect(seq)
	alias := data
	alias[1] = 7
	sum := 0
	for _, n := range data {
		sum += n
	}
	fmt.Println(len(alias), data == nil, data[1], sum)
	fmt.Println(alias)
	fmt.Printf("%+v %T\n", data, data)

	var emptySeq iter.Seq[int] = empty
	none := slices.Collect(emptySeq)
	fmt.Println(none == nil, len(none))
}
