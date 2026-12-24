package main

type counter struct {
	total int
}

func (c *counter) step(n int) int {
	c.total += n
	return c.total
}

type prefix struct {
	text string
}

func (p prefix) step(s string) string {
	return p.text + s
}

func exercise[T any](left, right interface{ step(T) T }, arg T) (T, T, T) {
	saved := left.step
	explicit := (interface{ step(T) T }).step
	left = right
	one := saved(arg)
	two := left.step(arg)
	three := explicit(right, arg)
	return one, two, three
}

func main() {
	a, b := &counter{total: 3}, &counter{total: 10}
	x, y, z := exercise[int](a, b, 2)
	println(x, y, z, a.total, b.total)
	u, v, w := exercise[string](prefix{text: "a"}, prefix{text: "b"}, "!")
	println(u, v, w)
}
