package main

import "fmt"

func seq(yield func(int) bool) {
    for _, v := range [2]int{3, 7} {
        if !yield(v) { return }
    }
}

func pick(early bool) (r any) {
    r = "before"
    for v := range seq {
        if early { return v }
        r = "done"
    }
    return
}

func main() {
    fmt.Println(pick(true))
    fmt.Println(pick(false))
}
