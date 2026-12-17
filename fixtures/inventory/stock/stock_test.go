package stock

import "testing"

func TestReserveCopy(t *testing.T) {
	b := New("items", 3)
	rest, err := b.Reserve(5)
	if b.Count() != 3 || rest.Count() != 0 || err == nil || err.Error() != "partial" {
		t.Fatal("partial result or copy lost")
	}
	rest, err = b.Reserve(1)
	if rest != (bin{"items", 2}) || err != nil {
		t.Fatal("ordinary result lost")
	}
}
