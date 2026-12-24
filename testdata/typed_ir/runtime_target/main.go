package main

import target "runtime"

const architecture = target.GOARCH

func main() {
	println(architecture, platform())
	if target.GOARCH == "amd64" {
		println("selected", target.GOOS)
	} else {
		println("other", target.GOOS)
	}
	println(localArch())
}
