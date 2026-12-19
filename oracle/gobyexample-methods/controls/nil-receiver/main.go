package main

import "fmt"

type dims struct{ width int }

func (r dims) value() { fmt.Println("wrong: value method entered", r.width) }
func main() {
	var p *dims
	fmt.Println("before nil receiver")
	p.value()
	fmt.Println("wrong: returned")
}
