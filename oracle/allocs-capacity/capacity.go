package slicecapacity

//go:noinline
func localCapacity(s string) (int, int, byte) {
	b := []byte(s)
	extent := b[:cap(b)]
	pad := extent[len(b)]
	b[0] = 'X'
	return len(b), cap(b), pad
}

//go:noinline
func escapingCopy(s string) []byte {
	return []byte(s)
}

func ByteLen(s string) int {
	b := []byte(s)
	return len(b)
}
