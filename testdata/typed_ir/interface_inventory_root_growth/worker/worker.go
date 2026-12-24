package worker

import "fmt"

type Producer interface { Produce() any }

type Fixed struct{}

func (Fixed) Produce() any {
    fmt.Printf("rooted=%d\n", 4)
    return "ready"
}

func Perform() any {
    var p Producer = Fixed{}
    return p.Produce()
}
