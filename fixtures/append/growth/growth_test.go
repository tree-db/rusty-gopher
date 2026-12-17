package growth

import "testing"

func TestAppendOverlapAndDetach(t *testing.T) {
	base := []int{1, 2, 3, 4}
	read := base[1:]
	shared := Join(base[:1], base[2:4])
	if len(shared) != 3 || cap(shared) != 4 || read[0] != 3 || read[1] != 4 {
		t.Fatal("in-capacity overlap")
	}
	detached := Join(base[:1:1], base[1:3])
	detached[0] = 77
	if len(detached) != 3 || detached[1] != 3 || detached[2] != 4 || base[0] != 1 {
		t.Fatal("detachment")
	}
	var z []int
	if Join(z, []int{}) != nil || Join([]int{}, z) == nil {
		t.Fatal("no-op append changed nilness")
	}
}
func TestPinnedCap(t *testing.T) {
	if IntCap(0) != 1 || BoolCap(0) != 8 || StringCap(0) != 1 || StringCap(32) != 71 {
		t.Fatal("pinned allocation policy")
	}
	if StringSpread(36) != 39 || BytesSpread(513) != 576 || BytesSpread(32769) != 40960 {
		t.Fatal("scan header vs large allocation page")
	}

}
