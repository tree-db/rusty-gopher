package main

import "fmt"

func mark(s string, i int) int { fmt.Println(s); return i }
func main() {
	q := []int{0}
	q[mark("left", 0)], q[mark("right", -1)] = mark("first", 1), mark("second", 2)
}
