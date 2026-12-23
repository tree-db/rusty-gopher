package chain_test

import (
	"fmt"

	"example.invalid/recursive-list-capsule/chain"
)

func Example() {
	h := chain.Start[int]()
	h.Add(17)
	h.Add(-4)
	h.First.Visit(func(value int) {
		fmt.Println(value)
	})
	// Output:
	// 17
	// -4
}

func ExampleHolder_Add() {
	h := chain.Start[int]()
	h.Add(89)
	h.First.Visit(func(value int) {
		fmt.Println(value)
	})
	// Output: 89
}
