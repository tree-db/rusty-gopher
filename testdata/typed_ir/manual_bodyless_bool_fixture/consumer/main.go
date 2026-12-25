package main

//go:noescape
func probeCapability() bool

//go:noescape
func dormantCapability() bool

var initialized = probeCapability()

func main() {
	println(initialized, probeCapability())
}
