package main

import "fmt"

type sample struct {
	Left  string
	Bytes []byte
	Count int
	Right string
}

func announce() string {
	fmt.Println("right first")
	return "right"
}

func later(b []byte) string {
	if b[0] == 0 {
		return "zero"
	}
	return "nonzero"
}

func main() {
	b := make([]byte, 0)
	x := sample{Right: announce(), Left: later(b)}
	fmt.Println(x.Left)
}
