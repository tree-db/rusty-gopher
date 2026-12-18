package rangebytes

import "testing"

func TestRange(t *testing.T) {
	if Rebound("\xc3\xa9\xff\x00Z") != 720 {
		t.Fatal("header capture and all raw bytes")
	}
	if Rebound("") != 0 {
		t.Fatal("empty")
	}
	if Positions("\xc3\xa9\xff") != 3 {
		t.Fatal("start addresses are bytes, not rune offsets")
	}
	if Assigned("\xc3\x00a\x00z") != 3000 {
		t.Fatal("assignment + labeled continue and break")
	}
	if Assigned("") != 71013 {
		t.Fatal("empty preserves prior key and value")
	}
	if Fallback("\xff") != 345 {
		t.Fatal("non-variable source")
	}
}
