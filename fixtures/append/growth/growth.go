package growth

func Fixed(s []int, x int) []int { return append(s, x) }
func Join(s, t []int) []int      { return append(s, t...) }
func IntCap(n int) int           { return cap(append(make([]int, n, n), 1)) }
func StringCap(n int) int        { return cap(append(make([]string, n, n), "a")) }
func BoolCap(n int) int          { return cap(append(make([]bool, n, n), true)) }
func UintCap(n int) int          { return cap(append(make([]uint16, n, n), 1)) }

func BytesSpread(n int) int  { var z []uint8; return cap(append(z, make([]uint8, n)...)) }
func StringSpread(n int) int { var z []string; return cap(append(z, make([]string, n)...)) }
