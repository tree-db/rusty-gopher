package main

import "fmt"

type Score int
type Alternate int
type Scorer interface { Score(int) int }

func (n Score) Score(delta int) int { return int(n) + delta }
func (n Alternate) Score(delta int) int { return int(n) + delta }

func main() {
    n := Score(7)
    var i Scorer = n
    n = 40
    fmt.Println(i.Score(3))
    v, ok := i.(Score)
    _, mismatch := i.(Alternate)
    fmt.Println(int(v), ok, mismatch)
    var anyView any = i
    var empty Scorer
    fmt.Println(anyView != nil, empty == nil)
}
