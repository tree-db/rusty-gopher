package main

import "fmt"

type sample struct {
	Left  string
	Bytes []byte
	Count int
	Right string
}

func mark(trace []int, digit int, text string) string {
	trace[0] = trace[0]*10 + digit
	return text
}

func ordered(trace []int) sample {
	return sample{Right: mark(trace, 2, "right"), Left: mark(trace, 1, "left")}
}

func retained(trace []int, b []byte) sample {
	return sample{Left: mark(trace, 3, "owned"), Bytes: b}
}

type accented struct {
	Résultat string
	Zéro     int
	Mémoire  []byte
}

func literalWithNonASCIIField(trace []int) accented {
	return accented{Résultat: mark(trace, 4, "accent")}
}

func main() {
	trace := make([]int, 1)
	v := ordered(trace)
	fmt.Println(v.Left, v.Right, v.Bytes == nil, v.Count, trace[0])
	b := make([]byte, 1)
	r := retained(trace, b)
	r.Bytes[0] = 9
	fmt.Println(r.Left, r.Right == "", r.Count, trace[0], b[0])
	a := literalWithNonASCIIField(trace)
	fmt.Println(a.Résultat, a.Zéro, a.Mémoire == nil, trace[0])
}
