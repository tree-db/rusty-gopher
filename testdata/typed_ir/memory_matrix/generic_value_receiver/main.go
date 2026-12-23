package main

type Pair[T any] struct {
	items [2]T
	shared []T
}

func (p Pair[T]) Snapshot() Pair[T] {
	return p
}

func (p *Pair[T]) Swap() {
	p.items[0], p.items[1] = p.items[1], p.items[0]
	p.shared[0], p.shared[1] = p.shared[1], p.shared[0]
}

func (p Pair[T]) UpdateLocal(v T) T {
	p.items[0] = v
	return p.items[0]
}

func main() {
	p := Pair[int]{items: [2]int{2, 5}, shared: []int{8, 13}}
	q := p.Snapshot()
	p.Swap()
	println(p.items[0], p.items[1], q.items[0], q.items[1])
	println(q.shared[0], q.shared[1])
	println(q.UpdateLocal(34), q.items[0])
	r := &p.items[0]
	p.Swap()
	println(*r, p.shared[0], q.shared[0])
}
