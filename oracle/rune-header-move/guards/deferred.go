package guard

func done(log []int) { log[0] = 19 }

func Guard(dst []rune, v rune, log []int) []rune {
	defer done(log)
	dst = append(dst, v)
	return dst
}
