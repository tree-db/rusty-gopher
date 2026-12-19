package guard

func Guard(dst []rune, v rune) []rune {
	p := &dst
	dst = append(dst, v)
	return *p
}
