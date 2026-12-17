package window

func Put(s []int64, i int64, value int64) []int64 { s[i] = value; return s[:1] }
func Shift(s []int64) int                         { return copy(s[1:], s[:len(s)-1]) }
