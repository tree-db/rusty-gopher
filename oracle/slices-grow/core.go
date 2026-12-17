package probe

import ss "slices"

type Bytes []byte

func Byte(s []byte, n int) []byte        { return ss.Grow(s, n) }
func Named(s Bytes, n int) Bytes         { return ss.Grow[Bytes, byte](s, n) }
func Int16(s []int16, n int) []int16     { return ss.Grow[[]int16](s, n) }
func Rune(s []rune, n int) []rune        { return ss.Grow(s, n) }
func Int(s []int, n int) []int           { return ss.Grow(s, n) }
func Text(s []string, n int) []string    { return ss.Grow(s, n) }
func Bool(s []bool, n int) []bool        { return ss.Grow(s, n) }
func Float(s []float64, n int) []float64 { return ss.Grow(s, n) }

func note(s []byte, count []int, n int) int {
	count[0] = count[0] + 1
	all := s[:cap(s)]
	all[2] = 77
	return n
}

func NoteBeforeGrow(s []byte, count []int, n int) []byte {
	return ss.Grow(s, note(s, count, n))
}
