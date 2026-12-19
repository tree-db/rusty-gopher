package main

import (
	"fmt"
	"iter"
	"slices"
	"strconv"

	"github.com/min0625/go-exp/iterx"
)

func panics(run func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	run()
	return
}

func main() {
	owner := []int{99, 20, 30, 4, 98}
	header := owner[1:4:4]
	values := slices.Values(header)
	header = []int{777}
	maps, predicates := 0, 0
	mapped := iterx.Map(values, func(x int) int {
		maps++
		if x == 20 {
			owner[2] = 31
		}
		return x * 10
	})
	filtered := iterx.Filter(mapped, func(x int) bool {
		predicates++
		return x >= 200
	})
	fmt.Printf("lazy:%d:%d:%d\n", maps, predicates, header[0])
	for x := range filtered {
		fmt.Printf("early:%d\n", x)
		break
	}
	fmt.Printf("stopped:%d:%d:%d\n", maps, predicates, owner[2])
	got := slices.Collect(mapped)
	fmt.Printf("replay:%v:%d:%d\n", got, maps, predicates)
	got[0] = 999
	fmt.Printf("detached:%d:%d\n", got[0], owner[1])
	owner[1] = 6
	owner[2] = 61
	fmt.Printf("live:%v:%d:%d:%d\n", slices.Collect(filtered), owner[1], maps, predicates)

	var noSeq iter.Seq[int]
	var noMap func(int) int
	var noFilter func(int) bool
	empty := slices.Values([]int{})
	nm := iterx.Map(noSeq, noMap)
	nf := iterx.Filter(noSeq, noFilter)
	fmt.Printf("nilseq:%t:%t:%t:%t:%t\n", noSeq == nil, nm == nil, nf == nil,
		panics(func() { _ = slices.Collect(nm) }), panics(func() { _ = slices.Collect(nf) }))
	fmt.Printf("nilcb:%t:%t:%t:%t\n",
		slices.Collect(iterx.Map(empty, noMap)) == nil, slices.Collect(iterx.Filter(empty, noFilter)) == nil,
		panics(func() { _ = slices.Collect(iterx.Map(values, noMap)) }),
		panics(func() { _ = slices.Collect(iterx.Filter(values, noFilter)) }))
	for _, size := range []int{0, 1, 3, 17, 32, 33, 64, 65, 257} {
		ints := make([]int, size)
		for i := range ints {
			ints[i] = i - size
		}
		ic := slices.Collect(iterx.Map(slices.Values(ints), func(x int) int { return x }))
		sc := slices.Collect(iterx.Map(slices.Values(ints), strconv.Itoa))
		fmt.Printf("caps:%d:%d:%d:%t:%d:%d:%t\n", size, len(ic), cap(ic), ic == nil, len(sc), cap(sc), sc == nil)
	}
	words := []string{"omit", "A\x00\xff", "B\x80"}
	words[0] = "X"
	for _, x := range slices.Collect(iterx.Filter(slices.Values(words[1:]), func(x string) bool { return x != "" })) {
		fmt.Printf("raw:%x\n", x)
	}
}
