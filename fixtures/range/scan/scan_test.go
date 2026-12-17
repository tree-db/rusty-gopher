package scan

import "testing"

func TestRangeHeader(t *testing.T) {
	s := []int64{1, 2, 3}
	alias := s
	got := int64(0)
	for i, v := range s {
		if i == 0 {
			alias[0] = 99
			alias[1] = 7
			s = []int64{8}
		}
		got = 10*got + v
	}
	if got != 173 || len(s) != 1 {
		t.Fatal("range did not capture its header")
	}
}
func TestLoopShadow(t *testing.T) {
	if Nested() != 6 {
		t.Fatal("nested continue used the wrong loop")
	}
}
