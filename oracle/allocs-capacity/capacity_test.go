package slicecapacity

import "testing"

func TestDynamicCopies(t *testing.T) {
	s := "abc"
	if ByteLen(s) != 3 || ByteLen("é") != 2 {
		t.Fatal("unexpected byte length")
	}
	length, capacity, pad := localCapacity(s)
	a, b := escapingCopy(s), escapingCopy(s)
	escapeCapacity := cap(a)
	tail := a[:escapeCapacity][len(a)]
	a[0] = 'q'
	if length != 3 || pad != 0 || tail != 0 || s[0] != 'a' || b[0] != 'a' {
		t.Fatalf("local=%d/%d pad=%d escaping=%d tail=%d source=%d separate=%d",
			length, capacity, pad, escapeCapacity, tail, s[0], b[0])
	}
	t.Logf("local=%d/%d pad=%d escaping=%d tail=%d source=%d separate=%d",
		length, capacity, pad, escapeCapacity, tail, s[0], b[0])
}
