package main

import "example.invalid/dualparcel/catalog"

func main() {
	println("done", catalog.Probe("blocks.bin", "first", "second"))
}
