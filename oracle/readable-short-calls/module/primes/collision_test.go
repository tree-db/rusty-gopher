package primes

import is_prime "testing"

func TestImportAliasAndLocal(t *is_prime.T) {
    is_prime := true
    if !is_prime || isPrime(-7) { t.Fatal("different typed sibling and lexical binding") }
}
