package main

import (
    "errors"
    "fmt"
)

type Error interface { Error() string }

func main() {
    a := errors.New("same")
    b := errors.New("same")
    alias := a
    fmt.Println(a != nil, a == alias, a == b)
    var x any = a
    e, ok := x.(Error)
    fmt.Println(ok, e.Error())
    fmt.Println("ordinary error", a)
    var zero error
    fmt.Println(zero == nil, zero)
}
