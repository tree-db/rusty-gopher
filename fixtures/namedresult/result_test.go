package namedresult

import "testing"

func TestNamedResult(t *testing.T) {
	lo, hi, err := bounds(8)
	if lo != 7 || hi != 8 || err != nil {
		t.Fatal("normal")
	}
	lo, hi, err = bounds(-1)
	if lo != 0 || hi != 0 || err == nil || err.Error() != "negative" {
		t.Fatal("zero and partial")
	}
	lo, hi, err = bounds(70000)
	if lo != 0 || hi != 65535 || err == nil || err.Error() != "large" {
		t.Fatal("explicit")
	}
	arr, ok := blanks()
	if !ok || arr[1] != 0 || scalar() != nil {
		t.Fatal("blank and scalar")
	}
	if shadow(9) != 9 || shadow(-8) != 7 {
		t.Fatal("shadow")
	}
}
