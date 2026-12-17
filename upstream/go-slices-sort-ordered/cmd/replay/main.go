package main

import (
	"fmt"
	sl "slices"

	"example.org/ordered-slices-replay/official"
)

type Numbers []int

func selectPart(x []int, calls []int) []int {
	count := calls[0]
	calls[0] = count + 1
	x[1] = -9
	return x[1:4:5]
}

func unsignedExample() {
	var missing []uint64
	sl.Sort(missing)
	empty := make([]uint64, 0, 3)
	sl.Sort(empty)
	fmt.Println(missing == nil, empty == nil, cap(empty))
	wide := []uint64{18446744073709551615, 1, 9223372036854775808, 0, 9223372036854775807}
	sl.Sort(wide)
	for _, v := range wide {
		fmt.Println(v)
	}
	short := []int8{127, -128, 23, -7, 0, -128}
	sl.Sort(short)
	for _, v := range short {
		fmt.Println(v)
	}
	named := Numbers{23, 3, -90, 7}
	sl.Sort[Numbers, int](named)
	for _, v := range named {
		fmt.Println(v)
	}
}

func floatFreeIntCases() {
	for size := 0; size <= 80; size++ {
		for kind := 0; kind < 6; kind++ {
			data := make([]int, size+4, size+9)
			all := data[:cap(data)]
			v := uint64(size + kind + 1)
			for i := 0; i < len(all); i++ {
				v ^= v << 13
				v ^= v >> 7
				v ^= v << 17
				x := int(v)
				if kind == 1 {
					x = i / 2
				} else if kind == 2 {
					x = -i
				} else if kind == 3 {
					x = i % 5
				} else if kind == 4 {
					x = -9223372036854775808
					if i%2 == 0 {
						x = 9223372036854775807
					}
				} else if kind == 5 {
					x = 11
				}
				all[i] = x
			}
			// The view leaves two elements on either side of its
			// visible window and one hidden element within its cap.
			view := all[2 : size+2 : size+3]
			official.Ints(view)
			fmt.Println("ints", size, kind, len(view), cap(view))
			for _, item := range all {
				fmt.Println(item)
			}
		}
	}
}

func byteStringCases() {
	words := []string{"\xff", "b", "b\x00", "", "A", "\x80", "é", "☃", "\x00", "a\xff", "aba", "a", "\xfe"}
	for size := 0; size <= 42; size++ {
		data := make([]string, size+4)
		for i := 0; i < len(data); i++ {
			offset := (i*7 + size*11 + i*i) % len(words)
			data[i] = words[offset]
		}
		alias := data[:]
		view := data[1 : size+1 : size+2]
		official.Strings(view)
		fmt.Println("strings", size, len(view), cap(view))
		for _, item := range alias {
			fmt.Println(len(item), item)
		}
	}
}

func main() {
	calls := []int{0}
	x := []int{45, 97, 3, -2, 87}
	sl.Sort(selectPart(x, calls))
	for _, item := range x {
		fmt.Println(item)
	}
	fmt.Println(calls[0])
	unsignedExample()
	floatFreeIntCases()
	byteStringCases()
}
