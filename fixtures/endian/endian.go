package endian

import bin "encoding/binary"

func PutBE16(b []byte, v uint16) { bin.BigEndian.PutUint16(b[1:], v) }
func ReadBE16(b []byte) uint16   { return bin.BigEndian.Uint16(b[1:]) }
func PutBE32(b []byte, v uint32) { bin.BigEndian.PutUint32(b[1:], v) }
func ReadBE32(b []byte) uint32   { return bin.BigEndian.Uint32(b[1:]) }
func PutBE64(b []byte, v uint64) { bin.BigEndian.PutUint64(b[1:], v) }
func ReadBE64(b []byte) uint64   { return bin.BigEndian.Uint64(b[1:]) }
func PutLE16(b []byte, v uint16) { bin.LittleEndian.PutUint16(b[1:], v) }
func ReadLE16(b []byte) uint16   { return bin.LittleEndian.Uint16(b[1:]) }
func PutLE32(b []byte, v uint32) { bin.LittleEndian.PutUint32(b[1:], v) }
func ReadLE32(b []byte) uint32   { return bin.LittleEndian.Uint32(b[1:]) }
func PutLE64(b []byte, v uint64) { bin.LittleEndian.PutUint64(b[1:], v) }
func ReadLE64(b []byte) uint64   { return bin.LittleEndian.Uint64(b[1:]) }
