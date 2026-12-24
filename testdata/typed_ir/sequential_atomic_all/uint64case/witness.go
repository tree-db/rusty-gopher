package uint64case

import "sync/atomic"

var counter uint64

type slot struct {
	value uint64
	other uint64
}

func Run() {
	p := &counter
	alias := p
	first := atomic.AddUint64(p, 5)
	observed := atomic.LoadUint64(alias)
	println(first, observed, counter)
	atomic.StoreUint64(alias, ^uint64(0))
	wrapped := atomic.AddUint64(p, 1)
	println(wrapped, counter)

	record := slot{value: 4, other: 12}
	field := &record.value
	same := field
	old := atomic.SwapUint64(field, 9)
	yes := atomic.CompareAndSwapUint64(same, 9, 11)
	no := atomic.CompareAndSwapUint64(field, 9, 44)
	atomic.AddUint64(same, 2)
	println(old, yes, no, record.value, record.other)

	a := [2]uint64{7, 8}
	view := a[:]
	element := &view[1]
	atomic.StoreUint64(element, 15)
	loaded := atomic.LoadUint64(&a[1])
	println(a[0], a[1], view[1], loaded)
}
