package main

import (
	"example.test/generic-atomic-sequential/uint64case"
	"example.test/generic-atomic-sequential/int64case"
	"example.test/generic-atomic-sequential/boolcase"
)

func main() {
	uint64case.Run()
	int64case.Run()
	boolcase.Run()
}
