package primes

import "testing"

func TestBelowTwo(t *testing.T) {
	if IsPrime(-7) || IsPrime(0) || IsPrime(1) {
		t.Fatal("numbers below two cannot be prime")
	}
}
