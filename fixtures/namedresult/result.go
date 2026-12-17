package namedresult

import (
	"errors"
	"math"
)

const Maximum = math.MaxUint16

func bounds(n int) (lo int, hi int, err error) {
	if n < 0 {
		err = errors.New("negative")
		return
	}
	if n > Maximum {
		return 0, Maximum, errors.New("large")
	}
	hi = n
	lo = hi - 1
	return
}

func blanks() (_ [3]byte, ok bool) { ok = true; return }
func scalar() (s []byte)           { return }
func shadow(n int) (value int) {
	value = n
	if n < 0 {
		value := 7
		return value
	}
	return
}
