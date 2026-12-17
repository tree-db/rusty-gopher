package nominal

import "testing"

func TestNominal(t *testing.T) {
	a, b, c, n := SampleValues()
	if a != 'A' || b != 'C' || c != 'Z' || n != 0 {
		t.Fatal("method identity, wrapped integer, or byte view")
	}
}
