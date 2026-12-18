package probe

import "bytes"

func Find(d []byte, value byte) int  { return bytes.IndexByte(d, value) }
func change(s []byte, b byte) byte   { s[0] = b; return b }
func Effect(d, u []byte, b byte) int { return bytes.IndexByte(d, change(u, b)) }
