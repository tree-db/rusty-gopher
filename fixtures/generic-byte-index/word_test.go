package main

import "testing"

func TestByteIndex(t *testing.T) {
	b := []byte{0, 1, 2, 3, 4, 5, 6, 255}
	text := string(b)
	a := lane(b)
	c := lane(text)
	if uint64(a) != 18376380844320358656 || a != c {
		t.Errorf("wrong word %d", uint64(a))
	}
	if v := byteEnd("plain"); v != 112 {
		t.Errorf("wrong byte %d", v)
	}
}
