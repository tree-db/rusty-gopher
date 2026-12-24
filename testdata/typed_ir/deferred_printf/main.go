package main

import "fmt"

func sample(n int) int {
	fmt.Printf("sample %d\n", n)
	return n * 10
}

func run() (result int) {
	result = 5
	defer fmt.Printf("entry %d\n", result)
	const rowFormat string = "saved %d %q\n"
	for i := 1; i <= 2; i++ {
		word := "before"
		defer fmt.Printf(rowFormat, sample(i), word)
		word = "after"
	}
	defer fmt.Printf("tail\n")
	result = 9
	fmt.Println("body")
	return
}

func main() {
	fmt.Println("result", run())
}
