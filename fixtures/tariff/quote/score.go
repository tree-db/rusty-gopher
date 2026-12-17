package quote

import units "example.net/holdout/cap"

func Score(x int64, rush bool) int64 {
	var subtotal int64
	for i := int64(0); i < x; i++ {
		if i%2 == 0 {
			subtotal += step(i)
		} else {
			subtotal--
		}
	}
	if rush && x >= 3 {
		subtotal += extra
	}
	return units.Limit(subtotal)
}
