package main

import (
	"fmt"
	bit "math/bits"

	"example.org/bit-counts/fakebits"
)

func countCodeBits(code []byte, dims int) int {
	full := dims / 8
	count := 0
	for i := 0; i < full; i++ {
		count += bit.OnesCount8(code[i])
	}
	if rem := dims & 7; rem != 0 {
		mask := byte((1 << uint(rem)) - 1)
		count += bit.OnesCount8(code[full] & mask)
	}
	return count
}

func nextPower(n int) int {
	if n&(n-1) == 0 {
		return n
	}
	return 1 << bit.Len(uint(n))
}

func touch8(trace []byte) byte {
	trace[0] = trace[0]*10 + 1
	return 128
}

func touchWord(trace []byte) uint {
	trace[0] = trace[0]*10 + 2
	return uint(1) << 63
}

type fakeWord uint

func (v fakeWord) Len(x uint) int { return 80 + int(v) + int(x) }

func main() {
	for n := 0; n < 256; n++ {
		a := []byte{byte(n), 255}
		for dims := 1; dims <= 16; dims++ {
			count := countCodeBits(a, dims)
			fmt.Println(n, dims, count)
		}
	}
	for i := 0; i < 64; i++ {
		n := uint(1) << uint(i)
		lower := bit.Len(n - 1)
		at := bit.Len(n)
		upper := bit.Len(n + 1)
		fmt.Println(i, lower, at, upper)
	}
	fmt.Println(bit.Len(^uint(0)))
	for n := 1; n <= 129; n++ {
		fmt.Println(n, nextPower(n))
	}
	trace := []byte{0}
	count := (bit.OnesCount8)(touch8(trace))
	length := (bit.Len)(touchWord(trace))
	seen := trace[0]
	pkgCount := fakebits.OnesCount8(3)
	pkgLen := fakebits.Len(4)
	method := fakeWord(5)
	methodLen := method.Len(4)
	fmt.Println(count, length, seen, pkgCount, pkgLen, methodLen)
}
