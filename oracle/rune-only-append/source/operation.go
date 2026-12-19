package runeappend

func receiver(dst []rune, log []int, fail int) []rune {
	log[0] = 10*log[0] + 1
	if fail == 1 {
		panic("stop")
	}
	return dst
}

func value(back []rune, log []int, step, fail int) rune {
	log[0] = 10*log[0] + step
	if fail == step {
		panic("stop")
	}
	got := back[step]
	back[1] = back[1] + rune(step)
	return got
}

func One(dst, back []rune, log []int, fail int) []rune {
	return append(receiver(dst, log, fail), value(back, log, 2, fail))
}

func Many(dst, back []rune, log []int, fail int) []rune {
	return append(receiver(dst, log, fail), value(back, log, 2, fail), value(back, log, 3, fail))
}

func SmallMany(dst []uint16, v1, v2 uint16) []uint16 {
	return append(dst, v1, v2)
}
