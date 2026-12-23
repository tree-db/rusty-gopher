package main

type Integer interface {
	~int | ~int64
}

func sum[T Integer](n T) T {
	if n == 0 {
		return 0
	}
	return n + sum(n-1)
}

func transform[A Integer, B Integer](x A, y B) (A, B) {
	return sum(x+1), sum(y-1)
}

func main() {
	x, y := transform(3, int64(5))
	println(x, y)
	f := sum[int64]
	println(sum(6), f(3))
}
