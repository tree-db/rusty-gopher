package main

import "fmt"

type row struct{ x int }

func (r row) value() int    { return r.x }
func use(p *row) int        { return p.value() }
func capacity(s string) int { return cap([]byte(s)) }
func main()                 { r := row{5}; fmt.Println(use(&r)); fmt.Println(capacity("abc")) }
