package main

func Choose(value int) int {
	select {
	default:
		return value + 1
	}
}

func discard(value int) {}

func Launch(value int) int {
	go discard(value)
	return value + 2
}

func Combine(value int) int {
	return Choose(value) + Launch(value)
}

func Plain(value int) int {
	return value * 3
}

func Dormant(value int) int {
	select {
	default:
		return value - 1
	}
}

func Generic[T ~int](value T) T {
	return value
}
