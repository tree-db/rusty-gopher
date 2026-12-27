package main

type Ledger struct {
 Rows map[int]int
 Bias int
}

func (l Ledger) Adjust(n int) int {
 l.Rows[1] += l.Bias + n
 return l.Rows[1]
}

func prepared(rows map[int]int, bias int) Ledger {
 return Ledger{Rows: rows, Bias: bias}
}

type Buffer struct { Values []int }

func (b *Buffer) Shift(n int) []int {
 b.Values[1] += n + b.Values[0]
 return b.Values
}

func worker(out chan any) { out <- uint16(8) }

func main() {
 rows := map[int]int{1: 4}
 ledger := Ledger{Rows: rows, Bias: 3}
 data := []int{2, 3}
 buf := Buffer{Values: data}
 out := make(chan any, 1)
 go worker(out)
 first := Ledger.Adjust(ledger, 2)
 ledger.Bias = 7
 Ledger.Adjust(ledger, 1)
 computed := Ledger.Adjust(prepared(rows, 2), 3)
 left := (*Buffer).Shift(&buf, 1)
 left[0] += 4
 right := (*Buffer).Shift(&buf, 2)
 right[0]++
 println(first, computed, rows[1], ledger.Bias, data[0], data[1], left[0], left[1], right[0], right[1], (<-out).(uint16))
}
