package main

import "encoding/binary"

func guarded(dst []byte, value uint64) int {
    if len(dst) >= 10 {
        return binary.PutUvarint(dst, value)
    }
    return -1
}

func main() {
    var absent []byte
    println("nil", absent == nil, guarded(absent, 19))
    empty := make([]byte, 0)
    println("empty", empty == nil, guarded(empty, 23))
    sizes := []int{0, 9, 10, 11}
    values := []uint64{16385, ^uint64(0), ^uint64(0), 16385}
    for j, size := range sizes {
        backing := []byte{17, 34, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 68}
        alias := backing[1:13]
        count := guarded(backing[2:2+size], values[j])
        println("view", size, count, backing[0],
            alias[0], alias[1], alias[2], alias[3], alias[4], alias[5],
            alias[6], alias[7], alias[8], alias[9], alias[10], alias[11], backing[13])
    }
}
