package main

type Ledger struct {
	Rows map[int]int
	Offset int
}

func (l Ledger) Add(delta int) int {
	l.Rows[1] += delta + l.Offset
	return l.Rows[1]
}

type Basket struct {
	Items []int
}

func (p *Basket) Step(i int) int {
	p.Items[i] += 4
	return p.Items[i]
}

func worker(out chan any) { out <- uint16(6) }

func main() {
	rows := map[int]int{1: 3}
	ledger := Ledger{Rows: rows, Offset: 2}
	add := ledger.Add

	p := new(Basket)
	p.Items = []int{2, 5}
	old := p
	step := p.Step

	out := make(chan any, 1)
	go worker(out)

	ledger.Offset = 9
	ledger.Rows = map[int]int{1: 20}
	p = new(Basket)
	p.Items = []int{30, 40}

	a := add(4)
	b := add(1)
	x := step(1)
	y := step(0)

	seenRows := rows[1]
	newRows := ledger.Rows[1]
	oldOne := old.Items[1]
	oldZero := old.Items[0]
	newOne := p.Items[1]
	println(a, b, seenRows, newRows, x, y, oldOne, oldZero, newOne, (<-out).(uint16))
}
