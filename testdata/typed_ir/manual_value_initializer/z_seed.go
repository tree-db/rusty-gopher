package main

type Pair struct {
    tag uint32
    value uint32
}

var seed = func() Pair {
    var a uint32 = 17
    return Pair{tag: a, value: a * 3}
}()
