package main

import "encoding/binary"

type readWord interface{ Uint16([]byte) uint16 }
type writeWord interface{ PutUint16([]byte, uint16) }

func readNow[T readWord](v T, data []byte) uint16 {
	return v.Uint16(data)
}

func bindRead[T readWord](v T) func([]byte) uint16 {
	return v.Uint16
}

func putNow[T writeWord](v T, data []byte, word uint16) {
	v.PutUint16(data, word)
}

func bindPut[T writeWord](v T) func([]byte, uint16) {
	return v.PutUint16
}

func main() {
	little := binary.LittleEndian
	big := binary.BigEndian
	readBig := bindRead(&big)
	readLittle := bindRead(&little)
	putBig := bindPut(&big)
	data := []byte{0x7a, 0x12, 0x34, 0x7b}
	window := data[1:3]
	println(readNow(&little, window), readBig(window))
	putBig(window, 0x5678)
	println(data[0], data[1], data[2], data[3], readNow(&big, window))
	putNow(&little, window, 0x9abc)
	println(data[0], data[1], data[2], data[3], readLittle(window))
}
