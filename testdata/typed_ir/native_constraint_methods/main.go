package main

import (
	"errors"
	"strconv"
	"strings"
)

type readerHolder struct{ *strings.Reader }

type readMethod interface {
	Read([]byte) (int, error)
}

func readNow[T readMethod](r T, buf []byte) (int, error) {
	return r.Read(buf)
}

func bindRead[T readMethod](r T) func([]byte) (int, error) {
	return r.Read
}

func remaining[T interface{ Len() int }](r T) int {
	return r.Len()
}

type numberHolder struct{ *strconv.NumError }

func textNow[T interface{ Error() string }](v T) string {
	return v.Error()
}

func bindText[T interface{ Error() string }](v T) func() string {
	return v.Error
}

func causeNow[T interface{ Unwrap() error }](v T) error {
	return v.Unwrap()
}

func bindCause[T interface{ Unwrap() error }](v T) func() error {
	return v.Unwrap
}

func main() {
	r := &readerHolder{Reader: strings.NewReader("abc")}
	read := bindRead(r)
	r.Reader = strings.NewReader("wxyz")
	buf := make([]byte, 2)
	n, err := read(buf)
	println(n, err == nil, buf[0], buf[1], remaining(r))
	n, err = readNow(r, buf)
	println(n, err == nil, buf[0], buf[1], remaining(r))

	first := errors.New("first")
	second := errors.New("second")
	value := &numberHolder{NumError: &strconv.NumError{Func: "Observe", Num: "oak", Err: first}}
	text := bindText(value)
	cause := bindCause(value)
	value.NumError = &strconv.NumError{Func: "Again", Num: "elm", Err: second}
	println(text(), cause() == second)
	value.NumError.Num = "pine"
	println(textNow(value), causeNow(value) == second)
}
