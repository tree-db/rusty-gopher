package main

import "encoding/binary"

func measuredCount(v uint64) int {
    var scratch [binary.MaxVarintLen64]byte
    return binary.PutUvarint(scratch[:], v)
}

func observeFull(v uint64) {
    var storage [binary.MaxVarintLen64]byte
    storage[0] = 11
    storage[1] = 12
    storage[2] = 13
    storage[3] = 14
    storage[4] = 15
    storage[5] = 16
    storage[6] = 17
    storage[7] = 18
    storage[8] = 19
    storage[9] = 20
    alias := storage[:]
    n := binary.PutUvarint(storage[:], v)
    println("full", v, n, len(alias), cap(alias),
        int(storage[0]), int(storage[1]), int(storage[2]), int(storage[3]), int(storage[4]),
        int(storage[5]), int(storage[6]), int(storage[7]), int(storage[8]), int(storage[9]),
        int(alias[0]), int(alias[1]), int(alias[2]), int(alias[3]), int(alias[4]),
        int(alias[5]), int(alias[6]), int(alias[7]), int(alias[8]), int(alias[9]))
    alias[9] = 77
    storage[0] = 88
    println("full-alias", v, int(storage[0]), int(alias[0]), int(storage[9]), int(alias[9]))
}

func observePrefix(v uint64) {
    var key [1 + binary.MaxVarintLen64]byte
    key[0] = 2
    key[1] = 11
    key[2] = 12
    key[3] = 13
    key[4] = 14
    key[5] = 15
    key[6] = 16
    key[7] = 17
    key[8] = 18
    key[9] = 19
    key[10] = 20
    alias := key[:]
    n := binary.PutUvarint(key[1:], v)
    println("prefix", v, n, len(alias), cap(alias),
        int(key[0]), int(key[1]), int(key[2]), int(key[3]), int(key[4]), int(key[5]),
        int(key[6]), int(key[7]), int(key[8]), int(key[9]), int(key[10]),
        int(alias[0]), int(alias[1]), int(alias[2]), int(alias[3]), int(alias[4]), int(alias[5]),
        int(alias[6]), int(alias[7]), int(alias[8]), int(alias[9]), int(alias[10]))
    alias[0] = 77
    key[10] = 88
    println("prefix-alias", v, int(key[0]), int(alias[0]), int(key[10]), int(alias[10]))
}

func observeTiny() {
    var key [3]byte
    key[0] = 2
    alias := key[:]
    n := binary.PutUvarint(key[1:], 16383)
    println("tiny", n, len(alias), cap(alias),
        int(key[0]), int(key[1]), int(key[2]), int(alias[0]), int(alias[1]), int(alias[2]))
    alias[1] = 33
    key[2] = 44
    println("tiny-alias", int(key[1]), int(alias[1]), int(key[2]), int(alias[2]))
}

func main() {
    println("count", measuredCount(0), measuredCount(127), measuredCount(128), measuredCount(300), measuredCount(^uint64(0)))
    observeFull(128)
    observeFull(^uint64(0))
    observePrefix(0)
    observePrefix(300)
    observePrefix(^uint64(0))
    observeTiny()
}
