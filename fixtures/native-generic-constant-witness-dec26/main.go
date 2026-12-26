package main

import (
    "fmt"
    "math"
)

type Score float32

const typedMid float64 = 0x1.0000010000000001p0
const typedComplex complex128 = 0x1.0000010000000001p0 + 0i
const typedInteger float64 = 9007199254740993.0

func aboveHex[T ~float32]() T { return T(0x1.0000010000000001p0) }
func aboveDecimal[T ~float32]() T { return T(1.00000005960464477539062500000000000000000000000000001) }
func declaredFloat[T ~float32]() T { return T(typedMid) }
func realOne[T ~float32]() T { return T(1 + 0i) }
func realMid[T ~float32]() T { return T(0x1.0000010000000001p0 + 0i) }
func declaredComplex[T ~float32]() T { return T(typedComplex) }
func tiny32[T ~float32]() T { return T(-0x1p-150) }
func min32[T ~float32]() T { return T(-0x1p-149) }
func tiny64[T ~float64]() T { return T(-0x1p-1075) }
func min64[T ~float64]() T { return T(-0x1p-1074) }
func runtime32[T ~float32](x float64) T { return T(x) }
func runtime64[T ~float64](x float64) T { return T(x) }
func wideInteger[T ~uint64]() T { return T(9007199254740993.0) }
func declaredInteger[T ~uint64]() T { return T(typedInteger) }

func main() {
    fmt.Printf("hex=%08x decimal=%08x typed=%08x\n", math.Float32bits(float32(aboveHex[Score]())), math.Float32bits(aboveDecimal[float32]()), math.Float32bits(declaredFloat[float32]()))
    fmt.Printf("real-one=%08x real-mid=%08x complex-typed=%08x\n", math.Float32bits(realOne[float32]()), math.Float32bits(realMid[float32]()), math.Float32bits(declaredComplex[float32]()))
    fmt.Printf("tiny32=%08x min32=%08x runtime32=%08x\n", math.Float32bits(tiny32[float32]()), math.Float32bits(min32[float32]()), math.Float32bits(runtime32[float32](-0x1p-150)))
    fmt.Printf("tiny64=%016x min64=%016x runtime64=%016x\n", math.Float64bits(tiny64[float64]()), math.Float64bits(min64[float64]()), math.Float64bits(runtime64[float64](math.Copysign(0, -1))))
    fmt.Printf("wide-int=%d typed-int=%d\n", wideInteger[uint64](), declaredInteger[uint64]())
}
