package main

func push(marks *int, digit int) {
	*marks = *marks*10 + digit
}

func sample(registered *int, n int) int {
	*registered = *registered + 1
	return n
}

func seq(marks *int, digit int) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer push(marks, digit)
		for i := 1; i <= 2; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func run(marks, registered *int, early bool) (out int) {
	defer func() {
		out += 100
		push(marks, 9)
	}()
	for a := range seq(marks, 7) {
		defer func() {
			out = out*10 + a
			push(marks, 3)
		}()
		for b := range seq(marks, 8) {
			defer func() {
				out = out*10 + b
				push(marks, 4)
			}()
			defer push(marks, sample(registered, b))
			if early && b == 2 {
				println(*registered)
				return 0
			}
		}
	}
	defer push(marks, 6)
	println(*registered)
	return 0
}

func main() {
	marks, registered := 0, 0
	got := run(&marks, &registered, true)
	println(got, marks, registered)
	marks, registered = 0, 0
	got = run(&marks, &registered, false)
	println(got, marks, registered)
}
