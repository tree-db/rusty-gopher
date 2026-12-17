package main

import "fmt"

func main() {
	b := make([]byte, 11)
	bp := b[3:]
	var state uint64 = 17
	for i := 0; i < 257; i++ {
		for j := 0; j < 8; j++ {
			state = state*6364136223846793005 + 1
			bp[j] = byte(state >> 48)
		}
		str := string(bp)
		left := lane(bp)
		right := lane(str)
		sameSlice := lane[[]uint8](b[3:11])
		sameText := lane[string](str)
		fmt.Println(uint64(left), uint64(right), uint64(sameSlice), uint64(sameText))
	}
	p := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	top := lane(p)
	wrap := top + uintptr(1)
	signed := int64(top)
	negative := -1
	widened := uint64(uintptr(negative))
	x := byteEnd(p)
	y := byteEnd("\x00\xff")
	fmt.Println(uint64(top), uint64(wrap), signed, widened, x, y, wordSize)
	var signedSh int = 64
	fmt.Println(uint64(top >> signedSh))
}
