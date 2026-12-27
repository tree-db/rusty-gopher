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

func apply(before int, f func(int) []int, after int) ([]int, int) {
	one := f(before)
	snap := one[0]
	copied := f
	two := copied(after)
	return two, snap
}

func fromOrdinary(owner Ledger, marks map[int]int) ([]int, int) {
	root := owner.Add
	copied := root
	return apply(tick(marks, 2, 3), copied, tick(marks, 3, 1))
}

func worker(out chan any) { out <- uint16(23) }

func main() {
	marks := map[int]int{1: 2}
	rowsA := []int{4, 12}
	rowsB := []int{6, 14}
	ownerA := Ledger{Rows: rowsA}
	ownerB := Ledger{Rows: rowsB}
	out := make(chan any, 1)
	go worker(out)
	a, s1 := fromOrdinary(ownerA, marks)
	pre := marks[1]
	root := ownerB.Add
	copied := root
	ownerB.Rows = []int{70, 71}
	b, s2 := apply(tick(marks, 4, 2), copied, tick(marks, 2, 5))
	a[1] += 3
	b[0] += 7
	println(s1, pre, s2, marks[1], rowsA[0], rowsA[1], rowsB[0], rowsB[1], a[0], a[1], b[0], b[1], ownerB.Rows[0], (<-out).(uint16))
}
