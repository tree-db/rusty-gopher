package lots

import "testing"

func TestCopyAndArgumentValue(t *testing.T) {
	a := Lot{Ready: true, Count: 4}
	b := a
	b.Count = 19
	b.Ready = false
	c := Shift(a, 2)
	if a.Count != 4 || !a.Ready || b.Count != 19 || b.Ready || c.Count != 6 || c.Ready {
		t.Fatal("struct value aliased")
	}
}
func TestZeroAndPositional(t *testing.T) {
	var z Lot
	v := Positional(7, 8, true)
	if z.Count != 0 || z.Rate != 0 || z.Ready || v.Count != 7 || v.Rate != 8 || !v.Ready {
		t.Fatal("zero or positional literal")
	}
}
