package main

import (
    comparison "cmp"
    "example.com/orderedprobe/pick"
)

type Count uint16
type Word string
type Weight float32

func comparePair[T comparison.Ordered](a, b T) int {
    return comparison.Compare(a, b)
}

func main() {
    println(pick.Smaller(Count(7), Count(4)), comparePair(Count(2), Count(9)),
        comparison.Less(Word("b"), Word("a")))
    less := comparison.Less[Word]
    compareWords := comparison.Compare[Word]
    println(less("\xff", "\x00"), compareWords("\x00", "\xff"), compareWords("same", "same"))

    zero := Weight(0)
    nan := zero / zero
    println(comparison.Less(nan, zero), comparison.Compare(zero, nan),
        comparison.Compare(nan, nan), comparison.Less(zero, nan))
    negativeZero := -zero
    println(comparison.Compare(negativeZero, zero), comparison.Less(negativeZero, zero))
}
