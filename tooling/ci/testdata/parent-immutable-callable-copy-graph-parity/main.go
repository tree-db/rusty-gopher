package main

type Counter struct{ Rows []int }

func (c Counter) Add(d int) []int {
	c.Rows[0] += d
	return c.Rows
}

func worker(out chan any) { out <- uint16(13) }

func main() {
	firstRows := []int{3, 8}
	secondRows := []int{20, 31}
	owner := Counter{Rows: firstRows}
	out := make(chan any, 1)
	go worker(out)
	base := owner.Add
	left := base
	right := base
	tail := left
	owner.Rows = secondRows
	other := owner.Add
	twin := other
	owner.Rows = []int{80, 90}
	literal := func(rows []int, d int) []int {
		rows[1] += d
		return rows
	}
	a := literal
	b := a
	c := literal
	r0 := base(2)
	s0 := r0[0]
	r1 := left(3)
	s1 := r1[0]
	r2 := right(4)
	s2 := r2[0]
	r3 := tail(5)
	s3 := r3[0]
	o := twin(6)
	so := o[0]
	x := a(firstRows, 7)
	sx := x[1]
	y := b(firstRows, 9)
	sy := y[1]
	z := c(firstRows, 11)
	sz := z[1]
	x[0] += 2
	y[1] += 1
	println(s0, s1, s2, s3, so, sx, sy, sz, firstRows[0], firstRows[1], secondRows[0], owner.Rows[0], r0[0], r3[1], z[0], z[1], (<-out).(uint16))
}
