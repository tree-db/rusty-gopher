package main

import (
	"bufio"
	"go/version"
	"io"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	read := func() (string, bool) {
		var n [2]byte
		if _, e := io.ReadFull(in, n[:]); e != nil {
			if e == io.EOF {
				return "", false
			}
			panic(e)
		}
		b := make([]byte, int(n[0])|int(n[1])<<8)
		if _, e := io.ReadFull(in, b); e != nil {
			panic(e)
		}
		return string(b), true
	}
	write := func(s string) {
		out.WriteByte(byte(len(s)))
		out.WriteByte(byte(len(s) >> 8))
		out.WriteString(s)
	}
	for {
		a, ok := read()
		if !ok {
			break
		}
		b, ok := read()
		if !ok {
			panic("missing right operand")
		}
		sep, ok := read()
		if !ok {
			panic("missing separator")
		}
		left, right, found := strings.Cut(a, sep)
		flags := byte(version.Compare(a, b) + 1)
		if version.IsValid(a) {
			flags |= 4
		}
		if found {
			flags |= 8
		}
		if strings.HasPrefix(b, sep) {
			flags |= 16
		}
		out.WriteByte(flags)
		write(version.Lang(a))
		write(left)
		write(right)
	}
	if e := out.Flush(); e != nil {
		panic(e)
	}
}
