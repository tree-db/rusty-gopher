package bundle

import "errors"

type Detail struct {
	Cause error
	Value any
}
type Packet[T any] struct {
	Data T
	Info Detail
}

func Build[T any](data T, cause error, value any) (int, Packet[T]) {
	return 7, Packet[T]{Data: data, Info: Detail{Cause: cause, Value: value}}
}

func Relay[T any](p Packet[T]) (out Packet[T]) {
	out = p
	out.Info.Value = "altered"
	return
}

func Cause[T any](p Packet[T], keep bool) error {
	if keep {
		return p.Info.Cause
	}
	return errors.New("fallback")
}

func Value[T any](p Packet[T]) any {
	return p.Info.Value
}
