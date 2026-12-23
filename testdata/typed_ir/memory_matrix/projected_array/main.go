package main

type Row struct {
	values [3]int
	shared []int
	count  int
}

func main() {
	x := Row{values: [3]int{1, 2, 3}, shared: []int{8, 9}, count: 5}
	y := x
	s := x.values[:]
	p := &x.values[1]
	q := &s[1]
	s[1] = 17
	y.shared[0] = 21
	println(x.values[1], y.values[1], x.shared[0], p == q)
	x.values = [3]int{4, 5, 6}
	println(s[1], *p)
	z := &x.count
	x = Row{}
	*z = 31
	println(x.count, y.count, y.shared[0])
}
