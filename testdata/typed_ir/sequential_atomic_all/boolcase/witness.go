package boolcase

import "sync/atomic"

type owner struct {
	closed atomic.Bool
	closes int
}

func (p *owner) close() {
	if p.closed.Swap(true) {
		return
	}
	p.closes++
}

func Run() {
	var x owner
	p := &x
	flag := &p.closed
	initial := flag.Load()
	p.close()
	x.close()
	after := flag.Load()
	println(initial, after, x.closes)

	flag.Store(false)
	first := p.closed.Swap(true)
	second := flag.Swap(false)
	final := x.closed.Load()
	println(first, second, final)
}
