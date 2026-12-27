package main

import "encoding/binary"

func wide(dst []byte, value uint64) int {
    return binary.PutUvarint(dst[2:12], value)
}
func short(dst []byte) int {
    return binary.PutUvarint(dst[3:5], 16383)
}
func discarded(dst []byte) {
    binary.PutUvarint(dst[4:5], 5)
}
func main() {
    values := []uint64{0, 127, 128, 300, 16383, 16384, ^uint64(0)}
    for _, value := range values {
        backing := []byte{161, 178, 221, 221, 221, 221, 221, 221, 221, 221, 221, 221, 195, 212}
        alias := backing[1:13]
        n := wide(backing, value)
        decoded, used := binary.Uvarint(backing[2:2+n])
        println("wide", value, n, decoded, used, backing[0],
            alias[0], alias[1], alias[2], alias[3], alias[4], alias[5], alias[6],
            alias[7], alias[8], alias[9], alias[10], alias[11], backing[13])
    }
    backing := []byte{91, 92, 93, 221, 221, 94, 95}
    alias := backing[2:6]
    n := short(backing)
    decoded, used := binary.Uvarint(backing[3:3+n])
    println("short", n, decoded, used, backing[0], backing[1],
        alias[0], alias[1], alias[2], alias[3], backing[6])
    discarded(backing)
    println("discard", backing[0], backing[1],
        alias[0], alias[1], alias[2], alias[3], backing[6])
}
