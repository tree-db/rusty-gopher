package main

import (
	"example.net/traversal/grid"
	"example.net/traversal/limits"
	"fmt"
)

func main() {
	fmt.Println(grid.Walk(3, true), grid.Walk(0, false))
	fmt.Println(grid.Signed(127, 1), limits.Ratio(-7, 3), grid.Pass(0), grid.Pass(6))
	fmt.Println(grid.SumSkip(), limits.Ratio(-9223372036854775808, -1), limits.Rem(-7, 3))
}
