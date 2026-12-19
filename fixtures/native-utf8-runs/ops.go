package utf8runs

import (
	text "strings"
	utf "unicode/utf8"
)

func Repair(input, replacement string) string { return (text.ToValidUTF8)(input, replacement) }
func StartsRune(input byte) bool              { return (utf.RuneStart)(input) }

func mark(s string, steps *int, item int) string {
	*steps = *steps*10 + item
	return s
}

func Observe(input, replacement string) (string, int) {
	var steps int
	out := text.ToValidUTF8(mark(input, &steps, 1), mark(replacement, &steps, 2))
	return out, steps
}
