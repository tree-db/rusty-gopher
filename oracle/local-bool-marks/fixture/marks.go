package marks

func Walk(s string, write, read int, stop bool) bool {
	m := make([]bool, len(s))
	if stop {
		return false
	}
	m[write] = true
	if m[read] && !stop {
		return true
	}
	return false
}

func Alias(s string, i int) bool {
	m := make([]bool, len(s))
	alias := m
	alias[i] = true
	if m[i] {
		return true
	}
	return false
}
