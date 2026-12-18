package main

import "fmt"

func row(a, b, c uint64) {
	a8, b8, c8 := int8(a), int8(b), int8(c)
	a16, b16, c16 := int16(a), int16(b), int16(c)
	a32, b32, c32 := rune(a), rune(b), rune(c)
	a64, b64, c64 := int64(a), int64(b), int64(c)
	ai, bi, ci := int(a), int(b), int(c)
	au8, bu8, cu8 := byte(a), byte(b), byte(c)
	au16, bu16, cu16 := uint16(a), uint16(b), uint16(c)
	au32, bu32, cu32 := uint32(a), uint32(b), uint32(c)
	au, bu, cu := uint(a), uint(b), uint(c)
	fmt.Println(
		min(a8, b8, c8), max(a8, b8, c8),
		min(a16, b16, c16), max(a16, b16, c16),
		min(a32, b32, c32), max(a32, b32, c32),
		min(a64, b64, c64), max(a64, b64, c64),
		min(ai, bi, ci), max(ai, bi, ci),
		min(au8, bu8, cu8), max(au8, bu8, cu8),
		min(au16, bu16, cu16), max(au16, bu16, cu16),
		min(au32, bu32, cu32), max(au32, bu32, cu32),
		min(a, b, c), max(a, b, c),
		min(au, bu, cu), max(au, bu, cu),
	)
}

func mark(label string, value int) int {
	fmt.Println(label)
	return value
}

func shadowed() int {
	max := func(a, b int) int { return a - b }
	return max(4, 11)
}

func main() {
	row(0, ^uint64(0), 1<<63)
	row(1<<63-1, 1<<63, 1<<63-1)
	row(0, 0, 0)
	row(127, 128, 255)
	var seed uint64 = 613
	for i := 0; i < 513; i++ {
		seed = seed*2862933555777941757 + 3037000493
		a := seed
		seed = seed*2862933555777941757 + 3037000493
		b := seed
		seed = seed*2862933555777941757 + 3037000493
		c := seed
		row(a, b, c)
	}

	upper := max(mark("left", 5), mark("middle", 10), mark("right", 7))
	lower := min(mark("lower", -2), (max)(mark("unary", 4)))
	fmt.Println(upper, lower)
	var small int8 = -3
	var unsigned uint64 = 1
	fmt.Println(max(small, 2.0), min(small, -127.0), max(unsigned, 1<<63), (max)(3, -2), shadowed())
}
