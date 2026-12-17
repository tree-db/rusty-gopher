package bits

import "fmt"

func L8(v int8, n uint64) int8    { return v << n }
func R8(v int8, n uint64) int8    { return v >> n }
func UL8(v uint8, n uint64) uint8 { return v << n }
func UR8(v uint8, n uint64) uint8 { return v >> n }
func Bump(a [3]uint8) [3]uint8    { a[0] = 7; return a }
func Tap(t int, v uint8) uint8    { fmt.Println("tag", t); return v }
func Mark(v int) int              { fmt.Println("index", v); return v }
func Array() [3]uint8             { fmt.Println("array-expr"); return [3]uint8{1, 2, 3} }
