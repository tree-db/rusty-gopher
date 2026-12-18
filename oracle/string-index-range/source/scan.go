package indexrange

// Go evaluates the range expression once and keeps traversing the initial
// string even if that local string is subsequently reassigned.
func Reassign(s, replacement string) int {
	x := 0
	for i := range s {
		if i == 0 {
			s = replacement
		}
		if i < len(s) {
			x = x*33 + i + int(s[i])
		}
	}
	return x
}

func Keyassign(s string) int {
	x, i := 7, 9
	for i, _ = range s {
		x = x*33 + i + int(s[i])
	}
	return x + i
}
func addr(i int) int { return i }
func Computed(s string) int {
	x := 11
	for i := range s {
		x = x*31 + int(s[addr(i)])
	}
	return x
}
func Values(s string) int {
	x := 13
	for i, r := range s {
		x = x*17 + int(r) + i
	}
	return x
}

// Both reassigning the key and shortening the original string must still
// trap at the read, never on evaluation of the initial range expression.
func Unchecked(s, replacement string, negative bool) byte {
	for i := range s {
		s = replacement
		if negative { i = -1 }
		return s[i]
	}
	return 0
}
