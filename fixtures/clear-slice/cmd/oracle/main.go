package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"

	p "example.org/clear-slice"
)

func panics(run func()) (failed bool) {
	defer func() { failed = recover() != nil }()
	run()
	return
}

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		var n, off, ln, capacity, low, high, max int
		if _, err := fmt.Fscan(in, &n, &off, &ln, &capacity, &low, &high, &max); err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(17 + i*31)
		}
		window := data[off : off+ln : off+capacity]
		p.Window(window, low, high, max)
		fmt.Printf("%x %d %d %t\n", data, len(window), cap(window), window == nil)
	}
	var nilBytes []byte
	empty := make([]byte, 0, 5)
	p.Bytes(nilBytes)
	p.Bytes(empty)
	fmt.Println(nilBytes == nil, empty == nil, len(empty), cap(empty))

	s := p.ByteWindow{10, 11, 12, 13}
	a := s
	p.ThroughPointer(&s)
	fmt.Printf("%x %x %t %d\n", s, a, panics(func() { p.ThroughPointer(nil) }), p.Array())

	first := []byte{41, 42}
	rows := [][]byte{first, {81}}
	p.Nested(rows)
	fmt.Printf("%t %x %x\n", rows[0] == nil, first, rows[1])

	f32 := []float32{math.Float32frombits(0x80000000), 7}
	f64 := []float64{math.Float64frombits(0x8000000000000000), math.Inf(1)}
	ss := []string{"x", "\xff"}
	p.Float32s(f32)
	p.Float64s(f64)
	p.Strings(ss)
	fmt.Println(math.Float32bits(f32[0]), math.Float32bits(f32[1]), math.Float64bits(f64[0]), math.Float64bits(f64[1]), len(ss[0]), len(ss[1]))

	b := []byte{10, 11, 12, 13}
	calls := []byte{0}
	p.SelectedSlice(b, calls)
	fmt.Printf("%x %d\n", b, calls[0])
	b = []byte{10, 11, 12, 13}
	calls[0] = 0
	trap := panics(func() { p.StagedBounds(b, calls, -1) })
	fmt.Printf("%x %d %t\n", b, calls[0], trap)
}
