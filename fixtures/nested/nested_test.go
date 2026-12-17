package nested

import "testing"

func TestNested(t *testing.T) {
	if !Nested() {
		t.Fatal("nested backing, rebind, or zero")
	}
}
