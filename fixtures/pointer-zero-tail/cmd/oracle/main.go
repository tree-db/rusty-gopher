package main

import (
	p "example.org/pointer-zero-tail"
	"fmt"
	"strings"
)

func call(f func()) (state string) {
	state = "ok"
	defer func() {
		if x := recover(); x != nil {
			switch msg := fmt.Sprint(x); {
			case strings.Contains(msg, "nil pointer"):
				state = "nil"
			case strings.Contains(msg, "makeslice: len out of range"):
				state = "len"
			case strings.Contains(msg, "growslice: len out of range"):
				state = "grow"
			default:
				panic(x)
			}
		}
	}()
	f()
	return
}
func outcome(b *p.Buffer, n int) string { return call(func() { p.Extend(b, n, []byte{37}) }) }
func main() {
	for _, n := range []int{-1, 1, 2} {
		fmt.Println(outcome(nil, n))
	}
	for _, max := range []int{2, 3, 5, 8} {
		for _, n := range []int{-1, 1, 2, 3, 4, 8, 33, 259} {
			backing := []byte{1, 2, 3, 4, 5, 6, 7, 8}
			b := p.New(backing[1:2:max])
			state := outcome(b, n)
			v := p.Get(b)
			fmt.Printf("%d %d %s %v %d %d %x %x\n", max, n, state, v == nil, len(v), cap(v), v, backing)
		}
	}
	for _, n := range []int{-1, 1, 2, 33} {
		b := p.New(nil)
		state := outcome(b, n)
		v := p.Get(b)
		fmt.Printf("%d %s %v %d %d %x\n", n, state, v == nil, len(v), cap(v), v)
	}
	for _, n := range []int{1 << 48, 1 << 50, 1<<63 - 1, -1 << 63} {
		fmt.Printf("signed nil %d %s\n", n, outcome(nil, n))
		b := p.New([]byte{5, 7})
		status := outcome(b, n)
		v := p.Get(b)
		fmt.Printf("signed live %d %s %d %d %x\n", n, status, len(v), cap(v), v)
	}
	for _, n := range []uint64{1 << 48, 1 << 50, 1 << 63, 1<<64 - 1} {
		fmt.Printf("unsigned nil %d %s\n", n, call(func() { p.ExtendWord(nil, n) }))
		b := p.New([]byte{5, 7})
		status := call(func() { p.ExtendWord(b, n) })
		v := p.Get(b)
		fmt.Printf("unsigned live %d %s %d %d %x\n", n, status, len(v), cap(v), v)
	}

}
