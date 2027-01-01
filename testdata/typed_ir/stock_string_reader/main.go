package main

import (
	"errors"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("A\x00\xffz")
	var input io.Reader = r
	read := r.Read
	dst := []byte{99, 0, 0, 88, 77}
	n, err := input.Read(dst[1:3])
	println(n, err == nil, dst[0], dst[1], dst[2], dst[3], dst[4], r.Len(), r.Size())
	n, err = read(nil)
	println(n, err == nil, r.Len())

	valueCopy := *r
	n, err = read(dst[2:4])
	println(n, err == nil, dst[2], dst[3], r.Len(), valueCopy.Len(), valueCopy.Size())
	n, err = input.Read(dst)
	println(n, err == io.EOF, r.Len(), dst[0], dst[4])

	r.Reset("λ")
	n, err = input.Read(dst[3:4])
	println(n, err == nil, dst[3], r.Len(), r.Size())
	n, err = valueCopy.Read(dst[:1])
	println(n, err == nil, dst[0], valueCopy.Len(), r.Len())
	n, err = read(dst[1:2])
	println(n, err == nil, dst[1], r.Len())
	n, err = input.Read(nil)
	println(n, err == io.EOF)

	var empty strings.Reader
	n, err = empty.Read(dst)
	println(empty.Len(), empty.Size(), n, err == io.EOF)
	empty.Reset("q")
	n, err = empty.Read(dst[:1])
	println(n, err == nil, dst[0], empty.Len(), empty.Size())
	readerAtProbe()
}

type userPositionalReader struct{}
func (r *userPositionalReader) ReadAt(dst []byte, off int64) (int,error) {
	if len(dst) != 0 { dst[0] = 211 }
	return 0, errors.New("strings.Reader.ReadAt: negative offset")
}

func readerAtProbe() {
	r := strings.NewReader("\x00\xff\xc3\xa9\x7f")
	alias := r
	var at io.ReaderAt = r
	bound := r.ReadAt
	dst := []byte{99, 7, 7, 7, 88}
	n, err := r.Read(dst[1:2])
	println("at-cursor-before", n, err == nil, dst[1], r.Len(), r.Size())
	n, err = r.ReadAt(dst[1:4], 0)
	println("at-full", n, err == nil, dst[0], dst[1], dst[2], dst[3], dst[4], r.Len())
	n, err = at.ReadAt(dst[1:4], 4)
	println("at-partial", n, err == io.EOF, dst[0], dst[1], dst[2], dst[3], dst[4], r.Len())
	n, err = bound(dst[3:4], 4)
	println("at-last", n, err == nil, dst[3], r.Len())
	n, err = at.ReadAt(dst[1:2], 5)
	println("at-end", n, err == io.EOF, dst[1], r.Len())
	n, err = r.ReadAt(nil, 5)
	println("at-end-nil", n, err == io.EOF)
	n, err = r.ReadAt(dst[1:1], 5)
	println("at-end-empty", n, err == io.EOF)
	n, err = bound(nil, 9223372036854775807)
	println("at-max", n, err == io.EOF)
	n, err = r.ReadAt(nil, 1)
	println("at-in-nil", n, err == nil, r.Len())
	n, err = at.ReadAt(dst[2:2], 1)
	println("at-in-empty", n, err == nil, r.Len())
	n, firstErr := r.ReadAt(dst[1:4], -1)
	println("at-neg", n, firstErr == nil, firstErr == io.EOF, dst[1], dst[2], dst[3], r.Len())
	n, secondErr := bound(dst[1:4], -9223372036854775808)
	println("at-neg-fresh", n, secondErr == firstErr, secondErr == errors.New("strings.Reader.ReadAt: negative offset"), secondErr.Error() == firstErr.Error(), r.Len())
	var nilReader *strings.Reader
	n, err = nilReader.ReadAt(nil, -1)
	println("at-nil-negative", n, err == nil, err == firstErr, err.Error() == firstErr.Error())
	nilBound := nilReader.ReadAt
	n, err = nilBound(dst[1:2], -1)
	println("at-nil-bound-negative", n, err == nil, err == firstErr, dst[1])
	n, err = alias.Read(dst[1:2])
	println("at-cursor-after", n, err == nil, dst[1], alias.Len(), alias.Size())
	r = strings.NewReader("Q")
	n, err = bound(dst[2:3], 2)
	println("at-saved-pointer", n, err == nil, dst[2], alias.Len(), r.Len())
	n, err = at.ReadAt(dst[3:4], 3)
	println("at-boxed-pointer", n, err == nil, dst[3], alias.Len(), r.Len())
	var local io.ReaderAt = &userPositionalReader{}
	n, err = local.ReadAt(dst[2:3], 2)
	println("at-local", n, err == nil, err == io.EOF, err == firstErr, err.Error() == firstErr.Error(), dst[0], dst[2], dst[4])
}
