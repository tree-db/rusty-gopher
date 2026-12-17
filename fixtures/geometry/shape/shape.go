package shape

type Point struct{ X, Y int64 }
type Rect struct{ Origin Point }

func Shift(x int64) int64 { return x + 1 }
