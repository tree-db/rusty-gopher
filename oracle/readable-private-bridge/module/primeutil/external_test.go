package primeutil_test

import (
	"testing"

	"example.com/primes/primeutil"
)

func TestExternal(t *testing.T) {
	if primeutil.ThroughSibling(10) != 11 {
		t.Fatal("public API from external package")
	}
}
