package fixedappend

func receiver(dst []byte, log []int, fail int) []byte {
	log[0] = 10*log[0] + 1
	if fail == 1 {
		panic("stop")
	}
	return dst
}
func value(back []byte, log []int, k, fail int) byte {
	log[0] = 10*log[0] + k
	if k == fail {
		panic("stop")
	}
	v := back[k-1]
	back[1] = back[1] + byte(k)
	return v
}
func Stage(dst, backing []byte, log []int, fail int) []byte {
	return append(receiver(dst, log, fail), value(backing, log, 2, fail), value(backing, log, 3, fail))
}
func Fixed16(b []byte, x byte) []byte {
	return append(b, x, x, x, x, x, x, x, x, x, x, x, x, x, x, x, x)
}
func Wide17(b []byte, x byte) []byte {
	return append(b, x, x, x, x, x, x, x, x, x, x, x, x, x, x, x, x, x)
}
func Int(b []int, x int) []int  { return append(b, x) }
func Spread(b, t []byte) []byte { return append(b, t...) }
func Empty(b []byte) []byte     { return append(b) }

func Int64(b []int64, x int64) []int64 { return append(b, x) }
func IntPair(b []int, x int) []int     { return append(b, x, x) }
func intReceiver(dst, log []int, fail int) []int {
	log[0] = 10*log[0] + 1
	if fail == 1 {
		panic("stop")
	}
	return dst
}
func intValue(back, log []int, fail int) int {
	log[0] = 10*log[0] + 2
	if fail == 2 {
		panic("stop")
	}
	v := back[2]
	back[1] = 117
	return v
}
func StageInt(dst, backing, log []int, fail int) []int {
	return append(intReceiver(dst, log, fail), intValue(backing, log, fail))
}

func Rune(b []rune, x rune) []rune                   { return append(b, x) }
func Int32Direct(b []int32, x int32) []int32 { return append(b, x) }
func RunePair(b []rune, x rune) []rune               { return append(b, x, x) }
func RuneSpread(b, tail []rune) []rune               { return append(b, tail...) }
func UInt32(b []uint32, x uint32) []uint32           { return append(b, x) }
func RuneIndex(dst, src []rune, i int) []rune        { return append(dst, src[i]) }

func runeReceiver(dst []rune, log []int, fail int) []rune {
	log[0] = 10*log[0] + 1
	if fail == 1 {
		panic("stop")
	}
	return dst
}
func runeValue(back []rune, log []int, fail int) rune {
	log[0] = 10*log[0] + 2
	if fail == 2 {
		panic("stop")
	}
	v := back[2]
	back[1] = 117
	return v
}
func StageRune(dst, backing []rune, log []int, fail int) []rune {
	return append(runeReceiver(dst, log, fail), runeValue(backing, log, fail))
}
