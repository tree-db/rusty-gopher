package main

import (
	"example.net/fixedcheck/bits"
	"fmt"
)

func main() {
	fmt.Println("narrow", bits.L8(1, 7), bits.L8(1, 8), bits.L8(-5, 2), bits.R8(-3, 1), bits.R8(-3, 8), bits.R8(127, 8), bits.UL8(255, 1), bits.UR8(128, 7), bits.UR8(128, 8))
	fmt.Println("huge", bits.L8(1, 1<<63), bits.R8(-3, 1<<63), bits.UR8(255, 1<<32))
	n := uint(8)
	var contextual uint8 = 1 << n
	defaulted := 1 << n
	fmt.Println("context", contextual, defaulted)
	x := int8(-3)
	x >>= n
	fmt.Println("compound", x)
	fmt.Println("order", bits.Tap(1, 3)<<bits.Mark(7))
	var zero [40]string
	fmt.Println("zero", len(zero), cap(zero), len(zero[39]))
	original := [...]uint8{1, 2, 3}
	b := bits.Bump(original)
	c := original
	c[bits.Mark(1)] = bits.Tap(2, b[0])
	fmt.Println("copies", original[0], original[1], b[0], c[1], len(c), cap(c), original == b)
	keyed := [5]uint8{3: bits.Tap(3, 40), 0: bits.Tap(4, 10), bits.Tap(5, 20)}
	fmt.Println("keyed", keyed[0], keyed[1], keyed[2], keyed[3], keyed[4])
	fmt.Println("len-eval", len(bits.Array()))
	words := [2]string{"cold", "warm"}
	q := words
	q[0] = "hot"
	fmt.Println("array-strings", words[0], words[1], q[0])
}
