package main

import (
	"iter"
	"slices"
	"strings"
)

func main() {
	produced := 0
	var numbers iter.Seq[int] = func(yield func(int) bool) {
		for i := 1; i <= 3; i++ {
			if !yield(i * 10) {
				return
			}
			produced++
		}
	}
	values := slices.Collect(numbers)
	println(produced, len(values), cap(values), values[0], values[2])

	words := strings.SplitSeq("north::south::::", "::")
	alias := words
	parts := slices.Collect(alias)
	println(len(parts), cap(parts))
	for _, part := range parts {
		println("[" + part + "]")
	}

	runes := slices.Collect(strings.SplitSeq("Aé", ""))
	println(len(runes), cap(runes), len(runes[0]), len(runes[1]))
	empty := slices.Collect(strings.SplitSeq("", ""))
	println(empty == nil, len(empty), cap(empty))

	for first := range strings.SplitSeq("red|green|blue", "|") {
		println("first", first)
		break
	}
}
