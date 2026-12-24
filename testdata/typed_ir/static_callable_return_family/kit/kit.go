package kit

import "errors"

type Marker[T any] struct {
	Value T
}

func (m Marker[T]) Choose(keep bool, input any) any {
	if keep {
		return input
	}
	return "alternate"
}

func (m *Marker[T]) Message(keep bool, input error) error {
	if keep {
		return input
	}
	return errors.New("other")
}
