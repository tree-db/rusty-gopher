package fixture

import (
	"fmt"
	"reflect"
	"testing"
)

func rebind(h *[]int, replacement []int) { *h = replacement }

func TestHeaderAndEquality(t *testing.T) {
	var absent []int
	empty := make([]int, 0, 8)
	if reflect.DeepEqual(absent, empty) {
		t.Fatal("nil versus nonnil empty")
	}
	back := []int{1, 2, 3, 4}
	h := back[:2]
	old := h
	ptr := &h
	*ptr = append(*ptr, 99)
	if len(old) != 2 || cap(old) != 4 || back[2] != 99 || len(h) != 3 {
		t.Fatal("shared growth")
	}
	same := []int{1, 2, 99}
	if !reflect.DeepEqual(*ptr, same) || !reflect.DeepEqual(old, back[:2]) || reflect.DeepEqual(old, back[1:3]) {
		t.Fatal("exact windows")
	}
	rebind(ptr, []int{-4, -5})
	old[0] = 13
	if h[0] != -4 || back[0] != 13 || old[1] != 2 {
		t.Fatal("header replacement changed old aliases")
	}
}

func TestLiveDiagnostics(t *testing.T) {
	v := []int{0, -1, 2}
	fmt.Println(7, v)
}
