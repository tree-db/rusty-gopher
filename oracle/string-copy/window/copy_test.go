package window

import "testing"

func TestRawBytesAndCapacity(t *testing.T) {
	back := []byte{200, 201, 202, 203, 204}
	dst := back[1:3:4]
	count := copy(dst, "€\xff")
	if count != 2 || back[0] != 200 || back[1] != 0xe2 || back[2] != 0x82 ||
		back[3] != 203 || back[4] != 204 || len(dst) != 2 || cap(dst) != 3 {
		t.Fatal("copies raw prefix bytes and preserves the destination header")
	}
	count = copy(dst, "")
	if count != 0 || back[1] != 0xe2 || back[2] != 0x82 {
		t.Fatal("empty source must not alter backing")
	}
}

func TestNilAndNamed(t *testing.T) {
	var nilDst []byte
	n := copy(nilDst, "nonempty")
	if n != 0 || nilDst != nil {
		t.Fatal("nil destination")
	}
	named := ByteWindow{7, 8, 9}
	n = CopyNamed(named[1:], RawText("\xff\x80"))
	if n != 2 || named[0] != 7 || named[1] != 0xff || named[2] != 0x80 {
		t.Fatal("named byte slice and string")
	}
	empty := make([]byte, 0, 2)
	n = copy(empty, "\x00")
	if n != 0 || empty == nil || cap(empty) != 2 {
		t.Fatal("non-nil zero-length destination")
	}
}

func TestSnapshotAndStaging(t *testing.T) {
	var b = []byte{'a', 'b', 'c', 'd'}
	n := CopySnapshot(b[1:], b[:3])
	if n != 3 || b[0] != 'a' || b[1] != 'a' || b[2] != 'b' || b[3] != 'c' {
		t.Fatal("source snapshot precedes destination mutation")
	}
	n, a, c, untouched, newValue, step := Stage()
	if n != 2 || a != 'x' || c != 'y' || untouched != 99 || newValue != 20 || step != 2 {
		t.Fatal("destination header captured before source side effects")
	}
	first, second, left, right := Pair()
	if first != 1 || second != 2 || left != 'B' || right != 'C' {
		t.Fatal("adjacent returned copy counts and effects")
	}
}
