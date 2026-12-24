// Native-only fixture producer. Never a root of the translated reader.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"os"

	"treedb.dev/engine/page"
)

func require(ok bool, reason string) {
	if !ok {
		fmt.Fprintln(os.Stderr, "page-wire fixture producer:", reason)
		os.Exit(1)
	}
}

func sealChecksum(b []byte) uint32 {
	require(len(b) >= 16, "checksum record length")
	binary.LittleEndian.PutUint32(b[8:12], 0xDEADBEEF)

	reference := append([]byte(nil), b...)
	clear(reference[8:12])
	want := crc32.ChecksumIEEE(reference)
	got := page.UpdateChecksum(b)
	require(got == want && got != 0, "checksum reference disagreement or zero checksum")
	require(binary.LittleEndian.Uint32(b[8:12]) == got, "stored checksum disagreement")
	for i := range b {
		if i >= 8 && i < 12 {
			continue
		}
		require(b[i] == reference[i], "unexpected checksum producer mutation")
	}
	return got
}

func writeRecord(out *bytes.Buffer, name string, b []byte) {
	fmt.Fprintf(out, "%s %d %s\n", name, len(b), hex.EncodeToString(b))
}

func main() {
	require(page.PageSize == 4096, "page size")
	require(page.PageHeaderSize == 16 && page.ValuePtrSize == 16 && page.PackedValuePtrSize == 12, "wire sizes")
	require(uint16(page.PageTypeLeaf) == 4, "leaf flag")

	header := make([]byte, page.PageHeaderSize)
	h := page.PageHeader{PageID: 123456789, Checksum: 0xDEADBEEF, Flags: uint16(page.PageTypeLeaf), Count: 42}
	h.Encode(header)
	require(binary.LittleEndian.Uint64(header[0:8]) == 123456789 &&
		binary.LittleEndian.Uint32(header[8:12]) == 0xDEADBEEF &&
		binary.LittleEndian.Uint16(header[12:14]) == 4 &&
		binary.LittleEndian.Uint16(header[14:16]) == 42, "header wire fields")

	value := make([]byte, page.ValuePtrSize)
	v := page.ValuePtr{Offset: 9876543210, Length: 1024, FileID: 5}
	v.Encode(value)
	require(binary.LittleEndian.Uint64(value[0:8]) == 9876543210 &&
		binary.LittleEndian.Uint32(value[8:12]) == 1024 &&
		binary.LittleEndian.Uint32(value[12:16]) == 5, "value pointer wire fields")

	packed := make([]byte, page.PackedValuePtrSize)
	page.EncodePackedValuePtr(packed, page.ValuePtr{Offset: 123456789, Length: 1024, FileID: 5})
	require(binary.LittleEndian.Uint32(packed[0:4]) == 123456789 &&
		binary.LittleEndian.Uint32(packed[4:8]) == 1024 &&
		binary.LittleEndian.Uint32(packed[8:12]) == 5, "packed pointer wire fields")

	full := make([]byte, page.PageSize)
	for i := range full {
		full[i] = byte((i * 17) & 0xff)
	}
	fullCRC := sealChecksum(full)

	const prefix, gap, suffix = 96, 512, 120
	sub := make([]byte, prefix+gap+suffix)
	for i := 0; i < prefix; i++ {
		sub[i] = byte((i*37 + 1) & 0xff)
	}
	for i := prefix + gap; i < len(sub); i++ {
		sub[i] = byte((i*53 + 3) & 0xff)
	}
	subCRC := sealChecksum(sub)

	var out bytes.Buffer
	out.WriteString("page-wire-v1\n")
	writeRecord(&out, "headerWire", header)
	writeRecord(&out, "valueWire", value)
	writeRecord(&out, "packedWire", packed)
	writeRecord(&out, "fullWire", full)
	writeRecord(&out, "subWire", sub)
	fmt.Fprintf(&out, "crc %d %d\n", fullCRC, subCRC)
	n, err := os.Stdout.Write(out.Bytes())
	require(err == nil && n == out.Len(), "incomplete producer output")
}
