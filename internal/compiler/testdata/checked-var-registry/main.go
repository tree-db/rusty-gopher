package main

import "example.invalid/checked-var-registry/owner"

var consumer = 71

func init() { consumer = 73 }

func main() {
	owner.Report()
	println(consumer)
}
