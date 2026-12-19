package main

import "fmt"

type row struct{ x int }

func (r row) value() int { return r.x }
func use(p *row, b []byte) int {
	b[0] = 7
	fmt.Println("mutated", b[0])
	return p.value()
}
func run(n int, p *row, b []byte) int { return 10/n + use(p, b) }
func main() {
	r := row{5}
	b := []byte{8}
	_ = run(0, &r, b)
}
