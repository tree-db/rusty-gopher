package main

import (
	p "example.org/pointer-zero-tail"
	"fmt"
	"strings"
)

func call(b *p.Buffer, n int) (state string) {
	state = "ok"
	defer func() {
		if x := recover(); x != nil {
			switch msg := fmt.Sprint(x); {
			case strings.Contains(msg, "nil pointer"):
				state = "nil"
			case strings.Contains(msg, "len out of range"):
				state = "len"
			default:
				panic(x)
			}
		}
	}()
	p.Extend(b, n, []byte{37})
	return
}
func main() {
	for _, n := range []int{-1, 1, 2} {
		fmt.Println(call(nil, n))
	}
	for _, max := range []int{2, 3, 5, 8} {
		for _, n := range []int{-1, 1, 2, 3, 4, 8, 33, 259} {
			backing := []byte{1, 2, 3, 4, 5, 6, 7, 8}
			b := p.New(backing[1:2:max])
			state := call(b, n)
			v := p.Get(b)
			fmt.Printf("%d %d %s %v %d %d %x %x\n", max, n, state, v == nil, len(v), cap(v), v, backing)
		}
	}
	for _, n := range []int{-1, 1, 2, 33} {
		b := p.New(nil)
		state := call(b, n)
		v := p.Get(b)
		fmt.Printf("%d %s %v %d %d %x\n", n, state, v == nil, len(v), cap(v), v)
	}
}
