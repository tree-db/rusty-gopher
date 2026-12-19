package main

import "fmt"

type dims struct{ width int }

func (r dims) value(i int) int { return r.width + i }
func mutate(p *dims) int       { p.width = 40; return 2 }
func main()                    { r := dims{5}; p := &r; fmt.Println(p.value(mutate(p))) }
