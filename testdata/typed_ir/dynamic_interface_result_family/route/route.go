package route

import "errors"

type Source interface {
	Report(bool, error) error
}

type First[T any] struct{ Value T }
type Second[T any] struct{ Value T }

func (f First[T]) Report(keep bool, cause error) error {
	if keep {
		return cause
	}
	return errors.New("first")
}

func (s *Second[T]) Report(keep bool, cause error) error {
	if keep {
		return cause
	}
	return errors.New("second")
}

func choose(which bool) Source {
	if which {
		return First[int]{Value: 3}
	}
	return &Second[string]{Value: "sample"}
}

func Result(which bool, keep bool, cause error) error {
	return choose(which).Report(keep, cause)
}
