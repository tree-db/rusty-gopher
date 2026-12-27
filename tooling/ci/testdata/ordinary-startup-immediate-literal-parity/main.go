package main

var ledger = map[int]int{2: 3}
var firstReport int
var secondReport int
var workerSeed uint16 = 5

func init() {
	firstReport = func(m map[int]int, n int) int {
		m[2] += n
		return m[2]
	}(ledger, 4)
	stage()
}

func stage() {
	secondReport = func(m map[int]int, n int) int {
		m[2] *= n
		return m[2]
	}(ledger, 3)
}

func worker(out chan any) { out <- workerSeed }

func main() {
	out := make(chan any, 1)
	go worker(out)
	ledger[2] += 2
	println(firstReport, secondReport, ledger[2], (<-out).(uint16))
}
