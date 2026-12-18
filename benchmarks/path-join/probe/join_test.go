package joinprobe

import "testing"

func TestAdd(t *testing.T) {
	var nilbuf []byte
	if Add(nilbuf, "") != nil {
		t.Fatal("empty preserves nil")
	}
	a := []byte{7, 8, 9, 10, 11, 12}
	spare := Add(a[1:2:6], "\xff\x00")
	if len(spare) != 3 || cap(spare) != 5 || a[2] != 255 || a[3] != 0 || spare[0] != 8 || a[4] != 11 {
		t.Fatal("shared offset view with spare capacity")
	}
	old := []byte{7, 8, 9}
	grown := Add(old[1:2:2], "AB")
	if len(grown) != 3 || cap(grown) <= 1 || old[2] != 9 || grown[0] != 8 || grown[1] != 65 || grown[2] != 66 {
		t.Fatal("growing view")
	}
	before := []byte{11, 12, 13, 14}
	copyOld := FromOld(before)
	if len(copyOld) != 3 || before[0] != 12 || before[1] != 13 || before[2] != 14 || before[3] != 14 {
		t.Fatal("overlapping source converted to immutable string")
	}
	recv := []byte{5, 6, 7, 8}
	changed := FromMutated(recv)
	if len(changed) != 3 || recv[0] != 'p' || recv[1] != 'p' || recv[2] != 6 || recv[3] != 8 {
		t.Fatal("tail evaluated before append writes")
	}
}
