package main

import (
	counts "bytes"
	"fmt"
)

func mutate(s []byte) byte {
	s[1] = 254
	return 254
}

func prepare() []byte {
	fmt.Println("data")
	return []byte{9, 7, 7, 6}
}

func target() byte {
	fmt.Println("needle")
	return 7
}

func text() string {
	return "x\x00xx\xff"
}

func main() {
	b := []byte{7, 8, 9}
	view := b[1:3]
	a := counts.Count(view, []byte{mutate(b)})
	fmt.Println(a, b[1])
	fmt.Println(counts.Count([]byte(text()), []byte{'x'}), counts.Count(nil, []byte{'x'}))
	fmt.Println(counts.Count(prepare(), []byte{target()}))
}
