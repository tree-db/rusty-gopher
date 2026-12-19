package main

import "fmt"

type dims struct{ width int }

func (r dims) value(i int) int { return r.width + i }
func main()                    { r := dims{5}; p := &r; xs := []int{9}; i := 0; fmt.Println(p.value(xs[i])) }
