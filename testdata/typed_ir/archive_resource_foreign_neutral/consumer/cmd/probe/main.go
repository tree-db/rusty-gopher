package main

import (
	"example.test/foreign"
	"neutral.example/archiveresource/store"
)

func main() {
	println("seed", foreign.Offset(-2), foreign.Offset(0), foreign.Offset(5))
	println("resource", store.Run(uint32(12)))
}
