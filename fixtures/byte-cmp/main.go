package main

import (
	C "cmp"
	"fmt"

	fake "example.org/byte-cmp/fake"
)

func note(log []byte, step, result byte) byte {
	log[0] = 10*log[0] + step
	return result
}

func main() {
	for a := 0; a < 256; a++ {
		for b := 0; b < 256; b++ {
			fmt.Println(a, b, C.Compare(byte(a), byte(b)))
		}
	}
	fmt.Println(C.Compare[byte](255, 0), C.Compare[uint8](0, 255), fake.Compare(2, 3))
	log := []byte{0}
	result := C.Compare(note(log, 1, 255), note(log, 2, 127))
	fmt.Println(result, log[0])
}
