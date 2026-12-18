package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"

	p "example.org/float-predicates"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		var x uint64
		var sign int
		if _, err := fmt.Fscanf(in, "%x %d\n", &x, &sign); err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		f := math.Float64frombits(x)
		nan, inf := p.Classify(f, sign)
		gotInf, gotNaN, pre, post := p.Observe(f, sign)
		fakeNaN, fakeInf := p.Fake(f, sign)
		fmt.Println(nan, inf, gotInf, gotNaN, pre, post, fakeNaN, fakeInf)
	}
	fmt.Println(p.ExplicitCapacity(""), p.ExplicitCapacity("abc"))
}
