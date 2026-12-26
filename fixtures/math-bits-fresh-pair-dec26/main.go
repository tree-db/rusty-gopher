package main

import "math/bits"

type Word uint64
type WordAlias = Word
func rotateWord[T ~uint64](value T,count int) T {
    return T(bits.RotateLeft64(uint64(value),count))
}
func measure(w uint,a uint8,b uint16,c uint32,d uint64,k int) {
    println(bits.LeadingZeros(w),bits.LeadingZeros8(a),bits.LeadingZeros16(b),bits.LeadingZeros32(c),bits.LeadingZeros64(d))
    println(bits.Reverse(w),bits.Reverse8(a),bits.Reverse16(b),bits.Reverse32(c),bits.Reverse64(d))
    println(bits.ReverseBytes(w),bits.ReverseBytes16(b),bits.ReverseBytes32(c),bits.ReverseBytes64(d))
    println(bits.RotateLeft(w,k),bits.RotateLeft8(a,k),bits.RotateLeft16(b,k),bits.RotateLeft32(c,k),bits.RotateLeft64(d,k),rotateWord[WordAlias](Word(d),k))
    bits.Reverse8(a)
}
func main() {
    measure(0,0,0,0,0,0)
    measure(0x0102030405060708,0x81,0x80ff,0xa1020304,0x8811223344556677,-1)
    measure(^uint(0),^uint8(0),^uint16(0),^uint32(0),^uint64(0),65)
    measure(0x8000000000000001,0x42,0xff00,0x01010101,0x1234567890abcdef,-(1<<40)+17)
    measure(0x0123456789abcdef,0x90,0x1234,0x89abcdef,0x76543210fedcba98,-1<<63)
    measure(0x1100040066008800,0x07,0x00a8,0x01234000,0x0700000000000090,1<<63-1)
}
