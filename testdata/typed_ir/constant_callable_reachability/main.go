package main

func dormant[T any](value T) T { return value }

func arrayWithEffect(calls *int) [4]int {
	(*calls)++
	return [4]int{}
}

func values(yield func(int) bool) {
	if !yield(1) {
		return
	}
	yield(2)
}

func main() {
	latent := 17
	meter := 4
	f := func() int {
		return meter + len([2]func(int) int{
			dormant[int],
			func(x int) int { return x + latent },
		})
	}
	sum := 0
	for v := range values {
		sum += v + cap(&[3]func(int) int{
			dormant[int],
			func(x int) int { return latent - x },
		})
	}
	calls := 0
	size := len(arrayWithEffect(&calls))
	println(f(), sum, size, calls)
}
