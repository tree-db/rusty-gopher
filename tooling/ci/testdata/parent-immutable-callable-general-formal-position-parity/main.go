package main

type Ledger struct{ Rows []int }

func (l Ledger) Add(n int) []int {
	l.Rows[0] += n
	return l.Rows
}

func tick(marks map[int]int, scale, add int) int {
	marks[1] = marks[1]*scale + add
	return marks[1]
}

func middle(before int, f func(int) []int, after int) ([]int, int) {
	one := f(before)
	snap := one[0]
	two := f(after)
	return two, snap
}

func last(before, after int, f func(int) []int) ([]int, int) {
	one := f(before)
	snap := one[0]
	copied := f
	two := copied(after)
	return two, snap
}

func worker(out chan any) { out <- uint16(17) }

func main() {
	marks := map[int]int{1: 1}
	rowsA := []int{5, 20}
	rowsB := []int{7, 30}
	ownerA := Ledger{Rows: rowsA}
	ownerB := Ledger{Rows: rowsB}
	rootA := ownerA.Add
	copyA := rootA
	rootB := ownerB.Add
	copyB := rootB
	ownerA.Rows = []int{90, 91}
	out := make(chan any, 1)
	go worker(out)
	a, s1 := middle(tick(marks, 2, 1), copyA, tick(marks, 3, 2))
	pre := marks[1]
	var b []int
	var s2 int
	if pre > 0 {
		b, s2 = last(tick(marks, 4, 3), tick(marks, 2, 4), copyB)
	}
	a[1] += 2
	b[0] += 4
	println(s1, pre, s2, marks[1], rowsA[0], rowsA[1], rowsB[0], rowsB[1], a[0], a[1], b[0], b[1], ownerA.Rows[0], (<-out).(uint16))
}
