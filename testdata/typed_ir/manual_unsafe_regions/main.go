package main

import "unsafe"

type Stamp struct {
    Word uint16
    Kind uint8
}

const StampBytes = int(unsafe.Sizeof(Stamp{}))

var before = 3
var firstLittle = func() bool {
    v := uint16(1)
    return *(*byte)(unsafe.Pointer(&v)) == 1
}()
var observed = firstLittle

func ReadStamp(data []byte) Stamp {
    var word uint16
    view := (*[2]byte)(unsafe.Pointer(&word))
    view[0], view[1] = data[0], data[1]
    return Stamp{Word: word, Kind: data[2]}
}

// The selected command never calls this ordinary source method.
func (s *Stamp) LowByte() byte {
    return *(*byte)(unsafe.Pointer(&s.Word))
}

func main() {
    data := []byte{0x12, 0x34, 7}
    first := ReadStamp(data)
    data[0] = 0xab
    second := ReadStamp(data)
    println(before, firstLittle, observed, StampBytes)
    println(first.Word, first.Kind, second.Word, second.Kind, data[0])
}
