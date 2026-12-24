package main

func mark(trace *int, digit int) {
	*trace = *trace*10 + digit
}

func sequence(trace *int) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer mark(trace, 9)
		for v := 0; v < 2; v++ {
			if !yield(v) {
				return
			}
		}
	}
}

func exercise(trace *int, returnEarly bool) (r int) {
Outer:
	for i := 0; i < 3; i++ {
		mark(trace, i+1)
		for range sequence(trace) {
			defer func() {
				mark(trace, i+4)
				r = r*10 + i+4
			}()
			if i == 0 {
				continue Outer
			}
			if returnEarly {
				return 12
			}
			for w := range sequence(trace) {
				defer mark(trace, w+6)
				break Outer
			}
			mark(trace, 8)
		}
		mark(trace, 8)
	}
	mark(trace, 7)
	return 7
}

func ordinaryRange(trace *int) {
Next:
	for _, v := range [3]int{1, 2, 3} {
		mark(trace, v)
		for range sequence(trace) {
			if v == 1 {
				continue Next
			}
			break Next
		}
		mark(trace, 8)
	}
	mark(trace, 7)
}

func main() {
	trace := 0
	r := exercise(&trace, false)
	println(r, trace)
	trace = 0
	r = exercise(&trace, true)
	println(r, trace)
	trace = 0
	ordinaryRange(&trace)
	println(trace)
}
