package main

//go:noescape
func dormantWord() uint64

var observedBias = uint32(1)
var dormantBias = uint32(19)

func Fold(value uint32) uint32 {
	return value*3 + observedBias
}

func ManualWord(value uint32) uint32 {
	return value*5 + 2
}

func combine(value uint32) uint32 {
	return Fold(value) + ManualWord(value)
}
