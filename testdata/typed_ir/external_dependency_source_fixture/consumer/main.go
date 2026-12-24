package main

import "example.invalid/extword"

func main() {
    a := [6]byte{9, 0x34, 0x12, 0x00, 0xff, 8}
    first := extword.ReadWord(a[1:5])
    println(first, a[0], a[5])
    b := [4]byte{0x01, 0x02, 0x03, 0x04}
    println(extword.ReadWord(b[:]))
}
