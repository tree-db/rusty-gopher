package main

import (
	"fmt"

	"hexfnv.test"
)

func main() {
	for i := uint64(0); i < 4096; i++ {
		b := make([]byte, i%257)
		for j := range b {
			b[j] = byte(199*i + 31*uint64(j) + uint64(j*j))
		}
		n := i * 0x9e3779b185ebca87
		d := int(n)
		fmt.Println(hexfnv.Stamp(byte(i), n, uint32(n>>32), d), hexfnv.StampHash(d, n))
		h, empty, count, old := hexfnv.Sum(b, int((i>>1)%(uint64(len(b))+1)))
		fmt.Println(h, empty, count, old)
	}
	fmt.Println(hexfnv.Stamp(255, ^uint64(0), ^uint32(0), -1))
	h, empty, count, old := hexfnv.Sum(nil, 0)
	fmt.Println(h, empty, count, old)
}
