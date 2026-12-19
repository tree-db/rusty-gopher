package forward

import ss "slices"

func Backing() int {
	xs := []int{4, 7, 11}
	alias := xs
	total := 0
	for i, v := range ss.All(xs) {
		if i == 0 {
			alias[1] = 91
			xs = []int{50}
			continue
		}
		if i == 2 {
			break
		}
		total = 10*v + i
	}
	return 10*total + len(xs)
}

func ValueBacking() int {
	xs := []int{4, 7}
	alias := xs
	total := 0
	for v := range ss.Values(xs) {
		if v == 4 {
			xs = []int{50}
			alias[1] = 91
			continue
		}
		total += v
	}
	return 10*total + len(xs)
}

func IndicesAndValues(xs []int) int {
	r := 0
	for i := range ss.All(xs) {
		r += 10 + i
	}
	for v := range ss.Values(xs) {
		if v == 0 {
			continue
		}
		r += 100 * v
	}
	return r
}

func source(c *int, xs []int) []int {
	*c += 1
	return xs
}

func CountCalls(xs []int) int {
	n := 0
	for range ss.Values(source(&n, xs)) {
		break
	}
	return n
}

func Bytes(xs []string) string {
	for v := range (ss.Values[[]string, string])(xs) {
		if v != "" {
			return v
		}
	}
	return ""
}
