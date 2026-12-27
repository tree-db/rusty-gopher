package main

var audit = map[int]int{1: 1}
var workerSeed uint16 = 7

func worker(out chan any) { out <- workerSeed }

func main() {
	rows := map[int]int{1: 3}
	vals := []int{4, 5}
	out := make(chan any, 1)
	go worker(out)

	func(m map[int]int) int {
		m[1] += 4
		audit[1] += m[1]
		return m[1]
	}(rows)

	func(m map[int]int, s []int) (int, []int) {
		m[1] *= 2
		s[0] += m[1]
		return m[1], s
	}(rows, vals)

	kept := func(m map[int]int, s []int) int {
		m[1] += s[0]
		return m[1]
	}(rows, vals)

	println(rows[1], vals[0], audit[1], kept, (<-out).(uint16))
}
