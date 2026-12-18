package consumer

import "example.invalid/plain-type-alias/shape"

type View = shape.Second
type View2 = View

type Envelope struct{ Inner View2 }

func Position(file uint32, off uint64, hint uint32, sub uint16) (View, uint64, bool) {
	other := shape.New(file, off, hint, sub)
	record := View2{File: file, Off: off, Hint: hint, Sub: sub}
	values := []View2{record, other}
	first := values[0]
	packed := first.AliasPacked()
	mutated := View(shape.Copy(first))
	envelope := Envelope{Inner: mutated}
	return envelope.Inner, packed, first == other && first != mutated
}

func Zero() View {
	return shape.Zero()
}

func Pointer(file uint32, off uint64, hint uint32, sub uint16) (View, View) {
	original := View{File: file, Off: off, Hint: hint, Sub: sub}
	alias := &original
	before := *alias
	alias.SetSub(sub + 1)
	return before, *alias
}
