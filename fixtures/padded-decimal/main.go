package main

import "fmt"

func left() int16   { fmt.Println("left"); return -2 }
func right() uint64 { fmt.Println("right"); return 7 }

func contents(s string) string {
	b := make([]byte, len(s))
	copy(b, []byte(s))
	return fmt.Sprintf("%02d|%q", cap(b), []byte(s))
}

func main() {
	fmt.Println(fmt.Sprintf("%%|%01d|%02d|%04d|%020d|%0128d", int8(0), int16(-1), int32(-7), int64(-1<<63), uint64(1<<64-1)))
	fmt.Println(fmt.Sprintf("%02d/%02d/%04d/%04d", uint8(255), int32(-1<<31), int64(-123456789123456789), uint32(1<<32-1)))
	fmt.Println(contents("a\xffb"))
	fmt.Println(fmt.Sprintf("%04d/%02d", left(), right()))
}
