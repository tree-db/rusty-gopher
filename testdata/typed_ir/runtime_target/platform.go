package main

import . "runtime"

func platform() string {
	return GOOS
}

func localArch() string {
	GOARCH := "local"
	return GOARCH
}
