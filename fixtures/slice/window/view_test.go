package window

import "testing"

func TestSharedHeader(t *testing.T) {
	s := make([]int64, 2, 4)
	x := Put(s, 1, 27)
	w := s[:4]
	if len(x) != 1 || cap(x) != 4 || w[1] != 27 || w[3] != 0 {
		t.Fatal("lost shared backing")
	}
	c := w[1:2:2]
	c[0] = 43
	if len(c) != 1 || cap(c) != 1 || s[1] != 43 {
		t.Fatal("full slice shares backing")
	}
}
func TestOverlap(t *testing.T) {
	s := []int64{1, 2, 3}
	n := Shift(s)
	if n != 2 || s[0] != 1 || s[1] != 1 || s[2] != 2 {
		t.Fatal("overlap copy")
	}
	var z []int64
	if z != nil || z[:0] != nil || make([]int64, 0) == nil || copy(s, z) != 0 {
		t.Fatal("nil or empty")
	}
}
