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

func run() (sum int) {
	defer println(90)
Top:
	for x := range stream(10) {
		defer println(x + 50)
		for y := range stream(20) {
			for z := range stream(30) {
				sum += x + y + z
				if x == 10 {
					continue Top
				}
				break Top
			}
			println(700)
		}
		println(701)
	}
	println(40, sum)
	for x := range stream(50) {
		for v := range stream(60) {
		Local:
			for i := 0; i < 2; i++ {
				for y := range stream(70) {
					sum += x + v + i + y
					if i == 0 {
						continue Local
					}
					break Local
				}
				println(702)
			}
			println(80, sum)
			break
		}
		println(81, sum)
		break
	}
	return
}

func main() {
	println(run())
}
