package lane

import (
	"bytes"
	"errors"
	wire "io"
)

var readErr = errors.New("EOF") // Equal text must not be mistaken for wire.EOF.
var writeErr = errors.New("write failure")

type reader struct {
	mode, calls, size, capacity int
}

func (r *reader) Read(p []byte) (int, error) {
	r.calls = r.calls + 1
	r.size = len(p)
	r.capacity = cap(p)
	if r.mode == 1 && r.calls == 1 {
		return 0, nil
	}
	if r.mode == 4 {
		return -1, readErr
	}
	if r.calls == 3 {
		return 0, wire.EOF
	}
	p[0] = byte(r.calls)
	p[1] = 23
	p[2] = 255
	if r.mode == 2 {
		return 3, wire.EOF
	}
	if r.mode == 3 {
		return 3, readErr
	}
	return 3, nil
}

type writer struct {
	mode, calls, checksum, count, capacity int
}

func (w *writer) Write(p []byte) (int, error) {
	w.calls = w.calls + 1
	w.count = len(p)
	w.capacity = cap(p)
	for _, b := range p {
		w.checksum = w.checksum + int(b)
	}
	if w.mode == 1 {
		return len(p) - 1, nil
	}
	if w.mode == 2 {
		return len(p) + 4, nil
	}
	if w.mode == 3 {
		return -2, writeErr
	}
	if w.mode == 4 && w.calls == 2 {
		return len(p), writeErr
	}
	if w.mode == 5 {
		return 1, wire.EOF // Writer EOF is never suppressed.
	}
	return len(p), nil
}

func code(err error) int {
	if err == nil {
		return 0
	}
	if err == wire.ErrShortWrite {
		return 1
	}
	if err == writeErr {
		return 2
	}
	if err == readErr {
		return 3
	}
	if err == wire.EOF {
		return 4
	}
	if err.Error() == "invalid write result" {
		return 5
	}
	return 100
}

// The short declaration and interface projections preserve live headers.
// A middle subslice makes length, capacity, and shared backing observable.
func Probe(readMode, writeMode, bufferMode int) (int64, int, int, int, int, int, int, int, int, int) {
	r := &reader{mode: readMode}
	w := &writer{mode: writeMode}
	parent := make([]byte, 11)
	parent[1] = 98
	parent[8] = 97
	p := parent[2:7:8]
	if bufferMode == 1 {
		p = nil
	}
	src := struct{ wire.Reader }{r}
	dst := struct{ wire.Writer }{w}
	n, err := wire.CopyBuffer(dst, src, p)
	status := code(err)
	return n, status, r.calls, r.size, r.capacity, w.calls, w.count, w.capacity, w.checksum, int(parent[1]) + int(parent[2])*10000 + int(parent[3])*100 + int(parent[8])
}

// Both dynamic endpoints really offer an optional method. The wrapper
// deliberately hides both from Go, not merely from our emitter.
type fastWriter struct{ count int }

func (w *fastWriter) ReadFrom(r wire.Reader) (int64, error) { return 9000, writeErr }
func (w *fastWriter) Write(p []byte) (int, error) {
	w.count = w.count + len(p)
	return len(p), nil
}

func MaskedFastPaths() (int64, int, int) {
	w := &fastWriter{}
	n, err := wire.CopyBuffer(struct{ wire.Writer }{w}, struct{ wire.Reader }{bytes.NewReader([]byte{1, 2, 3, 4, 5})}, make([]byte, 2))
	status := code(err)
	return n, status, w.count
}

func Direct(empty bool) (int64, int) {
	r := &reader{mode: 2}
	w := &writer{}
	var p []byte
	if empty {
		p = make([]byte, 0)
	}
	n, err := wire.CopyBuffer(w, r, p)
	return n, code(err)
}

// Proof through a selected local constructor body, not just the static
// interface type or spelling.
func fromLocal(mode int) wire.Reader { return &reader{mode: mode} }

func Constructed() (int64, int, int) {
	src := fromLocal(2)
	w := &writer{}
	n, err := wire.CopyBuffer(w, src, make([]byte, 11))
	status := code(err)
	return n, status, w.calls
}
