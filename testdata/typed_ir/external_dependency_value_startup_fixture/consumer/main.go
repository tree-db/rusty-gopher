package main

import "example.invalid/extstate"

var snapshot = extstate.Value(1)

func main() {
    println(snapshot, extstate.Value(0), extstate.Value(2))
}
