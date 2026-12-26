package main

type Count uintptr
type CountAlias = Count
type Sample32 float32

func to32(v float32) uintptr { return uintptr(v) }
func to64(v float64) uintptr { return uintptr(v) }
func named32(v Sample32) Count { return Count(v) }
func named64(v float64) Count { return Count(v) }
func generic32[T ~uintptr](v float32) T { return T(v) }
func generic64[T ~uintptr](v float64) T { return T(v) }

func measure(v float64) {
    sample := float32(v)
    println(uint64(to32(sample)), uint64(to64(v)), uint64(named32(Sample32(sample))), uint64(named64(v)), uint64(generic32[CountAlias](sample)), uint64(generic64[uintptr](v)))
}

func main() {
    measure(7.5)
    measure(-17.25)
    measure(0.75)
    measure(0x1.8p62)
    measure(0x1.000004p63)
    measure(0x1.0000000000003p63)
}
