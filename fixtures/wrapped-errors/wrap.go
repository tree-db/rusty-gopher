package wrapped

import (
	e "errors"
	f "fmt"
	"io"
	"strconv"
)

var Root = e.New("sentinel")

type Offset int64

func (n Offset) Error() string { return "offset=" + strconv.FormatInt(int64(n), 10) }

func Tag(n int64) error                { return error(Offset(n)) }
func Leaf(s string) error              { return e.New(s) }
func Plain(s string) error             { return f.Errorf("%s", s) }
func Wrap(s string, cause error) error { return (f.Errorf)("%s [%w] %%", s, cause) }
func Text(v error) string              { return v.Error() }
func Same(l, r error) bool             { return l == r }
func Is(l, r error) bool               { return (e.Is)(l, r) }
func Unwrap(v error) error             { return (e.Unwrap)(v) }
func WrappedEOF() error                { return f.Errorf("io: %w", io.EOF) }
func IsEOF(v error) bool               { return e.Is(v, io.EOF) }

func prefix(trace []byte) string {
	trace[0] = trace[0]*10 + 1
	return "args"
}
func captured(v error, trace []byte) error {
	trace[0] = trace[0]*10 + 2
	return v
}
func last(trace []byte) int {
	trace[0] = trace[0]*10 + 3
	return 37
}
func Trace(v error, trace []byte) error {
	return f.Errorf("%s:%w:%d", prefix(trace), captured(v, trace), last(trace))
}

func Deep(v error, n int) error {
	for i := 0; i < n; i++ {
		v = f.Errorf("%w", v)
	}
	return v
}
