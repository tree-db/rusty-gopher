package primes

func isPrime(n int) bool {
    if n < 2 { return false }
    for divisor := 2; divisor < n; divisor++ {
        if n % divisor == 0 { return false }
    }
    return true
}

func PublicPrime(n int) bool { return isPrime(n) }
func zBound(n int) bool { return n < 100 }
