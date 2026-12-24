package main

func scan(values []int, marks *int, digit int) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer func() { *marks = *marks*10 + digit }()
		for _, v := range values {
			if !yield(v) {
				return
			}
		}
	}
}

func pair(marks *int, a, b int) (int, int) {
	*marks = *marks*10 + 1
	return a, b
}

func find(marks *int) (int, int) {
	defer func() { *marks = *marks*10 + 9 }()
	for a := range scan([]int{1, 2}, marks, 7) {
		for b := range scan([]int{3, 4}, marks, 8) {
			if a+b == 6 {
				return pair(marks, a, b)
			}
		}
	}
	return -1, -1
}

func named(marks *int) (result int) {
	defer func() {
		result += 10
		*marks = *marks*10 + 9
	}()
	for v := range scan([]int{1, 2, 3}, marks, 7) {
		result = v
		if v == 2 {
			return
		}
	}
	return
}

func main() {
	marks := 0
	a, b := find(&marks)
	println(a, b, marks)
	marks = 0
	v := named(&marks)
	println(v, marks)
}
