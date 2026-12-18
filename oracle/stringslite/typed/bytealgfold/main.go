package main

import (
	"fmt"
	ba "internal/bytealg"
)

const Size = len([1]func() int{func() int { return ba.IndexRabinKarp("x", "x") }})

func length(v []int) int     { return len(v) }
func run(d int, v []int) int { return Size + 10/d + length(v) }
func main()                  { fmt.Println(run(2, []int{1, 2})) }
