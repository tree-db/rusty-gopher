package main

type Box struct {
	values [2]int
}

func overwrite(p *int, n int) int {
	*p = n
	return n + 1
}

func main() {
	x := Box{values: [2]int{2, 5}}
	p := &x.values[0]
	q := &x.values[1]
	x.values[0], x.values[1] = x.values[1], x.values[0]
	println(*p, *q)
	i := 0
	x.values[i], i = overwrite(q, 10), 1
	println(x.values[0], x.values[1], i)
}
