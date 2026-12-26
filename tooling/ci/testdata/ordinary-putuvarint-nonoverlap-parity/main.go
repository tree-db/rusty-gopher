package main

import "encoding/binary"

func mutate(dst []byte, value uint64) {
    first := binary.PutUvarint(((dst)[(1):(11)]), (value))
    second := binary.PutUvarint(dst[(12):(15)], (16385))
    binary.PutUvarint((dst)[(16):(17)], (117))
    println("counts", value, first, second)
}

func main() {
    for _, value := range []uint64{300, ^uint64(0)} {
        backing := []byte{201, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 202, 221, 222, 223, 203, 224, 204}
        alias := backing[1:17]
        mutate(backing, value)
        println("buffer", backing[0],
            alias[0], alias[1], alias[2], alias[3], alias[4], alias[5], alias[6], alias[7],
            alias[8], alias[9], alias[10], alias[11], alias[12], alias[13], alias[14], alias[15],
            backing[17])
    }
}
