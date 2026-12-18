package main

const wordSize = 4 << (^uintptr(0) >> 63)

func lane[T []byte | string](s T) uintptr {
	if wordSize == 4 {
		return uintptr(s[0]) | uintptr(s[1])<<8 | uintptr(s[2])<<16 | uintptr(s[3])<<24
	}
	return uintptr(uint64(s[0]) | uint64(s[1])<<8 | uint64(s[2])<<16 | uint64(s[3])<<24 | uint64(s[4])<<32 | uint64(s[5])<<40 | uint64(s[6])<<48 | uint64(s[7])<<56)
}
func byteEnd[T string | []byte](s T) byte {
	const offset = 0
	b := (s)[offset]
	if b >= 128 {
		return b - 128
	}
	return b
}
func countOnly[T string | []byte]() int { return 7 }
