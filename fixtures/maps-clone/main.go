package main

import (
	"fmt"
	m "maps"
)

func getOnce(x map[string]int) map[string]int { fmt.Println("called once"); return x }
func Clone(x int) int                         { return x + 1 }
func main() {
	var nilMap map[string]int
	empty := make(map[string]int)
	fmt.Println(m.Clone(nilMap) == nil, m.Clone(empty) == nil)
	input := map[string]int{"a": 1, "b": 2}
	copy := m.Clone[map[string]int](getOnce(input))
	delete(copy, "a")
	copy["b"] = 3
	input["c"] = 4
	fmt.Println(input["a"], input["b"], input["c"], copy["a"], copy["b"], copy["c"])
	outer := map[string]map[string]int{"x": {"inner": 5}}
	next := m.Clone(outer)
	child := next["x"]
	child["inner"] = 6
	child = outer["x"]
	fmt.Println(child["inner"])
	delete(next, "x")
	fmt.Println(len(outer), len(next))
	fmt.Println(Clone(15))
}
