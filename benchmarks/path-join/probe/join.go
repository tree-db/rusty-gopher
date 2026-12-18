package joinprobe

func Add(dst []byte, s string) []byte { return append(dst, s...) }

func FromOld(dst []byte) []byte {
	return append(dst[:0], string(dst[1:])...)
}

// The tail's mutation must already be visible when append writes into
// the old backing. The returned string must not follow subsequent writes.
func tail(b []byte) string        { b[0] = 'p'; return string(b[:2]) }
func FromMutated(b []byte) []byte { return append(b[:1], tail(b)...) }
