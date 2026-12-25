package main

import u "unicode/utf8"

func compare(s string, b []byte) {
	r, n := u.DecodeRuneInString(s)
	q, m := u.DecodeRune(b)
	println(r, n, q, m)
}

func main() {
	var nilBytes []byte
	compare("", nilBytes)
	compare("", []byte{})
	compare("\x00", []byte{0})
	compare("Z", []byte{90})
	compare("é", []byte{0xc3, 0xa9})
	compare("日", []byte{0xe6, 0x97, 0xa5})
	compare("🙂", []byte{0xf0, 0x9f, 0x99, 0x82})
	compare("\U0010ffff", []byte{0xf4, 0x8f, 0xbf, 0xbf})
	compare("\ufffd", []byte{0xef, 0xbf, 0xbd})
	compare("\xe6\x97", []byte{0xe6, 0x97})
	compare("\xc0\x80", []byte{0xc0, 0x80})
	compare("\xed\xa0\x80", []byte{0xed, 0xa0, 0x80})
	compare("\xf4\x90\x80\x80", []byte{0xf4, 0x90, 0x80, 0x80})
	compare("\x80", []byte{0x80})
	for a := 0; a < 256; a++ {
		for b := 0; b < 256; b++ {
			pair := []byte{byte(a), byte(b)}
			compare(string(pair), pair)
		}
	}
	backing := []byte{9, 0xe6, 0x97, 0xa5, 7}
	compare(string(backing[1:4]), backing[1:4])
	compare(string(backing[1:3]), backing[1:3])
	backing[2] = 0xff
	compare(string(backing[1:4]), backing[1:4])
	_, width := u.DecodeRuneInString("z")
	println(width)
	r, _ := u.DecodeRune([]byte{0})
	println(r)
	u.DecodeRune(nilBytes)
	u.DecodeRuneInString("")
	println(u.ValidString("\xff"), u.RuneCountInString("aé"))
}
