package main

import "fmt"

// Referenced only by a same-package test in a different file. The real
// default cargo fix must not remove its parent module bridge as "unused".
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for k := 2; k <= n/k; k++ {
		if n%k == 0 {
			return false
		}
	}
	return true
}

func main() { fmt.Println("native", 6*7) }
