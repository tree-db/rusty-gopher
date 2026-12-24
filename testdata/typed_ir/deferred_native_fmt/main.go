package main

import "fmt"

func collect() int {
	marks := 0
	mark := func(n int) int {
		marks = marks*10 + n
		return n
	}
	defer fmt.Println()
	defer fmt.Println("!")
	for i := 1; i <= 3; i++ {
		defer fmt.Print(mark(i))
	}
	println(marks)
	return marks
}

func main() {
	println(collect())
}
