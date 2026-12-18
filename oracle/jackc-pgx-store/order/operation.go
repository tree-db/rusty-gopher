package order

// The operations are ordinary translated Go. The separate drivers recover
// native panics to compare exactly when each language commits the store.
func left(dst []byte, log []int, fail bool) []byte {
	log[0] = log[0]*10 + 1
	if fail {
		panic("left")
	}
	return dst
}

func right(back []byte, log []int, fail bool) [4]byte {
	log[0] = log[0]*10 + 2
	back[0] = 99
	back[2] = 78
	if fail {
		panic("right")
	}
	return [4]byte{5, 6, 7, 8}
}

func Apply(dst, backing []byte, log []int, failLeft, failRight bool) {
	*(*[4]byte)(left(dst, log, failLeft)) = right(backing, log, failRight)
}

func StoreOne(dst []byte, n byte) {
	*(*[1]byte)(dst) = [1]byte{n}
}

func StoreMax(dst []byte, n byte) {
	*(*[64]byte)(dst) = [64]byte{0: n, 39: 88, 63: 105}
}
