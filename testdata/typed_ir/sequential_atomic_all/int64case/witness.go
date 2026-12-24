package int64case

import "sync/atomic"

type counter struct {
	hits atomic.Int64
	tag int
}

func Run() {
	var x counter
	x.tag = 9
	p := &x
	q := &p.hits

	before := x.hits.Load()
	println(before, p.tag)

	p.hits.Store(4)
	added := q.Add(3)
	throughParent := p.hits.Load()
	alias := q
	alias.Add(-2)
	after := x.hits.Load()
	println(added, throughParent, after)

	var z atomic.Int64
	z.Store(-2)
	zero := z.Add(2)
	other := z.Load()
	unchanged := q.Load()
	println(zero, other, unchanged)
}
