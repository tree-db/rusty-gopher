package primeutil

import "testing"

func TestAcrossFiles(t *testing.T) {
	if ThroughSibling(3) != 4 || testOnly(1) != 12 || testWitness() != hiddenLimit {
		t.Fatal("same-package helpers and constants")
	}
}
