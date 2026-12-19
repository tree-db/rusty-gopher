package guard

func Guard(dst []rune, v rune) []rune {
	read := func() []rune { return dst }
	dst = append(dst, v)
	return read()
}
