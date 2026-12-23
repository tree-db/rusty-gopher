package main

import "fmt"

type Value int
func (v Value) String() string { return "word" }

func main() {
    fmt.Printf("literal %% %d %08x %c %U %q\n", -42, uint(42), 'Σ', 'Σ', "a\n")
    fmt.Printf("%-5.2s %#x %+f %.0f %.0f %g\n", "αβγ", "ab", 1.25, 2.5, 3.5, float32(1.25))
    s := fmt.Sprintf("%[2]s %[1]d %[2]q", 12, "x")
    fmt.Println(s)
    fmt.Println(float32(1.25), float64(0.00001))
    fmt.Printf("%T %T %t\n", 12, "hi", true)
    fmt.Printf("%v %d %q\n", Value(4), Value(4), Value(4))
    fmt.Printf("%q %x\n", "\xff", "\xff")
    fmt.Printf("%.2e %.3g %.2f %.2f\n", 0.00125, 12345.0, 0.125, 0.375)
}
