package main

import "testing"

func TestPrimes(t *testing.T) {
	if !isPrime(2) || !isPrime(3) || !isPrime(97) {
		t.Fatal("expected primes")
	}
}
