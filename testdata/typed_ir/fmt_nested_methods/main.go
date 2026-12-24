package main

import "fmt"

type Item int
func (x Item) String() string { return "item" }

type Caption string
func (x Caption) String() string { return string(x) }

type Both string
func (x Both) Error() string { return "error" }
func (x Both) String() string { return "string" }

type Key int
func (x Key) String() string { return "key" }

type Label struct { Code int }
func (x Label) String() string { return "label" }

type Row struct {
    A Item
    B [2]Caption
    C []Both
    D map[Key]string
    E Label
    hidden int
}

func main() {
    r := Row{
        A: 3,
        B: [2]Caption{"alpha", "beta"},
        C: []Both{"a", "b"},
        D: map[Key]string{2: "second", 1: "first"},
        E: Label{Code: 9},
        hidden: 5,
    }
    fmt.Printf("%v\n", r)
    fmt.Printf("%+v\n", r)
    fmt.Println([]Both{"x", "y"})
}
