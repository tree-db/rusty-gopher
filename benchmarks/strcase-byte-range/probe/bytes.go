package rangebytes

// In the first iteration s is rebound. Later iterands must still come
// from the originally captured value, including malformed UTF-8 and NUL.
func Rebound(s string) int {
	total := 0
	for i, b := range []byte(s) {
		if i == 0 {
			s = "x"
		}
		total += int(b) + i
	}
	return total + len(s)
}

func Positions(s string) int {
	total := 0
	for i := range []byte(s) {
		total += i
	}
	return total
}

func Assigned(s string) int {
	i := 71
	var b byte = 13
loop:
	for i, b = range []byte(s) {
		if i == 1 {
			continue loop
		}
		if b == 0 {
			break loop
		}
	}
	return 1000*i + int(b)
}

func owned(s string) string { return s + "Z" }

func Fallback(s string) int {
	total := 0
	for _, b := range []byte(owned(s)) {
		total += int(b)
	}
	return total
}
