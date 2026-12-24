package main

import (
    "example.invalid/extstate"
    "unsafe"
)

type Mark struct {
    Number uint32
    Tag byte
}

const MarkBytes = int(unsafe.Sizeof(Mark{}))

var externalBefore = extstate.Value(0)
var nativeLittleEndian = func() bool {
    v := uint16(1)
    return *(*byte)(unsafe.Pointer(&v)) == 1
}()
var externalAfter = extstate.Value(1)
var combined = externalBefore + externalAfter

func DecodeMark(data []byte) Mark {
    var number uint32
    view := (*[4]byte)(unsafe.Pointer(&number))
    view[0], view[1], view[2], view[3] = data[0], data[1], data[2], data[3]
    return Mark{Number: number, Tag: data[4]}
}

// This ordinary source method remains present outside the selected command.
func (m *Mark) LowByte() byte {
    return *(*byte)(unsafe.Pointer(&m.Number))
}

func main() {
    data := []byte{0x12, 0x34, 0, 0, 9}
    first := DecodeMark(data)
    data[1] = 0x56
    second := DecodeMark(data)
    println(externalBefore, nativeLittleEndian, externalAfter, combined, MarkBytes)
    println(first.Number, first.Tag, second.Number, second.Tag, data[1], extstate.Value(2))
}
