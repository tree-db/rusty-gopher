package counter

var value = 4

func init() {
	value += 2
}

func Value() int { return value }

func Advance() int {
	value++
	return value
}
