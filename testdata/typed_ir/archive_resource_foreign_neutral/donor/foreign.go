package foreign

var Seed = 7

func Offset(n int) int { return n + Seed }

//go:noescape
func Dormant() bool
