package main

import (
	sl "slices"
	"testing"

	"example.org/ordered-slices-replay/official"
)

func TestSubviewAndOnce(t *testing.T) {
	calls := []int{0}
	full := []int{45, 97, 3, -2, 87}
	alias := full[:]
	sl.Sort(selectPart(full, calls))
	if calls[0] != 1 {
		t.Fatal("did not evaluate operand exactly once")
	}
	if alias[0] != 45 || alias[1] != -9 || alias[2] != -2 || alias[3] != 3 || alias[4] != 87 {
		t.Fatal("did not mutate only the live view")
	}
}

func TestSignedBoundaries(t *testing.T) {
	full := []int{55, 9223372036854775807, 0, -9223372036854775808, -1, 19}
	view := full[1:5:6]
	official.Ints(view)
	if len(view) != 4 || cap(view) != 5 || full[0] != 55 || full[5] != 19 {
		t.Fatal("sort altered header or spare backing")
	}
	if view[0] != -9223372036854775808 || view[1] != -1 || view[2] != 0 || view[3] != 9223372036854775807 {
		t.Fatal("incorrect signed comparison")
	}
}

func TestRawBytes(t *testing.T) {
	full := []string{"sentinel", "\xff", "a\x00", "a", "", "é", "\x80", "outside"}
	view := full[1:7:8]
	official.Strings(view)
	if view[0] != "" || view[1] != "a" || view[2] != "a\x00" || view[3] != "\x80" || view[4] != "é" || view[5] != "\xff" {
		t.Fatal("not raw byte lexicographic order")
	}
	if full[0] != "sentinel" || full[7] != "outside" {
		t.Fatal("sort mutated beyond len")
	}
}

func TestEmptyHeadersAndDefinedSlice(t *testing.T) {
	var absent []int
	sl.Sort(absent)
	empty := make([]int, 0, 3)
	sl.Sort(empty)
	if absent != nil || empty == nil || len(empty) != 0 || cap(empty) != 3 {
		t.Fatal("empty headers changed")
	}
	s := Numbers{3, 1, 2, 1}
	sl.Sort[Numbers, int](s)
	if s[0] != 1 || s[1] != 1 || s[2] != 2 || s[3] != 3 {
		t.Fatal("explicit named slice sort")
	}
}
