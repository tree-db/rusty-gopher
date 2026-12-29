package decoderviews

import "unicode/utf8"

type point struct {
	at int
	r  rune
}

func measure(s string) (int, int) {
	points := make([]point, len(s))
	b := []byte(s)
	count, next := 0, 0
	for i, r := range s {
		if i != next {
			panic("forward index")
		}
		actual, width := utf8.DecodeRune(b[i:])
		if actual != r {
			panic("forward rune")
		}
		points[count] = point{i, r}
		count++
		next += width
	}
	for end, j := len(s), count; end > 0; {
		r, width := utf8.DecodeLastRune(b[:end])
		end -= width
		j--
		if points[j].r != r || points[j].at != end {
			panic("backward rune")
		}
	}
	return count, next
}
