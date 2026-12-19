package main

import "fmt"

type dims struct{ width int }

func (r dims) value() int { return r.width }
func mutate(p *dims) int  { p.width = 40; return 2 }
func main()               { r := dims{5}; p := &r; fmt.Println(mutate(p), p.value()) }
