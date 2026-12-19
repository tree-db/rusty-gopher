package bytewindow

// The mask can be longer or shorter than either input intentionally.
func Find(a, b, mask string, at, low, high, skip int) int {
	used := make([]bool, len(mask))
	if skip >= 0 {
		used[skip] = true
	}
	found := -1
	for j := low; j <= high; j++ {
		if used[j] {
			continue
		}
		if a[at] == b[j] {
			found = j
			break
		}
	}
	return found
}

// This slice is aliased, so it cannot use the private mark representation.
func Shared(a, b string, at, low, high, skip int) int {
	used := make([]bool, len(b))
	alias := used
	if skip >= 0 {
		alias[skip] = true
	}
	found := -1
	for j := low; j <= high; j++ {
		if used[j] {
			continue
		}
		if a[at] == b[j] {
			found = j
			break
		}
	}
	return found
}
