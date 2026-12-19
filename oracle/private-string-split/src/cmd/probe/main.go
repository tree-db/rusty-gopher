package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"

	p "probe.invalid/private-string-split"
)

func main() {
	if len(os.Args) > 1 {
		i, err := strconv.Atoi(os.Args[1])
		if err != nil {
			panic(err)
		}
		p.Private("x", i)
		panic("missing bounds panic")
	}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		b, err := hex.DecodeString(in.Text())
		if err != nil {
			panic(err)
		}
		s := string(b)
		size, first := p.Private(s, 0)
		_, last := p.Private(s, size-1)
		p.Discard(s)
		fmt.Printf("%d\t%x\t%x\t%x\t%d\t%x\t%x\t%d\t%d\n", size, first, last, p.Alias(s),
			p.Capacity(s), p.Rebind(s), p.Dynamic(s, "-"), len(p.Escape(s)), p.Empty(s))
	}
	if err := in.Err(); err != nil {
		panic(err)
	}
}
