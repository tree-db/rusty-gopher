package randprobe

import "math/rand"

func Draw(seed int64, n int, count int) (int, uint32) {
	r := rand.New(rand.NewSource(seed))
	var last int
	for i := 0; i < count; i++ {
		last = r.Intn(n)
		_ = r.Uint32()
	}
	return last, r.Uint32()
}

func Nested(seed int64, n int) (int, uint32) {
	r := rand.New(rand.NewSource(seed))
	first := r.Intn(r.Intn(n) + 1)
	return first, r.Uint32()
}

func Invalid(seed int64, n int) int {
	r := rand.New(rand.NewSource(seed))
	return r.Intn(n)
}
