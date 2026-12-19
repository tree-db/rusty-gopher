package forward

import "testing"

func TestForwardHeader(t *testing.T) {
	if Backing() != 9111 || ValueBacking() != 911 {
		t.Fatal("forward range lost live backing, direction or early exit")
	}
}

func TestForwardBinding(t *testing.T) {
	if IndicesAndValues([]int{7, 0, 3}) != 1033 || IndicesAndValues(nil) != 0 {
		t.Fatal("All binds index; Values binds element")
	}
	if CountCalls(nil) != 1 || CountCalls([]int{4, 7}) != 1 {
		t.Fatal("no-binder producer did not run exactly once")
	}
	if Bytes([]string{"", "\xff\x00b", "later"}) != "\xff\x00b" || Bytes(nil) != "" {
		t.Fatal("values byte identity or function return changed")
	}
}
