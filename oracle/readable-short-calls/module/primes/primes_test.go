package primes

import "testing"

func TestBelowTwo(t *testing.T) {
    if isPrime(-7) || isPrime(0) || isPrime(1) {
        t.Fatal("integers below two are not prime")
    }
    if !isPrime(2) || !isPrime(3) || isPrime(4) {
        t.Fatal("boundary and small primes")
    }
}
