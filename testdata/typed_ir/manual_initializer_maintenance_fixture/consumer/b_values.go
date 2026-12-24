package main

var bias = func() uint32 {
	x := uint32(4)
	return x + 5
}()

var middle = tick(2)

var scale = func() uint32 {
	x := uint32(7)
	return x*3 + 2
}()

var last = tick(3)
var joined = first + bias + middle + scale + last

func init() {
	trace = trace*10 + 4
}
