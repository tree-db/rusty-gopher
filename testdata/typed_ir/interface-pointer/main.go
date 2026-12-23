package main

import "fmt"

type Meter int
type Mutable interface {
    Read() int
    Increment(int) int
}

func (m *Meter) Read() int {
    if m == nil { return -1 }
    return int(*m)
}
func (m *Meter) Increment(n int) int {
    *m += Meter(n)
    return int(*m)
}

func main() {
    var ptr *Meter
    var v Mutable = ptr
    fmt.Println(v != nil, v.Read())
    m := Meter(4)
    v = &m
    keep := v.Increment
    v = ptr
    fmt.Println(keep(6), int(m))
    fmt.Println(v.Read())
}
