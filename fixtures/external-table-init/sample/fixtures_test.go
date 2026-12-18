package sample_test

import "strings"

type record struct {
	text string
	tick int
	ok   bool
	tag  uint8
}

var table = []record{
	{string([]byte{255, 0, 195}), -7, true, 255},
	{"initial", -3, false, 4},
}

func init() {
	for i := range 101 {
		table = append(table, record{text: strings.Repeat("\xc3\x00", i) + "土", tick: i, ok: true, tag: 5})
		table = append(table,
			record{tag: 7, ok: false, tick: i, text: "x" + strings.Repeat("界", i)},
			record{tick: i, text: strings.Repeat("!", 2), ok: true, tag: 9},
		)
	}
}

var other = []record{}

func init() {
	for range 2 {
		other = append(other, record{text: "second fixture", tick: 8, ok: true, tag: 11})
	}
}
