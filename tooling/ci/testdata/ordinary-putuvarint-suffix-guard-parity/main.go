package main

import "encoding/binary"

func suffix(dst []byte, pos int, value uint64) int {
    if pos >= 0 {
        if len(dst)-pos >= 10 {
            return binary.PutUvarint(dst[pos:], value)
        }
    }
    return -1
}

func main() {
    positions := []int{-9223372036854775808, -1, 0, 2, 4, 5, 14, 15, 9223372036854775807}
    values := []uint64{^uint64(0), 16385, 128, 16385, ^uint64(0), ^uint64(0), 300, 300, ^uint64(0)}
    for j, pos := range positions {
        backing := []byte{11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154}
        alias := backing[1:13]
        count := suffix(backing, pos, values[j])
        println("suffix", pos, count, backing[0],
            alias[0], alias[1], alias[2], alias[3], alias[4], alias[5],
            alias[6], alias[7], alias[8], alias[9], alias[10], alias[11], backing[13])
    }
}
