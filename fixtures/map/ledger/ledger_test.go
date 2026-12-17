package ledger

import "testing"

func TestPresenceAndAlias(t *testing.T) {
	b := New()
	a := b
	a.M["zero"] = 0
	v, ok := (b.M["zero"])
	if !ok || v != 0 {
		t.Fatal("zero presence")
	}
	_, ok = (b.M["absent"])
	if ok {
		t.Fatal("missing presence")
	}
	delete(a.M, "old")
	if _, yes := b.M["old"]; yes {
		t.Fatal("copied map backing")
	}
}
