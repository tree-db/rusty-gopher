package main

import (
	"fmt"
	bit "math/bits"

	"example.org/trailing-zeros8/fakebits"
)

type table struct{ values []int64 }

// The same indexed dependency as the RaBitQ subset-table calculation:
// a pure byte intrinsic chooses one term of the indexed expression.
func fill(t *table, weights [8]int64) {
	for mask := 1; mask < 256; mask++ {
		least := mask & -mask
		t.values[mask] = t.values[mask^least] + weights[bit.TrailingZeros8(uint8(least))]
	}
}

func touch(trace []byte) byte {
	trace[0] = trace[0]*10 + 1
	return 128
}

func explicitCapacity(s string) (int, int) {
	b := make([]byte, len(s))
	copy(b, []byte(s))
	b[0] = 3
	return bit.TrailingZeros8(uint8(cap(b))), cap(b)
}

type other byte

func (v other) TrailingZeros8(x byte) int { return 50 + int(v) + int(x) }

func main() {
	out := &table{values: make([]int64, 256)}
	fill(out, [8]int64{2, 3, 5, 7, 11, 13, 17, 19})
	for n := 0; n < len(out.values); n++ {
		z := bit.TrailingZeros8(byte(n))
		fmt.Println(n, z, out.values[n])
	}
	for _, n := range []int{-257, -256, -129, -128, -1, 256, 768} {
		fmt.Println(n, bit.TrailingZeros8(uint8(n)))
	}
	trace := []byte{0}
	z := (bit.TrailingZeros8)(touch(trace))
	i := 0
	loaded := bit.TrailingZeros8(trace[i])
	seen := trace[0]
	zero := bit.TrailingZeros8(0)
	user := fakebits.TrailingZeros8(3)
	fake := other(4)
	method := fake.TrailingZeros8(3)
	fmt.Println(z, seen, loaded, zero, user, method)
	shape, capacity := explicitCapacity("abc")
	fmt.Println(shape, capacity)
}
