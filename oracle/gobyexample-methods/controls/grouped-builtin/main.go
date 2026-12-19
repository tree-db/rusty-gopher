package main

import "fmt"

type row struct{ x int }

func (r row) value() int   { return r.x }
func use(p *row) int       { return p.value() }
func grouped(s string) int { return (len)(s) }
func main()                { r := row{5}; fmt.Println(use(&r)); fmt.Println(grouped("abc")) }
