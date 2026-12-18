package fakemath

func IsNaN(f float64) bool        { return f == 0 }
func IsInf(f float64, s int) bool { return s == 5 && f == 0 }
