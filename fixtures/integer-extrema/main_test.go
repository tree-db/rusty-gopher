package main

import "testing"

func TestIntegerExtrema(t *testing.T) {
	var low int64 = -1 << 63
	var high int64 = 1<<63 - 1
	var word uint64 = 1 << 63
	a := min(low, high)
	b := max(low, high)
	c := max(word, 0)
	if a != low || b != high || c != word {
		t.Errorf("wrong extreme: %d %d %d", a, b, c)
	}
}
