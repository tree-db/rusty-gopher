package bytealgorder

import ba "internal/bytealg"

func mark(v []int) int       { v[0] = 9; return 4 }
func dead(a, b []byte) bool  { return false && ba.IndexRabinKarp[[]byte](a, b) >= 0 }
func Run(d int, v []int) int { return 10/d + mark(v) }
