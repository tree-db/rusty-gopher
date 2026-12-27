package main

func worker(out chan any) { out <- uint16(6) }

func main() {
	rows := []int{2, 4}
	out := make(chan any, 1)
	go worker(out)

	add := func(v []int, delta int) []int {
		v[0] += delta
		return v
	}
	multiply := func(v []int, factor int) []int {
		v[1] *= factor
		return v
	}
	a := add(rows, 3)
	first := a[0]
	b := multiply(rows, 2)
	second := b[1]
	c := add(rows, 4)
	third := c[0]
	d := multiply(rows, 3)
	fourth := d[1]
	a[1] += 1
	b[0] += 2
	println(first, second, third, fourth, a[0], a[1], b[0], b[1], c[0], c[1], d[0], d[1], rows[0], rows[1], (<-out).(uint16))
}
