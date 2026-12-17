package main

import (
	geo "example.com/geometry/shape"
	"fmt"
)

func receiver() geo.Point  { fmt.Println("receiver"); return geo.Point{X: 3, Y: 4} }
func args() (int64, int64) { fmt.Println("arguments"); return 5, 6 }
func main() {
	q := receiver().Shift(args())
	r := geo.Rect{Origin: q}.Shift(2)
	fmt.Println(q.X, q.Y, r.Origin.X, geo.Shift(4), r.Origin.Token(), r.Origin.Code())
}
