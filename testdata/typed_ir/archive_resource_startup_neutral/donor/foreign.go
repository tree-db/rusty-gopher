package foreign

var Seed = 7
var ready = StartupCapability()

func Offset(n int) int {
	if !ready { return -1000 }
	return n + Seed
}

//go:noescape
func StartupCapability() bool

//go:noescape
func Dormant() bool
