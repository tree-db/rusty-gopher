package primes_test

import (
    "testing"

    "example.invalid/siblingcalls/auxjudge"
    "example.invalid/siblingcalls/primes"
)

func score(n int) int { return n + 11 }

func TestExternalOwner(t *testing.T) {
    if primes.PublicPrime(-7) || !primes.CrossCheck(3) || primes.OnlyInTest() != 42 {
        t.Fatal("external test uses exported augmented owner only")
    }
    if score(1) != 12 || auxjudge.Score(1) != 8 {
        t.Fatal("the imported Score and local score are distinct")
    }
}
