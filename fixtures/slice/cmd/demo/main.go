package main

import (
	"example.net/windows/window"
	"fmt"
)

func main() {
	var z []int64
	e := []int64{}
	m := make([]int64, 0)
	fmt.Println("zero", z == nil, e == nil, m == nil, len(z), cap(z), nil == z[:0])
	s := make([]int64, 2, 4)
	s[0] = 10
	s[1] = 20
	a := s
	x := window.Put(a, 0, 17)
	fmt.Println("share", len(s), cap(s), len(a), len(x), s[0], s[1])
	w := s[:4]
	fmt.Println("hidden", w[2], w[3])
	w[2] = 40
	win := w[1:3]
	cut := w[1:3:3]
	cut[0] = 21
	fmt.Println("caps", len(win), cap(win), len(cut), cap(cut), s[1])
	n := window.Shift(w)
	fmt.Println("overlap", n, w[0], w[1], w[2], w[3])
	tags := []string{"one", "two", "three"}
	cnt := copy(tags[1:], tags)
	fmt.Println("strings", cnt, tags[0], tags[1], tags[2])
	target := expose("set-slice", s)
	indexOnce := index("set-index", 0)
	rhs := value("set-value", w[2]+1)
	target[indexOnce] = rhs
	fmt.Println("set", s[0], a[0], w[0])
	v := expose("slice-base", w)[index("low", 1):index("high", 3):index("max", 4)]
	fmt.Println("view", len(v), cap(v), v[0], v[1])
	nleft := copy(w, w[1:])
	fmt.Println("overlap-left", nleft, w[0], w[1], w[2], w[3])
}
func expose(tag string, s []int64) []int64 { fmt.Println("eval", tag); return s }
func index(tag string, i int) int          { fmt.Println("eval", tag); return i }
func value(tag string, n int64) int64      { fmt.Println("eval", tag); return n }
