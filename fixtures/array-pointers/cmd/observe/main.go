package main

import (
	"fmt"

	a "example.invalid/arrayptr"
)

func caught(f func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	f()
	return false
}

func main() {
	for k := uint32(0); k < 129; k++ {
		t, u := k*37, ^k
		p, q, r, s, m, n := a.AliasAndReplace(t, u)
		fmt.Printf("aliases %d %d %d %d %d %d\n", p, q, r, s, m, n)
		p, q, r = a.ReceiverCopy(t, u)
		fmt.Printf("copy %d %d %d\n", p, q, r)
		live := a.Fresh(t)
		a.Write(live, 1, u)
		view := a.Window(live)
		a.Write(live, 0, u)
		fmt.Printf("alive %d %d %d %d %t\n", view[0], view[1], len(view), cap(view), a.IsNil(live))
	}
	trace := []int{0}
	non := a.Fresh(11)
	nilP := a.Empty()
	fmt.Printf("nil %t %t %t %t\n", a.IsNil(nilP), a.IsNil(non), a.PlainPointerParameter(nilP), a.PlainPointerParameter(non))
	for i, trap := range []func(){
		func() { a.Index(nilP, trace, 2) },
		func() { a.Slice(nilP, trace, 1, 3) },
		func() { a.Store(nilP, trace, 2) },
		func() { a.Index(non, trace, -1) },
		func() { a.Slice(non, trace, 3, 2) },
		func() { a.Store(non, trace, 4) },
	} {
		trace[0] = 0
		did := caught(trap)
		fmt.Printf("trap %d %t %d\n", i, did, trace[0])
	}
	trace[0] = 0
	l, c := a.NonDerefSizes(trace)
	fmt.Printf("len %d %d %d\n", l, c, trace[0])
	word, size, capacity := a.ContentControl("abc\x00\xff", 77)
	fmt.Printf("contents %d %d %d\n", word, size, capacity)
}
