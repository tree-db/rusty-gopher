package main

type Echoer[T any] interface { Echo(T) T }
type Box[T any] struct { Value T }

func (b Box[T]) Echo(v T) T { return v }

func relay[T any](e Echoer[T],v T) T {
	bound:=e.Echo
	method:=Echoer[T].Echo
	return bound(method(e,v))
}

func localBox[T any](v T) (any,func(any) bool) {
	type Local struct {
		Value T
		Next *Local
	}
	value:=Local{Value:v}
	return value,func(candidate any) bool {
		_,ok:=candidate.(Local)
		return ok
	}
}

func localTag[T any]() any {
	type Tag int
	return Tag(1)
}

func main() {
	println(relay[int](Box[int]{Value:1},7),relay[string](Box[string]{Value:"x"},"hello"))

	a,checkA:=localBox(1)
	b,checkB:=localBox("other")
	c,checkC:=localBox(2)
	println(checkA(a),checkA(b),checkA(c),checkB(a),checkB(b),checkC(a))

	println(localTag[int]()==localTag[int](),localTag[int]()==localTag[string]())
}
