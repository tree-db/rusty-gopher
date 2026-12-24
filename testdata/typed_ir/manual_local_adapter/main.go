package main

type Pair struct {
	tag uint16
	value uint32
}

func decodePair(b []byte) Pair {
	return Pair{
		tag: uint16(b[0]) | uint16(b[1])<<8,
		value: uint32(b[2]) | uint32(b[3])<<8 | uint32(b[4])<<16 | uint32(b[5])<<24,
	}
}

func main() {
	raw := []byte{90, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12, 80}
	a := decodePair(raw[1:7])
	println(a.tag, a.value, raw[0], raw[7])
	b := decodePair([]byte{1, 0, 2, 0, 0, 0})
	println(b.tag, b.value)
}
