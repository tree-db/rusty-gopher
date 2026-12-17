package vararg

import "testing"

func TestVariadic(t *testing.T) {
	if !run() {
		t.Fatal("variadic nil, empty, or spread alias")
	}
}
