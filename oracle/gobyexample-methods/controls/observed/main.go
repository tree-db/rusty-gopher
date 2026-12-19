package main

import "fmt"

type dims struct{ width, height int }
type counter struct{ calls int }

func (r dims) copyChange(d int) int     { r.width = r.width + d; return r.width * r.height }
func (r *dims) targetChange(d int)      { r.width = r.width + d }
func (r *dims) pointerRead() int        { return r.width * r.height }
func observe(r *dims, c *counter) *dims { c.calls = c.calls + 1; return r }
func main() {
	r := dims{3, 5}
	p := &r
	alias := p
	state := counter{0}
	x := r.copyChange(2)
	y := observe(p, &state).copyChange(4)
	fmt.Println(x, y, state.calls, r.width)
	alias.targetChange(6)
	z := p.copyChange(2)
	d := p.pointerRead()
	e := (*p).copyChange(1)
	fmt.Println(z, d, e, r.width)
}
