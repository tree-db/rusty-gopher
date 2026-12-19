package main

import (
	"example.com/copybuffer-fixture/lane"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		lane.Direct(true)
		return
	}
	for r := 0; r < 5; r++ {
		for w := 0; w < 6; w++ {
			for b := 0; b < 2; b++ {
				a, c, d, e, f, g, h, i, j, k := lane.Probe(r, w, b)
				fmt.Println(r, w, b, a, c, d, e, f, g, h, i, j, k)
			}
		}
	}
	fmt.Println(lane.MaskedFastPaths())
	fmt.Println(lane.Direct(false))
	fmt.Println(lane.Constructed())
}
