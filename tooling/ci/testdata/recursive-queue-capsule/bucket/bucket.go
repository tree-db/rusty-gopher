// Package bucket is an authored normal-CI regression fixture.
package bucket

import "example.invalid/recursive-queue-capsule/chain"

type Bucket[A any] struct {
	rail *chain.Holder[A]
	size int
}

func Create[A any]() *Bucket[A] {
	return &Bucket[A]{rail: chain.Start[A]()}
}

func Collect[S ~[]A, A any](items S) *Bucket[A] {
	b := Create[A]()
	for _, item := range items {
		b.Add(item)
	}
	return b
}

func (b *Bucket[A]) Size() int { return b.size }

func (b *Bucket[A]) Add(item A) {
	b.rail.Add(item)
	b.size++
}

func (b *Bucket[A]) Vacant() bool { return b.rail.First == nil }

func (b *Bucket[A]) Reset() {
	b.size = 0
	b.rail = chain.Start[A]()
}

func (b *Bucket[A]) Visit(consume func(value A)) {
	b.rail.First.Visit(consume)
}

func (b *Bucket[A]) FirstValue() A {
	if b.Vacant() {
		panic("empty bucket")
	}
	return b.rail.First.Item
}

func (b *Bucket[A]) Front() (A, bool) {
	if b.Vacant() {
		var z A
		return z, false
	}
	return b.rail.First.Item, true
}

func (b *Bucket[A]) Take() (A, bool) {
	if b.Vacant() {
		var z A
		return z, false
	}
	item := b.rail.First.Item
	b.rail.Detach(b.rail.First)
	b.size--
	return item, true
}

func (b *Bucket[A]) RemoveOne() A {
	item, present := b.Take()
	if !present {
		panic("empty bucket")
	}
	return item
}

func (b *Bucket[A]) Values() []A {
	items := make([]A, b.size)
	var i int
	b.rail.First.Visit(func(item A) {
		items[i] = item
		i++
	})
	return items
}

func (b *Bucket[A]) Drain() []A {
	items := make([]A, b.size)
	for i := 0; i < len(items); i++ {
		items[i] = b.RemoveOne()
	}
	return items
}

func (b *Bucket[A]) Duplicate() *Bucket[A] {
	other := Create[A]()
	b.Visit(func(item A) {
		other.Add(item)
	})
	return other
}
