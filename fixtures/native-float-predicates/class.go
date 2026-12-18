package predicates

import (
	m "math"

	"example.org/float-predicates/fakemath"
)

func Classify(f float64, sign int) (bool, bool) { return (m.IsNaN)(f), m.IsInf(f, sign) }

func value(f float64, trace []byte) float64 {
	trace[0] = 10*trace[0] + 1
	return f
}

func direction(sign int, trace []byte) int {
	trace[0] = 10*trace[0] + 2
	return sign
}

func Observe(f float64, sign int) (bool, bool, byte, byte) {
	trace := []byte{0}
	inf := m.IsInf(value(f, trace), direction(sign, trace))
	before := trace[0]
	nan := m.IsNaN(value(f, trace))
	return inf, nan, before, trace[0]
}

func Fake(f float64, sign int) (bool, bool) { return fakemath.IsNaN(f), fakemath.IsInf(f, sign) }

func ExplicitCapacity(s string) bool {
	b := make([]byte, len(s))
	copy(b, []byte(s))
	return m.IsInf(m.Inf(-1), cap(b))
}
