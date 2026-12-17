package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/pierrec/lz4/v4/internal/xxh32"
)

func payload(n int, seed uint64) []byte {
	b := make([]byte, n)
	seed ^= 0xa1b2c3d4e5f60708
	for i := range b {
		seed = seed*6364136223846793005 + 1442695040888963407
		b[i] = byte(seed >> 39)
	}
	return b
}

var sink uint32

func allocations() {
	in := payload(4096, 4)
	var h xxh32.XXHZero
	h.Write(in)
	h.Reset()
	count := func(name string, f func()) { fmt.Printf("alloc %s %.2f\n", name, testing.AllocsPerRun(500, f)) }
	count("oneshot_4KiB", func() { sink = xxh32.ChecksumZero(in) })
	count("write_and_reset_4KiB", func() { h.Write(in); h.Reset() })
	count("write_sum32_reset_4KiB", func() { h.Write(in); sink = h.Sum32(); h.Reset() })
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--allocations" {
		allocations()
		return
	}
	lengths := make([]int, 35)
	for i := range lengths {
		lengths[i] = i
	}
	lengths = append(lengths, 63, 64, 65, 127, 128, 129, 255, 256, 257, 1023, 1024, 1025, 4095, 4096, 4097, 65521, 65536)
	for _, length := range lengths {
		for off := 0; off < 4; off++ {
			whole := payload(length+off, uint64(off))
			in := whole[off:]
			for _, step := range []int{1, 2, 3, 7, 15, 16, 17, 23, 64, 257, 8192} {
				if length > 4097 && step < 7 {
					continue
				}
				var h xxh32.XXHZero
				trace := uint64(0xcbf29ce484222325)
				n0, e0 := h.Write(nil)
				if n0 != 0 || e0 != nil {
					panic("empty initial count")
				}
				for j := 0; j < length; j += step {
					end := j + step
					if end > length {
						end = length
					}
					n, err := h.Write(in[j:end])
					if err != nil {
						panic(err)
					}
					trace = (trace ^ (uint64(n) | uint64(h.Sum32())<<32)) * 1099511628211
				}
				expected := xxh32.ChecksumZero(in)
				before := h.Sum32()
				if before != expected {
					panic("stream differs from one-shot")
				}
				prefix := make([]byte, 3, 20)
				copy(prefix, []byte{0, 128, 255})
				sum := h.Sum(prefix)
				backing := prefix[:7]
				after := h.Sum32()
				h.Reset()
				empty := h.Sum32()
				fmt.Printf("case %d %d %d %08x %016x %x %x %d %d %08x %08x\n", length, off, step, before, trace, sum, backing, len(sum), cap(sum), after, empty)
			}
		}
	}
	input := payload(17, 22)
	var h xxh32.XXHZero
	first, e1 := h.Write(input[:1])
	second, e2 := h.Write(input[1:])
	fmt.Printf("partial_count %d %d %t %t %08x\n", first, second, e1 == nil, e2 == nil, h.Sum32())
}
