package slicecapacity

import "testing"

func TestDynamicCopyBoundaries(t *testing.T) {
	empty := escapingCopy("")
	if empty == nil || len(empty) != 0 || cap(empty) != 0 {
		t.Fatal("empty returned copy is non-nil with zero length and capacity")
	}
	// localCapacity additionally observes a zero byte past len. Its small
	// nonempty input has an embedded zero and room up to the temporary limit.
	length, capacity, pad := localCapacity("a\x00b")
	if length != 3 || capacity != 32 || pad != 0 {
		t.Fatalf("embedded-zero local=%d/%d pad=%d", length, capacity, pad)
	}
	at := "12345678901234567890123456789012"
	above := at + "3"
	// A conversion escaping from the helper rounds in the byte size class
	// table. Observe both sides of the 16-byte class.
	sixteen := escapingCopy("1234567890123456")
	seventeen := escapingCopy("1234567890123456\x00")
	full := seventeen[:cap(seventeen)]
	if cap(sixteen) != 16 || cap(seventeen) != 24 || full[16] != 0 || full[23] != 0 {
		t.Fatalf("escaping capacities=%d/%d payload=%d padding=%d", cap(sixteen), cap(seventeen), full[16], full[23])
	}
	a, b := escapingCopy("a\x00b"), escapingCopy("a\x00b")
	a[0] = 'z'
	if b[0] != 'a' || b[1] != 0 || escapingCopy("a\x00b")[0] != 'a' {
		t.Fatal("returned copies preserve independent storage")
	}
	testTemporaryShape(t, "", 0, 32)
	testTemporaryShape(t, at, 32, 32)
	testTemporaryShape(t, above, 33, 48)
	t.Logf("empty=0/32,0/0 limit=32/32,33/48 classes=16,24")
}

func testTemporaryShape(t *testing.T, s string, wantLen, wantCap int) {
	n, c, pad := temporaryShape(s)
	if n != wantLen || c != wantCap || pad != 0 {
		t.Fatalf("temporary=%d/%d pad=%d expected=%d/%d", n, c, pad, wantLen, wantCap)
	}
}
