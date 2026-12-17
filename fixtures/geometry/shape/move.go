package shape

import "fmt"

func (p Point) Shift(x, y int64) Point {
	fmt.Println("method")
	p.X += x
	p.Y += y
	return p
}
func (r Rect) Shift(x int64) Rect {
	r.Origin.X += x
	return r
}
func (Point) Token() int64  { return 7 }
func (_ Point) Code() int64 { return 8 }
func (p Point) init() int64 { return p.X }
