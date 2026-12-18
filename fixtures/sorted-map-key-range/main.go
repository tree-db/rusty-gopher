package main

import (
	"fmt"
	m "maps"
	s "slices"
)

func source(x map[string]int) map[string]int {
	fmt.Println("map evaluated")
	return x
}
func main() {
	var none map[string]int
	for range s.Sorted(m.Keys(source(none))) {
		fmt.Println("unexpected nil entry")
	}
	for range s.Sorted(m.Keys(make(map[string]int))) {
		fmt.Println("unexpected empty entry")
	}
	words := map[string]int{"\xff": 1, "z": 2, "\x00": 3}
	for i, k := range s.Sorted(m.Keys(source(words))) {
		fmt.Println(i, fmt.Sprintf("%q", k))
		delete(words, "z")
		words["a"] = 5
	}
	nums := map[int]string{-7: "a", 2: "b", 100: "c"}
	for i := range s.Sorted(m.Keys(nums)) {
		fmt.Println(i)
	}
	for _, k := range s.Sorted(m.Keys(nums)) {
		if k == -7 {
			continue
		}
		fmt.Println(k)
		break
	}
}
