package window

type ByteWindow []byte
type RawText string

func Copy(dst []byte, src string) int {
	return copy(dst, src)
}

func CopyNamed(dst ByteWindow, src RawText) int {
	return (copy)(dst, src)
}

func CopyView(dst []byte, start, end, limit int, src string, lo, hi int) int {
	return copy(dst[start:end:limit], src[lo:hi])
}

func CopyLiteral(dst []byte) int {
	return copy(dst, "\x00\xc0\xffe\u0301\U0001f9ea")
}

func CopySnapshot(dst, src []byte) int {
	return copy(dst, string(src))
}

type Carrier struct {
	Bytes []byte
	Step  int
}

func destination(carrier *Carrier) []byte {
	carrier.Step = 1
	return carrier.Bytes
}

func source(carrier *Carrier) string {
	if carrier.Step != 1 {
		panic("source before destination")
	}
	carrier.Bytes[2] = 99
	carrier.Bytes = []byte{20, 21}
	carrier.Step = 2
	return "xy"
}

func Stage() (int, byte, byte, byte, byte, int) {
	old := []byte{1, 2, 3}
	carrier := &Carrier{Bytes: old}
	n := copy(destination(carrier), source(carrier))
	return n, old[0], old[1], old[2], carrier.Bytes[0], carrier.Step
}

func Pair() (int, int, byte, byte) {
	b := []byte{'0', '0'}
	a, c := copy(b, "A"), copy(b, "BC")
	return a, c, b[0], b[1]
}
