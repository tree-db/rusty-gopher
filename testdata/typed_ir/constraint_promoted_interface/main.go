package main

type operation interface {
	Apply(int) int
}

type tally struct{ total int }

func (t *tally) Apply(delta int) int {
	t.total += delta
	return t.total
}

type cell struct{ operation }
type route struct{ *cell }

func retain[T operation](value T) func(int) int {
	return value.Apply
}

func invoke[T operation](value T, argument func() int) int {
	return value.Apply(argument())
}

func main() {
	first := &tally{total: 2}
	second := &tally{total: 20}
	holder := &cell{operation: first}
	view := route{cell: holder}

	eager := view.Apply
	delayed := retain(view)
	holder.operation = second
	lateResult := delayed(3)
	earlyResult := eager(2)
	println(lateResult, earlyResult, first.total, second.total)

	directResult := invoke(view, func() int {
		holder.operation = first
		return 4
	})
	println(directResult, first.total, second.total)

	again := delayed(1)
	println(again, first.total, second.total)
}
