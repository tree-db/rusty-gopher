package main

var workerSeed uint16 = 6

func worker(out chan any) { out <- workerSeed }

func main() {
	count := 3
	ledger := map[int]int{1: 5}
	old := ledger
	out := make(chan any, 1)
	go worker(out)

	first := func(delta int) int {
		count += delta
		ledger[1] += count
		return ledger[1]
	}(4)

	second := func(delta int) int {
		count += delta
		ledger = map[int]int{1: count * 2}
		return ledger[1]
	}(2)

	old[1] += 3
	ledger[1] += 4
	println(first, second, count, old[1], ledger[1], (<-out).(uint16))
}
