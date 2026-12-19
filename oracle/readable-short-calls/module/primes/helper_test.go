package primes

func privateWitness() int { return 42 }
func OnlyInTest() int { return privateWitness() }
