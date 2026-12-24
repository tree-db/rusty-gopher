package main

func view(calls *int, tag int, value []byte) []byte {
	*calls = *calls*10 + tag
	return value
}

func main() {
	backing := []byte{1, 2, 3, 4, 5, 6}
	alias := backing
	calls := 0

	// Both argument calls occur in source order. Copy itself must
	// execute even though its integer return is not used.
	copy(view(&calls, 1, backing[1:5]), view(&calls, 2, backing[:4]))
	println(calls, alias[0], alias[1], alias[2], alias[3], alias[4], alias[5])

	// Overlap in the other direction uses the same Go slice copy.
	copy(backing[:4], backing[1:5])
	println(alias[0], alias[1], alias[2], alias[3], alias[4], alias[5])

	// The byte-string special case preserves exact Go bytes, even NUL
	// and non-UTF-8; the destination is the same caller-owned backing.
	copy(backing[:3], "\x00\xffA")
	println(alias[0], alias[1], alias[2], alias[3])

	// Zero-length and nil destinations still evaluate actual operands.
	var nilDest []byte
	copy(view(&calls, 3, nilDest), view(&calls, 4, backing))
	copy(backing[:0], backing)
	println(calls, len(nilDest), alias[0], alias[1], alias[2])

	// Preserve the existing retained-count operation and its effect.
	count := copy(backing[3:5], []byte{9, 8, 7})
	println(count, alias[3], alias[4], alias[5])

	ints := []int{11, 12, 13, 14}
	copy(ints[1:], ints[:3])
	println(ints[0], ints[1], ints[2], ints[3])
}
