// Package chain is a small authored compiler regression fixture.
package chain

type Link[V any] struct {
	Item         V
	Before, Next *Link[V]
}

type Holder[V any] struct {
	First, Last *Link[V]
}

func Start[V any]() *Holder[V] {
	return &Holder[V]{}
}

func (h *Holder[V]) Add(v V) {
	h.Link(&Link[V]{Item: v})
}

func (h *Holder[V]) Link(n *Link[V]) {
	n.Next = nil
	n.Before = h.Last
	if h.Last != nil {
		h.Last.Next = n
	} else {
		h.First = n
	}
	h.Last = n
}

func (n *Link[V]) Visit(show func(V)) {
	current := n
	for current != nil {
		show(current.Item)
		current = current.Next
	}
}

func (h *Holder[V]) Detach(n *Link[V]) {
	if n.Next != nil {
		n.Next.Before = n.Before
	} else {
		h.Last = n.Before
	}
	if n.Before != nil {
		n.Before.Next = n.Next
	} else {
		h.First = n.Next
	}
}
