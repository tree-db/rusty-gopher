package grid

func Walk(steps int64, up bool) string {
	r := label(up)
	for i := int64(0); i < steps; i++ {
		r = r + "."
	}
	return r
}
func Pass(n int64) bool { return n == 0 || 9/n > 2 }
func SumSkip() int64 {
	var total int64
	for i := int64(0); i < 4; i++ {
		if i == 1 {
			continue
		}
		total += i
	}
	return total
}
