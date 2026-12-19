package primitives

import (
	text "strings"
	utf "unicode/utf8"
)

func Bounded(s string, n int) string {
	r := []rune(s)
	if len(r) < n {
		return s
	}
	return string(r[:n])
}

func BoundedMinus(s string, n int) string {
	if n <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-2])
}

func Valid(s string) bool             { return (utf.ValidString)(s) }
func HasSuffix(s, suffix string) bool { return (text.HasSuffix)(s, suffix) }

func mark(s string, events *int, item int) string {
	*events = *events*10 + item
	return s
}

func EvaluateOnce(s, suffix string) (bool, bool, int) {
	var events int
	valid := utf.ValidString(mark(s, &events, 1))
	tail := text.HasSuffix(mark(s, &events, 2), mark(suffix, &events, 3))
	return valid, tail, events
}
