package main

import "fmt"

type record struct {
    Value any
    Other any
}

func fromField(value any) any {
    r := record{Other: "unrelated"}
    alias := &r
    alias.Value = value
    snapshot := r
    alias.Value = "later"
    return snapshot.Value
}

type item struct {
    Name string
    Count int
    Active bool
}

func main() {
    fmt.Printf("%v|%v\n", fromField("kept"), fromField(27))
    row := item{Name: "pine", Count: 3, Active: true}
    fmt.Printf("%v|%+v\n", row, row)
    a := [3]int{2, 4, 6}
    list := []item{row, {Name: "oak", Count: 5, Active: false}}
    fmt.Printf("%v|%+v\n", a, list)
    ordered := map[string]int{"beta": 2, "alpha": 1}
    fmt.Printf("%v|%+v\n", ordered, ordered)
}
