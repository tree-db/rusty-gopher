package tally

import "testing"

func TestParallel(t *testing.T) {
	a, b := Forward("test", 3)
	a, b = b, a
	if a != 4 || b != 3 {
		t.Fatal("swap")
	}
	a, a = 4, 6
	a, c := Forward("mixed", a)
	if a != 6 || c != 7 {
		t.Fatal("mixed new and existing")
	}
}
func TestStructTuples(t *testing.T) {
	a := Box{X: 1, Y: 2}
	b, ok := Flip(a)
	if a.X != 1 || a.Y != 2 || b.X != 2 || b.Y != 1 || !ok {
		t.Fatal("tuple containing a value struct")
	}
}
