package main

import (
	"fmt"
	ba "internal/bytealg"
)

func dynamic(s string) (uint32, uint32) { return ba.HashStrRev([]byte(s)) }
func main() {
	data := []byte{0xff, 0x80, 0, 0xff, 0x80, 0, 0x7f}
	tail := data[:2]
	fmt.Println(ba.IndexRabinKarp[[]byte](data, tail))
	fmt.Println(ba.LastIndexRabinKarp(data, tail))
	data[0] = 4
	fmt.Println(ba.IndexRabinKarp(data, data[3:5]))
	fmt.Println(ba.LastIndexRabinKarp[string]("\xff\x80\xff\x80", "\xff\x80"))
	h, p := ba.HashStr[[]byte](data)
	fmt.Println(h, p)
	hr, pr := ba.HashStrRev(data)
	fmt.Println(hr, pr)
	hr, pr = dynamic("日本\xff")
	fmt.Println(hr, pr)
	h, p = ba.HashStrRev[string]("日本\xff")
	fmt.Println(h, p)
	fmt.Println(ba.Cutover(-17), ba.Cutover(64), (len)("xyz"))
}
