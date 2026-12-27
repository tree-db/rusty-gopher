package main

var ledger = map[int]int{2: 5}
var firstReport int
var secondReport int
var workerSeed uint16 = 9

func init() {
	firstReport = func(rows map[int]int, delta int) int {
		rows[2] += delta
		return rows[2]
	}(ledger, 3)
	stage()
}

func stage() {
	secondReport = func(rows map[int]int, factor int) int {
		rows[2] *= factor
		return rows[2]
	}(ledger, 2)
}

func worker(out chan any) { out <- workerSeed }

func main() {
	out := make(chan any, 1)
	go worker(out)
	apply := func(rows map[int]int, delta int) map[int]int {
		rows[2] += delta
		return rows
	}
	a := apply(ledger, 4)
	first := a[2]
	b := apply(ledger, 6)
	second := b[2]
	a[2] += 3
	b[1] = 7
	println(firstReport, secondReport, first, second, ledger[2], a[1], b[2], (<-out).(uint16))
}
