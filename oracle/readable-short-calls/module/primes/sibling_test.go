package primes

import "testing"

func TestSiblingHelper(t *testing.T) {
    if privateWitness() != 42 { t.Fatal("private test sibling") }
}
