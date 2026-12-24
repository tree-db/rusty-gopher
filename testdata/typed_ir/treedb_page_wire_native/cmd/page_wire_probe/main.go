package main

import "treedb.dev/engine/page"

func unchanged(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if b[i] != s[i] {
			return false
		}
	}
	return true
}

func main() {
	hbuf := []byte(headerWire)
	h := page.DecodeHeader(hbuf)
	println("header", h.PageID, h.Checksum, h.Flags, h.Count, unchanged(hbuf, headerWire))

	vbuf := []byte(valueWire)
	v := page.DecodeValuePtr(vbuf)
	println("value", v.Offset, v.Length, v.FileID, unchanged(vbuf, valueWire))

	pbuf := []byte(packedWire)
	p := page.DecodePackedValuePtr(pbuf)
	println("packed", p.Offset, p.Length, p.FileID, unchanged(pbuf, packedWire))

	full := []byte(fullWire)
	fullHeader := page.DecodeHeader(full)
	fullOK := page.VerifyChecksumNonMutating(full)
	println("full", len(full), fullHeader.Checksum, fullOK, unchanged(full, fullWire))

	sub := []byte(subWire)
	subHeader := page.DecodeHeader(sub)
	subOK := page.VerifyChecksumNonMutating(sub)
	println("sub", len(sub), subHeader.Checksum, subOK, unchanged(sub, subWire))
}
