package main
import mb "math/bits"

func report(a byte, b uint16, c uint32, d uint64, e uint) {
    println(mb.OnesCount8(a), mb.TrailingZeros8(a),
        mb.OnesCount16(b), mb.TrailingZeros16(b),
        mb.OnesCount32(c), mb.TrailingZeros32(c),
        mb.OnesCount64(d), mb.TrailingZeros64(d),
        mb.OnesCount(e), mb.TrailingZeros(e))
}

var visits int
func sample() uint32 {
    visits++
    return 0x40
}

type localCounter uint8
func (localCounter) OnesCount8(x uint8) int { return int(x)+100 }

func main() {
    report(0,0,0,0,0)
    report(1<<7,1<<15,1<<31,1<<63,1<<(mb.UintSize-1))
    report(^uint8(0),^uint16(0),^uint32(0),^uint64(0),^uint(0))
    report(0x34,0x34,0x34,0x34,0x34)
    println(mb.OnesCount32(sample()), mb.TrailingZeros32(sample()))
    mb.OnesCount32(sample())
    println(visits)
    println(localCounter(1).OnesCount8(7))
}
