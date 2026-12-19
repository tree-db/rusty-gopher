package backward

import "testing"

func TestRangeSemantics(t *testing.T) {
	if AliasTrace() != 2971201 {
		t.Fatal("range did not retain header, observe future live element, or stop on break")
	}
	if ArgumentOnce(nil) != 1 || ArgumentOnce([]int{1, 2, 3}) != 1 {
		t.Fatal("argument evaluation is not once")
	}
	if got := StringTrace([]string{"a\xff", "", "\x00b"}); got != "\x00ba\xff" {
		t.Fatal("reverse sequence changed string bytes")
	}
}

func TestEarlyReturn(t *testing.T) {
	got, count := Observe([]int{3, 5, 7, 11}, 1)
	if got != 9 || count != 3 {
		t.Fatal("early return did not preserve descending index and value pairs")
	}
	got, count = Observe(nil, 0)
	if got != 0 || count != 0 {
		t.Fatal("nil input yielded elements")
	}
}
