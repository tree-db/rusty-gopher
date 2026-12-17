package grid

import "testing"

func TestWalk(t *testing.T) {
	if Walk(3, true) != "north..." {
		t.Fatal("move")
	}
}
func TestWrap(t *testing.T) {
	if Signed(127, 1) != -128 || !Pass(0) {
		t.Fatal("edge")
	}
}
func TestContinue(t *testing.T) {
	if SumSkip() != 5 || len("é") != 2 {
		t.Fatal("continue / byte string")
	}
}
