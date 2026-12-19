package runemove

func Move(dst []rune, v rune) []rune {
	dst = append(dst, v)
	return dst
}

func CopyHeader(dst []rune, v rune) ([]rune, []rune) {
	copy := dst
	dst = append(dst, v)
	return dst, copy
}

func Other(dst, src []rune, v rune) []rune {
	dst = append(src, v)
	return dst
}

func SelfRead(dst []rune) []rune {
	dst = append(dst, dst[0])
	return dst
}

func observe(dst []rune, v rune) rune {
	if len(dst) > 0 {
		dst[0] = dst[0] + 11
	}
	return v
}

func Effect(dst []rune, v rune) []rune {
	dst = append(dst, observe(dst, v))
	return dst
}
