package main

type Result []int
type Ledger struct{ Rows Result }

func (l Ledger) Add(n int) Result {
 l.Rows[0] += n
 return l.Rows
}

func tick(marks map[int]int, scale, add int) int {
 marks[1] = marks[1]*scale + add
 return marks[1]
}
func side(marks map[int]int, rows []int, scale, add int) []int {
 tick(marks, scale, add)
 return rows
}
func apply(before int, f func(int) Result, after int) Result {
 one := f(before)
 snapshot := one[0]
 two := f(after)
 two[1] += snapshot
 return two
}
func worker(out chan any) { out <- uint16(23) }

func main() {
 marks := map[int]int{1: 2}
 old := Result{4, 5}
 alternateA, alternateB := []int{8, 9}, []int{10, 11}
 owner := Ledger{Rows: old}
 root := owner.Add
 copied := root
 owner.Rows = Result{90, 91}
 out := make(chan any, 1)
 go worker(out)
 pair := [][]int{
  side(marks, alternateA, 2, 1),
  (apply(tick(marks, 3, 2), copied, tick(marks, 2, 1))),
  side(marks, alternateB, 2, 3),
 }
 pair[0][1] += 3
 pair[1][0] += 7
 pair[2][0] += 5
 println(marks[1], old[0], old[1], alternateA[0], alternateA[1], alternateB[0], alternateB[1], pair[1][0], pair[1][1], owner.Rows[0], (<-out).(uint16))
}
