package main

import (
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
}
