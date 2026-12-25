package main

import "example.org/manualresults/sample"

func main() {
	n, ne := sample.Fresh(0)
	e, ee := sample.Fresh(1)
	a, ae := sample.Fresh(2)
	b, be := sample.Fresh(2)
	rootA := sample.Persistent()
	rootB := sample.Persistent()

	println(n == nil, len(n), cap(n), ne == nil)
	println(e == nil, len(e), cap(e), ee == nil)
	tail := a[:4:4]
	println(len(a), cap(a), a[0], a[1], tail[2], tail[3])
	alias := a
	alias[0] = 91
	tail[2] = 77
	println(a[0], a[:4][2], b[0], b[:4][2])
	println(ae != nil, be != nil, ae == be, ae == rootA, rootA == rootB)
	println(ae.Error(), rootA.Error())
}
