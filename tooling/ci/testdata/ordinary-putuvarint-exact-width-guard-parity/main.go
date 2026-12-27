package main

import "encoding/binary"

func wirewidth(v uint64) int {
	switch {
	case v < 1<<7:
		return 1
	case v < 1<<14:
		return 2
	case v < 1<<21:
		return 3
	case v < 1<<28:
		return 4
	case v < 1<<35:
		return 5
	case v < 1<<42:
		return 6
	case v < 1<<49:
		return 7
	case v < 1<<56:
		return 8
	case v < 1<<63:
		return 9
	default:
		return 10
	}
}

func guarded(dst []byte, pos int, value uint64) int {
	if pos >= 0 {
		if len(dst)-pos >= wirewidth(value) {
			return binary.PutUvarint(dst[pos:], value)
		}
	}
	return -1
}

func probe(pos int, value uint64) {
	backing := []byte{11, 22, 33, 44, 55, 66, 77, 88, 99, 110}
	alias := backing[:]
	count := guarded(backing, pos, value)
	println("width", value, pos, wirewidth(value), count, alias[0], alias[1], alias[2], alias[3], alias[4], alias[5], alias[6], alias[7], alias[8], alias[9])
}

func main() {
	probe(9, 127)
	probe(9, 128)
	probe(8, 16383)
	probe(8, 16384)
	probe(7, 2097151)
	probe(7, 2097152)
	probe(6, 268435455)
	probe(6, 268435456)
	probe(5, 34359738367)
	probe(5, 34359738368)
	probe(4, 4398046511103)
	probe(4, 4398046511104)
	probe(3, 562949953421311)
	probe(3, 562949953421312)
	probe(2, 72057594037927935)
	probe(2, 72057594037927936)
	probe(1, 9223372036854775807)
	probe(1, 9223372036854775808)
	probe(0, ^uint64(0))
	probe(9, 0)
	probe(-1, 1)
	probe(10, 0)
	probe(11, 0)
}
