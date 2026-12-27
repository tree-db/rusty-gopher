package main

func worker(n *int, out chan int) { *n += 4; out <- *n }

func main() {
	n := 11
	out := make(chan int, 1)
	count := 2
	items := []int{3, 5}
	old := items
	go worker(&n, out)

	first := func(delta int) int {
		count += delta
		items[1] += count
		return items[1]
	}(3)
	second := func(delta int) int {
		count += delta
		items = []int{count * 2, count * 3}
		return items[1]
	}(2)

	old[0] += 4
	items[0] += 2
	got := <-out
	println(first, second, count, old[0], old[1], items[0], items[1], got, n)
}
