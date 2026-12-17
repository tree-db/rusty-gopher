package widths

type Register uint16

func (r Register) Negate() Register { return -r }

func Neg8(x uint8) uint8    { return -x }
func Neg16(x uint16) uint16 { return -x }
func Neg32(x uint32) uint32 { return -x }
func Neg64(x uint64) uint64 { return -x }
func NegWord(x uint) uint   { return -x }

func next(s []uint16) uint16 {
	s[0]++
	return s[0]
}

func NegNext(s []uint16) uint16 { return -next(s) }
