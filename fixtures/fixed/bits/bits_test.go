package bits

import "testing"

func TestFixedArrayValues(t *testing.T) {
	a := [3]uint8{2: 9}
	b := Bump(a)
	c := a
	c[1] = b[0]
	if a[0] != 0 || a[1] != 0 || a[2] != 9 || b[0] != 7 || c[1] != 7 || b == a {
		t.Fatal("array copies")
	}
}
func TestGoShiftWidths(t *testing.T) {
	if L8(1, 7) != -128 || L8(1, 8) != 0 || R8(-3, 8) != -1 || UR8(255, 1<<32) != 0 {
		t.Fatal("width or sign")
	}
}
