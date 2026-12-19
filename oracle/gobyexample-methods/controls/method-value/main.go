package main

import "fmt"

type dims struct{ width int }

func (r dims) value() int { return r.width }
func main()               { r := dims{5}; p := &r; f := p.value; fmt.Println(f()) }
