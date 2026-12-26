package main

type Basket struct {
	Stock map[int]int
}

func (b Basket) Add(k, delta int) int {
	b.Stock[k] += delta
	return b.Stock[k]
}

func worker(out chan int, n *int) {
	*n += 6
	out <- *n
}

func main() {
	basket := Basket{Stock: map[int]int{1: 4}}
	n := 9
	out := make(chan int, 1)
	go worker(out, &n)
	before := basket.Stock[1]
	after := basket.Add(1, 5)
	callerAfter := basket.Stock[1]
	got := <-out
	println(before, after, callerAfter, got, n)
}
