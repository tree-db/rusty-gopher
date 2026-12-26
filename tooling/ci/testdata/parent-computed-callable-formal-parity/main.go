package main

type Ledger struct {
 Rows map[int]int
 Bias int
}

func (l Ledger) Adjust(n int) int {
 l.Rows[1] += l.Bias + n
 return l.Rows[1]
}

func use(action func(int) int, owner *Ledger, a, b int) int {
 owner.Bias = 40
 owner.Rows = map[int]int{1: 90}
 first := action(a)
 second := action(b)
 return first*100 + second
}

type Shelf struct { Values []int }

func (s Shelf) Shift(n int) []int {
 s.Values[1] += n + s.Values[0]
 return s.Values
}

func collect(action func(int) []int, n int) []int {
 first := action(n)
 first[0] += 4
 second := action(3)
 return second
}

func worker(out chan any) { out <- uint16(8) }

func main() {
 oldLeft := map[int]int{1: 2}
 left := Ledger{Rows: oldLeft, Bias: 3}
 oldRight := map[int]int{1: 4}
 right := Ledger{Rows: oldRight, Bias: 5}
 data := []int{1, 2}
 shelf := Shelf{Values: data}
 out := make(chan any, 1)
 go worker(out)
 x := use(left.Adjust, &left, 1, 2)
 y := use(right.Adjust, &right, 3, 4)
 alias := collect(shelf.Shift, 4)
 alias[0] += 2
 println(x, y, oldLeft[1], left.Rows[1], left.Bias, oldRight[1], right.Rows[1], right.Bias, data[0], data[1], alias[0], alias[1], (<-out).(uint16))
}
