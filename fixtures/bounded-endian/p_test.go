package fixture

import "testing"

func TestKnownWordOrder(t *testing.T) {
	b := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}
	x := Decode(b)
	y, ok := DecodeIf(b)
	if x.A != 0x04030201 || x.B != 0x0c0b0a0908070605 || x.C != 0x100f0e0d || x.D != 0x1211 {
		t.Fatal("little endian decode")
	}
	if !ok || y.A != 0x01020304 || y.B != 0x05060708090a0b0c || y.C != 0x0d0e0f10 || y.D != 0x1112 {
		t.Fatal("big endian decode")
	}
	_, short := DecodeIf(b[:17])
	if short {
		t.Fatal("short span escaped guard")
	}
}
