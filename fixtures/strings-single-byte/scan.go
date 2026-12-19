package scan

import text "strings"

const dot = "."

func Dots(s string) (int, int)  { return text.Count(s, dot), text.LastIndex(s, "."+"") }
func Nuls(s string) (int, int)  { return text.Count(s, "\x00"), text.LastIndex(s, "\x00") }
func High(s string) (int, int)  { return text.Count(s, "\xff"), text.LastIndex(s, "\xff") }
func Inner(s string) (int, int) { return text.Count(s, "\x80"), text.LastIndex(s, "\x80") }

func BareLen(s string) int { return len([]byte(s)) }
func FoldedLen() int       { return (len)("abc") }

func mark(trace []int, s string) string {
	trace[0] = trace[0] + 1
	return s
}

func MarkCount(trace []int, s string) int     { return text.Count(mark(trace, s), dot) }
func MarkLastIndex(trace []int, s string) int { return text.LastIndex(mark(trace, s), dot) }
