package bin32

type Row struct{ Weight float32 }

func Fill(xs []float32, x float64) (Row, float64, bool) {
	ys := make([]float32, 2)
	ys[0] = float32(x)
	ys[1] = float32(0x1.00000100000001p0)
	copy(xs, ys[:1])
	r := Row{Weight: xs[0]}
	return r, float64(ys[1]), r.Weight != r.Weight || r.Weight <= 0
}
func Alias(x, y float64) float64 {
	a := []float32{float32(x), float32(y), 0}
	b := a[1:]
	copy(b, a[:2])
	return float64(a[1])
}
