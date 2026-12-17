package stock

import "errors"

func (b bin) Reserve(n int64) (bin, error) {
	if n > b.remaining {
		return b.take(b.remaining), errors.New("partial")
	}
	return b.take(n), nil
}
