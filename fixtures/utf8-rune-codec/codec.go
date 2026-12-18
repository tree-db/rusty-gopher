package codec

import chars "unicode/utf8"

func Last(s string, b []byte) (rune, int, rune, int) {
	r, n := chars.DecodeLastRuneInString(s)
	q, m := chars.DecodeLastRune(b)
	return r, n, q, m
}

func LastNil() (rune, int) { return chars.DecodeLastRune(nil) }

func LastConverted(s string) (rune, int) { return chars.DecodeLastRune([]byte(s)) }

func Encode(dst []byte, r rune) int { return chars.EncodeRune(dst, r) }

func EncodeDiscarded(s string, r rune) int { return chars.EncodeRune([]byte(s), r) }

func WriteLive(dst []byte, r rune, off, n int) int {
	return chars.EncodeRune(dst[off:off+n], r)
}
