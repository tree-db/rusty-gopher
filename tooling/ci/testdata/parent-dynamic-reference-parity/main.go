package main

var seed int = 6

type Strategy interface {
	Edit([]int, int) []int
}

type Step struct { N int }
func (s Step) Edit(v []int, k int) []int {
	v[0] += s.N + k
	return v
}

type Mark struct { N int }
func (m Mark) Edit(v []int, k int) []int {
	v[1] += m.N * k
	return v
}

func choose(flag bool) Strategy {
	if flag {
		return Step{N: 3}
	}
	return Mark{N: 5}
}

func worker(out chan any) {
	out <- uint16(seed)
}

func main() {
	out := make(chan any, 1)
	go worker(out)
	n := int((<-out).(uint16))
	data := []int{1, 2, 3}
	alias := data
	left := choose(n == 6).Edit(data, 2)
	left[2] = 11
	right := choose(n != 6).Edit(alias, 4)
	right[0] += 7
	println(alias[0], data[1], alias[2], left[0], right[2], n)
}
