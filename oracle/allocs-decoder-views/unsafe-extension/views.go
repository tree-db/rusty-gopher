package unsafeextension

import "unicode/utf8"

type point struct {
	r rune
	n int
}

//go:noinline
func extended(s string, end int) (rune, int) {
	points := make([]point, 1)
	b := []byte(s)
	b[0] = 'z'
	r, width := utf8.DecodeLastRune(b[:end])
	points[0] = point{r, width}
	return points[0].r, points[0].n
}
