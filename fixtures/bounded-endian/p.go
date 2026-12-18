package fixture

import (
	"encoding/binary"
	"math/bits"
)

// The existing rotation adapter activates the same sibling-trap fence
// that other exact features do in TreeDB. It is not a length proof.
func RotateForTest(x uint64) uint64 { return bits.RotateLeft64(x, -3) }

type Words struct {
	A uint32
	B uint64
	C uint32
	D uint16
}

func Decode(src []byte) Words {
	_ = src[17]
	return Words{
		A: binary.LittleEndian.Uint32(src[0:4]),
		B: binary.LittleEndian.Uint64(src[4:12]),
		C: binary.LittleEndian.Uint32(src[12:16]),
		D: binary.LittleEndian.Uint16(src[16:18]),
	}
}

func DecodeIf(src []byte) (Words, bool) {
	if len(src) < 18 {
		return Words{}, false
	}
	return Words{
		A: binary.BigEndian.Uint32(src[0:4]),
		B: binary.BigEndian.Uint64(src[4:12]),
		C: binary.BigEndian.Uint32(src[12:16]),
		D: binary.BigEndian.Uint16(src[16:18]),
	}, true
}
