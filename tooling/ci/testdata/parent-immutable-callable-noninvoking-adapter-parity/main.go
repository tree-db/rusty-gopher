package main

type Strategy interface{ Current() int }
type Dormant struct{ Marks map[int]int }
type Active struct{ N int }
type Ledger struct{ Rows []int }

func (l Ledger) Add(n int) int {
 l.Rows[0] += n
 return l.Rows[0]
}
func tick(marks map[int]int, scale, add int) int {
 marks[1] = marks[1]*scale + add
 return marks[1]
}
func apply(before int, f func(int) int, after int) (int, int) {
 first := f(before)
 copied := f
 second := copied(after)
 return first, second
}
func (a Dormant) Current() int {
 a.Marks[1] = a.Marks[1]*100 + 99
 first, second := fromOrdinary(Ledger{Rows: []int{2}}, a.Marks, false)
 return first + second
}
func (b Active) Current() int { return b.N }
func fromOrdinary(owner Ledger, marks map[int]int, register bool) (int, int) {
 if register { _ = Strategy(Dormant{Marks: marks}) }
 root := owner.Add
 copied := root
 return apply(tick(marks, 2, 4), copied, tick(marks, 3, 2))
}
func worker(out chan any) { out <- uint16(9) }

func main() {
 marks := map[int]int{1: 3}
 rowsA, rowsB := []int{5, 12}, []int{7, 14}
 ownerA, ownerB := Ledger{Rows: rowsA}, Ledger{Rows: rowsB}
 out := make(chan any, 1)
 go worker(out)
 first, second := fromOrdinary(ownerA, marks, true)
 root := ownerB.Add
 copied := root
 ownerB.Rows = []int{100, 101}
 third, fourth := apply(tick(marks, 4, 1), copied, tick(marks, 2, 3))
 rowsA[0] += 2
 rowsB[0] += 5
 active := Strategy(Active{N: 17}).Current()
 println(first, second, third, fourth, marks[1], rowsA[0], rowsB[0], ownerB.Rows[0], active, (<-out).(uint16))
}
