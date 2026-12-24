package extword

// ReadWord returns an ordinary little-endian scalar from four visible bytes.
func ReadWord(src []byte) uint32 {
    return uint32(src[0]) | uint32(src[1])<<8 |
        uint32(src[2])<<16 | uint32(src[3])<<24
}
