package main

import "fmt"

type dims struct{ width int }

func (r dims) widthValue() int { return r.width }

type sized interface{ widthValue() int }

func get(s sized) int { return s.widthValue() }
func main()           { r := dims{5}; p := &r; fmt.Println(get(p)) }
