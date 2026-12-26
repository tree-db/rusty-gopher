package main

type Transform interface {
	Apply(int) int
}

type Table struct {
	Values map[int]int
}

func (t Table) Apply(k int) int {
	t.Values[k] += k
	return t.Values[k]
}

type Buffer struct {
	Values []int
}

func (b Buffer) Apply(k int) int {
	b.Values[1] += k
	return b.Values[1]
}

func worker(out chan any) {
	out <- uint16(5)
}

func main() {
	out := make(chan any, 1)
	go worker(out)
	n := int((<-out).(uint16))
	var strategy Transform
	if n > 3 {
		strategy = Table{Values: map[int]int{n: 7}}
	} else {
		strategy = Buffer{Values: []int{0, 6}}
	}
	a := strategy.Apply(n)
	total := 0
	first, second := 0, 0
	for i := 0; i < 2; i++ {
		var next Transform
		if i == 0 {
			next = Buffer{Values: []int{0, 3}}
		} else {
			next = Table{Values: map[int]int{2: 5}}
		}
		value := next.Apply(i + 1)
		if i == 0 {
			first = value
		} else {
			second = value
		}
		total += value
	}
	println(a, first, second, total, n)
}
