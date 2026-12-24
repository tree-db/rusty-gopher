package main

func stream(base int) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer println(base + 9)
		for i := 0; i < 2; i++ {
			println(base + i)
			if !yield(base + i) {
				println(base + 8)
				return
			}
		}
	}
}

func use(value any) (result int) {
	defer println(90)
Expression:
	switch 1 {
	case 1:
		for x := range stream(10) {
			defer println(x + 40)
			for y := range stream(20) {
				result += y
				if y == 21 {
					break Expression
				}
			}
			println(700)
		}
		println(701)
		fallthrough
	case 2:
		println(702)
	}
	println(30, result)
Type:
	switch v := value.(type) {
	case int:
		for n := range stream(40) {
			if n == 41 {
				break Type
			}
			result += v + n
		}
		println(703)
	default:
		println(704)
	}
	println(60, result)
	return
}

func main() {
	println(use(3))
}
