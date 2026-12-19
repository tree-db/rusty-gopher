package main

import (
	"os"

	"example.invalid/go2rust/internal/compiler"
)

func main() { os.Exit(compiler.Run()) }
