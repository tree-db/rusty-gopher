package main

import "testing"

func TestWordWindow(t *testing.T) {
	b := make([]byte, 17)
	if !pairBytes(b) || !pairText(string(b)) || !edgeBytes(b) {
		t.Errorf("missing guarded positive row %d", 17)
	}
	b[16] = 128
	if !pairBytes(b) || edgeBytes(b) {
		t.Errorf("wrong exact-boundary row %d", 16)
	}
	if pairBytes(b[:16]) || pairText(string(b[:16])) {
		t.Errorf("guard did not short circuit at %d", 16)
	}
}
