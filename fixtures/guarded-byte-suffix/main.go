package main

import "fmt"

const blockSize = 8
const high uintptr = 0x8000000000000080

func packet[T string | []byte](p T) uintptr {
	if blockSize == 4 {
		return uintptr(p[0]) | uintptr(p[3])<<24
	}
	return uintptr(p[0]) | uintptr(p[blockSize-1])<<56
}

func pairBytes(p []byte) bool {
	return len(p) > 2*blockSize && (packet(p)|packet(p[blockSize:]))&high == 0
}
func pairText(p string) bool {
	return len(p) > 2*blockSize && (packet(p)|packet(p[blockSize:]))&high == 0
}

func edgeBytes(p []byte) bool {
	return len(p) > 2*blockSize && (packet(p)|packet(p[blockSize+1:]))&high == 0
}

func loopBytes(p []byte) int {
	for len(p) > 4*blockSize && ((packet(p)|packet(p[blockSize:]))|(packet(p[2*blockSize:])|packet(p[3*blockSize:])))&high == 0 {
		p = p[4*blockSize:]
	}
	return len(p)
}
func loopText(p string) int {
	for len(p) > 4*blockSize && ((packet(p)|packet(p[blockSize:]))|(packet(p[2*blockSize:])|packet(p[3*blockSize:])))&high == 0 {
		p = p[4*blockSize:]
	}
	return len(p)
}

func main() {
	for n := 0; n < 72; n++ {
		for mode := 0; mode < 3; mode++ {
			p := make([]byte, n)
			if mode == 1 {
				for i := 0; i < n; i++ {
					p[i] = byte(n*9 + i*17)
				}
			}
			if mode == 2 && n > 0 {
				p[n-1] = 128
			}
			s := string(p)
			a := pairBytes(p)
			b := pairText(s)
			c := edgeBytes(p)
			left := loopBytes(p)
			right := loopText(s)
			fmt.Println(n, mode, a, b, c, left, right)
		}
	}
}
