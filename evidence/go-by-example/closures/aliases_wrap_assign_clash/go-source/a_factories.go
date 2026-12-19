package main

func makeNext() func() int {
	n := 9223372036854775806
	return func() int { n += 2; return n }
}
func lower() func() int {
	n := -9223372036854775808
	return func() int { n--; return n }
}
func sub() func() int {
	n := 0
	return func() int { n -= -3; return n }
}
