package main

import encoding "unicode/utf8"

func input(s string) string { println("once"); return s }

var n = encoding.RuneCountInString(input("\xe2\x82x؃"))

func init() { println("init", n, encoding.ValidString("�")) }
func main() {
	for _, s := range []string{"", "ASCII\x00", "é世界🧟", "\xc0\x80", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\xf0\x9f", "\xef\xbf\xbd"} {
		println(encoding.ValidString(s), encoding.RuneCountInString(s))
	}
	twoByteCensus()
}

// Use constructed raw strings, not only literals selected by the author.
func twoByteCensus() {
	valid, single, two := 0, 0, 0
	for hi := 0; hi < 256; hi++ {
		for lo := 0; lo < 256; lo++ {
			s := string([]byte{byte(hi), byte(lo)})
			legal := encoding.ValidString(s)
			n := encoding.RuneCountInString(s)
			println(legal, n)
			if legal {
				valid++
			}
			if n == 1 {
				single++
			} else {
				two++
			}
		}
	}
	println("pairs", valid, single, two)
}
