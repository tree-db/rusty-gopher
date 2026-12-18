package codec

import "testing"

func TestLastRuneWidths(t *testing.T) {
	r, n, q, m := Last("a\uFFFD", []byte{0x80, 0xef, 0xbf, 0xbd})
	if r != 65533 || q != r || n != 3 || m != n {
		t.Fatal("literal replacement rune")
	}
	r, n = LastNil()
	q, m = LastConverted("\xe2\x82")
	if r != 65533 || n != 0 || q != 65533 || m != 1 {
		t.Fatal("malformed and empty inputs")
	}
}

func TestEncodeLiveView(t *testing.T) {
	b := []byte{3, 4, 5, 6, 7, 8, 9}
	if WriteLive(b, -1, 2, 3) != 3 || b[1] != 4 || b[2] != 239 || b[3] != 191 || b[4] != 189 || b[5] != 8 {
		t.Fatal("replacement rune into live view")
	}
	if EncodeDiscarded("abcd", 128512) != 4 {
		t.Fatal("direct discarded byte conversion")
	}
}
