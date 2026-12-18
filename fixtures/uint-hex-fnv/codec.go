package hexfnv

import (
	"fmt"
	"hash/fnv"
	"strconv"
)

func Stamp(a byte, b uint64, c uint32, d int) string {
	return fmt.Sprintf("%%%01x/%016x/%0128x/%05d", a, b, c, int32(-42)) + "/" + strconv.Itoa(d)
}

func Sum(b []byte, at int) (uint64, uint64, int, uint32) {
	h := fnv.New64a()
	k := fnv.New32()
	n, _ := h.Write(b[:at])
	m, _ := h.Write(b[at:])
	got := h.Sum64()
	h.Reset()
	_, _ = k.Write(b)
	return got, h.Sum64(), n + m, k.Sum32()
}

func StampHash(d int, a uint64) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(Stamp(3, a, 9, d)))
	return h.Sum64()
}
