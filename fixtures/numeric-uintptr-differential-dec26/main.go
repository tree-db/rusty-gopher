package main

type NumericWord uintptr
type WordAlias = NumericWord
type SourceFloat float32

func plain32(v float32) uintptr { return uintptr(v) }
func plain64(v float64) uintptr { return uintptr(v) }
func named32(v SourceFloat) NumericWord { return NumericWord(v) }
func named64(v float64) NumericWord { return NumericWord(v) }
func generic32[T ~uintptr](v float32) T { return T(v) }
func generic64[T ~uintptr](v float64) T { return T(v) }

func observe(v float64) {
    lo := float32(v)
    println(uint64(plain32(lo)), uint64(plain64(v)), uint64(named32(SourceFloat(lo))), uint64(named64(v)), uint64(generic32[uintptr](lo)), uint64(generic64[WordAlias](v)))
}

func main() {
    observe(12.875)
    observe(-3.75)
    observe(0)
    observe(0x1p63)
    observe(0x1.000002p63)
    observe(0x1.0000000000001p63)
}
