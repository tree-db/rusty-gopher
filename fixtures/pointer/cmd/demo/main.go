package main

import (
	"example.org/ptrport/record"
	"fmt"
)

func main() {
	p := record.Escape(10)
	q := p
	q.Add(2)
	fmt.Println(p.Get(), q.Get())
	v := record.Copy(p)
	v.I.N = 99
	v.Add(7)
	x, y := p.Get(), v.Get()
	fmt.Println(x, y)
	record.AfterRHS(p)
	fmt.Println(p.Get(), record.LocalMethod())
	var np *record.Outer
	fmt.Println(np.Absent(), record.Initialize().Get())
}
