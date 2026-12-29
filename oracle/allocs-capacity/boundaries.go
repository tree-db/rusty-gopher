package slicecapacity

//go:noinline
func temporaryShape(s string) (int, int, byte) {
	b := []byte(s)
	full := b[:cap(b)]
	var tail byte
	if len(full) > len(b) {
		tail = full[len(full)-1]
	}
	if len(b) > 0 {
		b[0] = 't'
	}
	return len(b), cap(b), tail
}
