package main

var seed int = 5
var audit = map[int]int{1: 10}

func add(rows map[int]int, n int) int {
	rows[3] += n
	audit[1]++
	return rows[3]
}

func multiply(rows map[int]int, n int) int {
	rows[3] *= n
	audit[1] += 2
	return rows[3]
}

func conditional(rows map[int]int, yes bool) int {
	if yes {
		rows[3] += 5
		audit[1] += 4
	}
	return rows[3]
}

func bump[T ~int](rows []T, n T) []T {
	rows[1] += n
	return rows
}

func helper(rows []int) int {
	apply := bump[int]
	next := apply(rows, 3)
	next[0] = 9
	again := apply(rows, 1)
	return again[1] + next[0]
}

func worker(out chan any) { out <- uint16(seed) }

func main() {
	rows := map[int]int{3: 2}
	plus := add
	times := multiply
	check := conditional
	out := make(chan any, 1)
	go worker(out)

	a := plus(rows, 4)
	b := times(rows, 3)
	plus(rows, 2)
	n := int((<-out).(uint16))
	(check)(rows, n > 0 && n < 9)
	caller := rows[3]
	auditAfter := audit[1]

	data := []int{1, 4}
	result := helper(data)
	first := data[0]
	second := data[1]
	println(a, b, caller, auditAfter, result, first, second, n)
}
