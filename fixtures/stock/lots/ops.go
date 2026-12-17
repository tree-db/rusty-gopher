package lots

func Positional(count, rate int64, ready bool) Lot { return Lot{count, rate, ready} }
func Shift(v Lot, d int64) Lot                     { v.Count += d; v.Ready = !v.Ready; return v }
