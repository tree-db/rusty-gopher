package main

type Data []int
type Counter struct{ Rows []int }

func (c Counter) Add(n int) int {
 c.Rows[0] += n
 return c.Rows[0]
}
func tick(marks map[int]int, digit int, answer bool) bool {
 marks[1] = marks[1]*10 + digit
 return answer
}
func before(ok bool, f func(int) int, data []int) int {
 n := data[0]
 if ok { n += 2 }
 v := f(n)
 data[0] += v
 return v
}
func after(f func(int) int, data []int, ok bool) int {
 n := data[0]
 if ok { n += 5 }
 v := f(n)
 data[0] += v
 return v
}
func worker(out chan any) { out <- uint16(23) }

func main() {
 marks := map[int]int{1: 1}
 rowsA, rowsB := []int{4, 12}, []int{6, 14}
 dataA, dataB := Data{3, 8}, Data{4, 9}
 ownerA, ownerB := Counter{Rows: rowsA}, Counter{Rows: rowsB}
 rootA := ownerA.Add
 copyA := rootA
 out := make(chan any, 1)
 go worker(out)
 a := before(tick(marks, 1, true) && tick(marks, 2, false), copyA, dataA)
 rootB := ownerB.Add
 copyB := rootB
 ownerB.Rows = []int{90, 91}
 b := after(copyB, dataB, tick(marks, 3, true) || tick(marks, 4, false))
 rowsA[0] += 2
 rowsB[0]++
 println(a, b, marks[1], rowsA[0], rowsB[0], dataA[0], dataB[0], ownerB.Rows[0], (<-out).(uint16))
}
