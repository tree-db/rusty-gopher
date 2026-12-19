package main

import "fmt"

type row struct{ a []int }

func (r row) size() int { return len(r.a) }
func main()             { r := row{[]int{3}}; p := &r; fmt.Println(p.size()) }
