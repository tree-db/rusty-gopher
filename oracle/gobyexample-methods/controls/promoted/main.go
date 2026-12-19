package main

import "fmt"

type dims struct{ width int }

func (r dims) value() int { return r.width }

type embedded struct{ dims }

func main() { r := embedded{dims{5}}; p := &r; fmt.Println(p.value()) }
