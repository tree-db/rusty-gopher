package main

import (
    "fmt"
    "math"
)

type Measurement float32

const chosenHex float64 = 0x1.0000010000000001p1
const chosenInteger float64 = 9007199254740995.0

func genericHex[T ~float32]() T { return T(0x1.0000010000000001p1) }
func genericDecimal[T ~float32]() T { return T(1.00000005960464477539062500000000000000000000000000001) }
func typedHex[T ~float32]() T { return T(chosenHex) }
func small32[T ~float32]() T { return T(-0x1p-151) }
func edge32[T ~float32]() T { return T(-0x1p-149) }
func small64[T ~float64]() T { return T(-0x1p-1075) }
func edge64[T ~float64]() T { return T(-0x1p-1074) }
func runtime32[T ~float32](x float64) T { return T(x) }
func runtime64[T ~float64](x float64) T { return T(x) }
func floatInteger[T ~uint64]() T { return T(9007199254740995.0) }
func plainInteger[T ~uint64]() T { return T(9007199254740995) }
func typedInteger[T ~uint64]() T { return T(chosenInteger) }
func highInteger[T ~uint64]() T { return T(9223372036854775817.0) }

func main() {
    fmt.Printf("hex generic=%08x concrete=%08x typed=%08x\n", math.Float32bits(float32(genericHex[Measurement]())), math.Float32bits(float32(0x1.0000010000000001p1)), math.Float32bits(typedHex[float32]()))
    fmt.Printf("decimal generic=%08x concrete=%08x\n", math.Float32bits(genericDecimal[float32]()), math.Float32bits(float32(1.00000005960464477539062500000000000000000000000000001)))
    fmt.Printf("f32 tiny=%08x edge=%08x runtime=%08x\n", math.Float32bits(small32[float32]()), math.Float32bits(edge32[float32]()), math.Float32bits(runtime32[float32](-0x1p-151)))
    fmt.Printf("f64 tiny=%016x edge=%016x runtime=%016x\n", math.Float64bits(small64[float64]()), math.Float64bits(edge64[float64]()), math.Float64bits(runtime64[float64](math.Copysign(0, -1))))
    fmt.Printf("u64 float-source=%d integer-source=%d typed-float=%d concrete=%d high=%d\n", floatInteger[uint64](), plainInteger[uint64](), typedInteger[uint64](), uint64(9007199254740995.0), highInteger[uint64]())
}
