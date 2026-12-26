package main

var delta uint16 = 6
var totals = map[int]int{1: 2}

type Book struct {
    rows map[int]int
}

func (b Book) Add(key, n int) int {
    b.rows[key] += n
    totals[key] += b.rows[key]
    return totals[key]
}

type Tracker struct {
    items []int
}

func (p *Tracker) Bump(key, n int) int {
    p.items[key] += n
    return p.items[key]
}

func (p *Tracker) Score(n int) int {
    return p.Bump(1, n) + p.items[0]
}

func worker(out chan any) {
    out <- delta
}

func main() {
    b := Book{rows: map[int]int{1: 3}}
    p := new(Tracker)
    p.items = []int{4, 5}
    out := make(chan any, 1)
    go worker(out)
    d := int((<-out).(uint16))
    a := b.Add(1, d)
    c := p.Score(d + 1)
    println(a, b.rows[1], c, p.items[1], totals[1], d)
}
