package main

type number int
type text string

type ordered interface { ~int | ~int64 | ~string }

func bounds[T ordered](a, b T) (T, T) {
	return min(a, b), max(a, b)
}

var visits int

func sample(n number) number {
	visits++
	return n
}

func pair() (number, number) {
	visits++
	return -6, 11
}

func localShadow() int {
	min := func(a, b int) int { return a + b }
	return min(7, 8)
}

func main() {
	a, b := number(-3), number(7)
	println(min(a), max(a, b, 10), min(a, b, -8))
	u, v := uint64(9), ^uint64(0)
	println(min(u, v), max(u, v))
	rawA, rawB := text("a\x00"), text("a\xff")
	println(min(rawA, rawB), max(rawA, rawB) == rawB)
	lo, hi := bounds(a, b)
	println(lo, hi)
	ls, hs := bounds(text("x"), text("b"))
	println(ls, hs)

	first := min(sample(4), sample(-2), sample(8))
	println(first, visits)
	second := max(pair())
	println(second, visits)
	println(localShadow())

	var z float64
	nz := -z
	println(1/min(z, nz) < 0, 1/max(nz, z) > 0)
	nan := z/z
	inf := 1/z
	ninf := -inf
	mn, mx := min(nan, z, inf), max(z, nan, ninf)
	println(mn != mn, mx != mx, min(inf, ninf, 3) == ninf, max(inf, ninf, 3) == inf)

	var z32 float32
	nz32 := -z32
	x32 := float32(3)
	nan32 := z32/z32
	y32 := max(x32, 0, nan32)
	println(1/min(z32, nz32) < 0, 1/max(z32, nz32) > 0, y32 != y32)
}
