package quote

import "testing"

func TestThree(t *testing.T) {
	if got := Score(3, true); got != 7 {
		t.Fatal("three", got)
	}
}
func TestFive(t *testing.T) {
	if Score(5, false) != 6 || Score(5, true) != 9 {
		t.Fatal("five")
	}
}
