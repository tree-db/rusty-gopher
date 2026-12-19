package main

import "fmt"

type dims struct{ width int }

func (r dims) value(i int) int { return r.width + i }
func observe(p *dims) *dims    { p.width++; return p }
func main() {
	r := dims{5}
	p := &r
	i := 7
	fmt.Println(observe(p).value(i))
}
