package main

import "encoding/binary"

func main() {
	buf := []byte{99, 1, 2, 3, 4, 5, 6, 7, 8, 77}
	view := buf[1:9]
	le := binary.LittleEndian
	be := binary.BigEndian
	read32 := le.Uint32
	put32 := be.PutUint32
	println(le.Uint16(view), be.Uint16(view))
	println(read32(view), be.Uint32(view))
	println(le.Uint64(view), be.Uint64(view))

	le.PutUint64(view, 0x0102030405060708)
	println(view[0], view[7], be.Uint16(view))
	put32(view[1:], 0x11223344)
	le.PutUint16(view[4:], 0x6677)
	be.PutUint16(view[6:], 0x8899)
	println(buf[0], buf[1], buf[2], buf[3], buf[4], buf[5], buf[6], buf[7], buf[8], buf[9])
	le.PutUint32(view, 0xa1b2c3d4)
	println(read32(view), be.Uint32(view))
	be.PutUint64(view, 0x0102030405060708)
	println(le.Uint64(view), be.Uint64(view), buf[0], buf[9])
}
