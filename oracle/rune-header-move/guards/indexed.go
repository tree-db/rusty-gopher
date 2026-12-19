package guard

func Guard(dst [][]rune, v rune) [][]rune {
	dst[0] = append(dst[0], v)
	return dst
}
