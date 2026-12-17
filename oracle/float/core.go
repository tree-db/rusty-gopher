package probe

import "math"

func MulAdd(x, y, z float64) float64 { return x*y + z }
func Mul(x, y float64) float64       { return x * y }
func Div(x, y float64) float64       { return x / y }
func Neg(x float64) float64          { return -x }
func Floor(x float64) float64        { return math.Floor(x) }
func Cmp(x, y float64) bool          { return (x != y) && !(x < y || x >= y) }
func Constants() (float64, float64, float64, float64, float64, float64) {
	return 9007199254740993, 9007199254740995, -0.0, -1e-400, -0x1p-1074, 1e66
}
