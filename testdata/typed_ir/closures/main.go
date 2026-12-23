package main

type Box[T ~int] struct {
	Value T
}

func (b Box[T]) Get() T { return b.Value }
func (b *Box[T]) Add(delta T) T {
	b.Value += delta
	return b.Value
}

func counter(start int) (func(int) int, func() int) {
	value := start
	makeStep := func() func(int) int {
		return func(delta int) int {
			value += delta
			return value
		}
	}
	return makeStep(), func() int { return value }
}

func main() {
	step, read := counter(4)
	println(step(3), read(), step(2), read())
	box := Box[int]{Value: 7}
	get, add := box.Get, box.Add
	box.Value = 20
	expr := Box[int].Get
	println(get(), add(3), expr(box))

	var calls []func() int
	for i := 0; i < 3; i++ {
		calls = append(calls, func() int { return i })
	}
	println(calls[0](), calls[1](), calls[2]())

	var recur func(int) int
	println(recur == nil)
	recur = func(n int) int {
		if n == 0 {
			return 1
		}
		return n * recur(n-1)
	}
	println(recur(4))
}
