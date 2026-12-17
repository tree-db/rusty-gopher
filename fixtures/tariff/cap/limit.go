package cap

func Limit(x int64) int64 {
	if x < 0 {
		return 0
	}
	if x > 9 {
		return 9
	}
	return x
}
