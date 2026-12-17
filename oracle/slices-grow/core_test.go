package probe

import "testing"

func TestGrowSpare(t *testing.T) {
	var empty []byte
	if Byte(empty, 0) != nil || Byte([]byte{}, 0) == nil || Byte(empty, 1) == nil {
		t.Fatal("failed to preserve nil boundary")
	}
	a := []byte{7, 11, 13, 17, 19}
	view := a[1:2:4]
	same := Byte(view, 2)
	if len(same) != 1 || cap(same) != 3 {
		t.Fatal("changed a sufficient header")
	}
	same[0] = 23
	if a[1] != 23 {
		t.Fatal("sufficient capacity must retain alias")
	}
	calls := []int{0}
	g := NoteBeforeGrow(view, calls, 3)
	wide := g[:cap(g)]
	if len(g) != 1 || cap(g) < 4 || calls[0] != 1 || wide[0] != 23 || wide[1] != 13 || wide[2] != 77 || wide[3] != 0 {
		t.Fatal("must grow after the argument and copy old spare values")
	}
	wide[0] = 99
	a[2] = 99
	if a[1] == 99 || wide[1] == 99 {
		t.Fatal("growth incorrectly retained old backing")
	}
}
