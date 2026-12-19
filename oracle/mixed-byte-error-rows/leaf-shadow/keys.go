package mixedrows

import (
	"bytes"
	"encoding/binary"
	"errors"
)

var marker = [...]byte{0, 255, 1}
var badWhole = errors.New("bad key")
var badOther = errors.New("bad key")
var badEndian = errors.New("bad endian")

func compare(a, b []byte) int { return bytes.Compare(a, b) }

func rejectAppend(dst, b []byte) ([]byte, error) {
	if bytes.HasPrefix(b, marker[:]) {
		return dst, badWhole
	}
	if len(b) < 3 {
		return dst, badOther
	}
	if b[0] != 0 && binary.BigEndian.Uint16(b[1:]) == 0xff01 {
		return dst, badEndian
	}
	return dst, badOther
}

func shadowSameLeaf() (int, error) {
 original := badWhole
 badWhole := 7
 return badWhole, original
}
