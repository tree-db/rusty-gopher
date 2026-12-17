package main

import (
	"example.org/mapport/ledger"
	"fmt"
)

func main() {
	var nm map[string]int
	var v, ok = (nm["missing"])
	fmt.Println(nil == nm, v, ok, len(nm))
	delete(nm, ledger.Key())
	clear(nm)
	m := make(map[int]int, ledger.Hint())
	m[-4] = 0
	m[2] = m[-4] + 7
	x, has := m[-4]
	fmt.Println(m != nil, x, has, m[2], len(m))
	delete(m, -4)
	_, has = m[-4]
	fmt.Println(has)
	b := ledger.New()
	alias := b
	ledger.Commit(alias)
	v, ok = ledger.Read(b, "new")
	fmt.Println(v, ok, len(b.M), b.A[0], b.M["old"])
	alias.M = nil
	fmt.Println(alias.M == nil, b.M != nil)
}
