package main

import (
	"example.org/local-array-rotate/fakebits"
	"fmt"
	B "math/bits"
)

func word(trace []byte) uint64 {
	trace[0] = trace[0]*10 + 1
	return 0x8000000000000000
}

func count(trace []byte) int {
	trace[0] = trace[0]*10 + 2
	return -1
}

func plus(trace []byte) uint64 {
	trace[0] = trace[0]*10 + 3
	return 9
}

func main() {
	trace := []byte{0}
	array := [2]uint64{0xfffffffffffffff9, 0x8000000000000000}
	array[0] += plus(trace)
	array[1] ^= array[0]
	var small [1]uint8
	small[0] = 253
	small[0] += 8
	small[0] ^= 1
	fmt.Println(array[0], array[1], small[0], trace[0])
	fmt.Println(B.RotateLeft64(word(trace), count(trace)))
	fmt.Println(trace[0])
	fmt.Println(fakebits.RotateLeft64(3, 7))
	for _, n := range []uint64{0, 1, 0x8000000000000000, 0x0123456789abcdef, 0xffffffffffffffff} {
		for _, k := range []int{-9223372036854775808, -257, -129, -65, -64, -63, -1, 0, 1, 7, 31, 63, 64, 65, 129, 9223372036854775807} {
			fmt.Println(n, k, B.RotateLeft64(n, k))
		}
	}
}
