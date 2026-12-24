package main

import layout "unsafe"

type Narrow = uint16
type Wide uint64

type Inner[T any] struct {
	Tag byte
	Value T
}

type Outer[T any] struct {
	Prefix byte
	Inner[T]
}

func touch(calls *int) {
	*calls = *calls + 1
}

func makeOuter[T any](calls *int) Outer[T] {
	touch(calls)
	return Outer[T]{}
}

func dimensions[T any](calls *int) (uintptr, uintptr, uintptr, uintptr) {
	return layout.Sizeof(makeOuter[T](calls)),
		layout.Alignof(makeOuter[T](calls)),
		layout.Offsetof(makeOuter[T](calls).Inner),
		layout.Offsetof(makeOuter[T](calls).Value)
}

func main() {
	calls := 0
	a, b, c, d := dimensions[Narrow](&calls)
	println(a, b, c, d)
	a, b, c, d = dimensions[Wide](&calls)
	println(a, b, c, d)
	println(layout.Sizeof(makeOuter[Narrow](&calls)),
		layout.Alignof(makeOuter[Wide](&calls)),
		layout.Offsetof(makeOuter[Wide](&calls).Value))
	println(calls)
	touch(&calls)
	println(calls)
}
