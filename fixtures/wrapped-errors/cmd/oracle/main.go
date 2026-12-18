package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	p "example.org/wrapped-errors"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		msg, err := hex.DecodeString(strings.TrimPrefix(s.Text(), ":"))
		if err != nil {
			panic(err)
		}
		body := string(msg)
		leaf := p.Leaf(body)
		form := p.Wrap("raw", leaf)
		twin := p.Wrap("raw", leaf)
		outer := p.Wrap("outer", form)
		nilWrap := p.Wrap("nil", nil)
		tagWrap := p.Wrap("tag", p.Tag(-72))
		trace := []byte{0}
		traced := p.Trace(leaf, trace)
		fmt.Printf("%x %x %x %x %t %t %t %t %t %t %t %t %t %t %t %d\n",
			p.Text(form), p.Text(nilWrap), p.Text(tagWrap), p.Text(traced),
			p.Same(form, form), p.Same(form, twin), p.Same(form, leaf), p.Is(outer, form), p.Is(outer, leaf),
			p.Is(outer, p.Plain(body)), p.Same(p.Unwrap(outer), form),
			p.Is(nilWrap, nil), p.Same(p.Unwrap(nilWrap), nil), p.Is(tagWrap, p.Tag(-72)), p.Is(tagWrap, p.Tag(-73)), trace[0])
	}
	if err := s.Err(); err != nil {
		panic(err)
	}
	mid := p.Deep(p.Root, 25000)
	outer := p.Deep(mid, 25000)
	fmt.Println(p.Is(outer, p.Root), p.Is(outer, mid), p.Is(mid, p.Root), p.IsEOF(p.WrappedEOF()), p.IsEOF(p.Unwrap(p.WrappedEOF())))
}
