package records

type Packet[T any] struct {
	Fixed [2]T
	View []T
	Link *T
}

func Make[T any](fixed [2]T, view []T, link *T) Packet[T] {
	return Packet[T]{Fixed: fixed, View: view, Link: link}
}

func Update[T any](p Packet[T], fixed, shared, pointer T) Packet[T] {
	p.Fixed[0] = fixed
	p.View[1] = shared
	*p.Link = pointer
	p.View = p.View[1:]
	return p
}

func Expose[T any](p Packet[T]) ([2]T, []T, *T) {
	return p.Fixed, p.View, p.Link
}

func Replace[T any](dst *Packet[T], replacement Packet[T]) {
	*dst = replacement
}
