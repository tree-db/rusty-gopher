package main

var trace uint32

func tick(value uint32) uint32 {
	trace = trace*10 + value
	return trace
}

var first = tick(1)
