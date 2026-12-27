package main

type Counter struct{ Rows []int }

func (c Counter) Add(d int) []int {
	c.Rows[0] += d
	return c.Rows
}

func apply(f func(int) []int, x, y, z int) ([]int, []int, []int, int, int) {
	l := f
	tail := l
	one := l(x)
	s1 := one[0]
	two := f(y)
	s2 := two[0]
	three := tail(z)
	return one, two, three, s1, s2
}

func worker(out chan any) { out <- uint16(17) }

func main() {
	rows := []int{3, 7}
	otherRows := []int{20, 40}
	owner := Counter{Rows: rows}
	otherOwner := Counter{Rows: otherRows}
	out := make(chan any, 1)
	go worker(out)
	root := owner.Add
	copyA := root
	copyB := copyA
	wrong := otherOwner.Add
	alt := wrong
	owner.Rows = []int{70, 80}
	before := copyB(2)
	pre := before[0]
	a, b, c, first, second := apply(copyA, 3, 4, 5)
	z := alt(6)
	snapz := z[0]
	a[1] += 4
	c[0] += 2
	println(pre, first, second, snapz, rows[0], rows[1], before[0], a[0], b[1], c[0], otherRows[0], owner.Rows[0], (<-out).(uint16))
}
