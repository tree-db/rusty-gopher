package main

import "math/bits"

func sampled(count *int, value uint) uint {
	*count = *count + 1
	return value
}

func main() {
	count := 0
	println(bits.Len(0), bits.Len(sampled(&count, 17)), bits.Len(^uint(0)))
	x8 := uint8(0x7f)
	x16 := uint16(0x800)
	x32 := uint32(0x10000)
	x64 := uint64(1) << 41
	println(bits.Len8(0), bits.Len8(1), bits.Len8(x8), bits.Len8(^uint8(0)))
	println(bits.Len16(0), bits.Len16(1), bits.Len16(x16), bits.Len16(^uint16(0)))
	println(bits.Len32(0), bits.Len32(1), bits.Len32(x32), bits.Len32(^uint32(0)))
	println(bits.Len64(0), bits.Len64(1), bits.Len64(x64), bits.Len64(^uint64(0)))
	bits.Len(sampled(&count, 1))
	println(count)
}
