package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "encoding/hex"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "strconv"
    "testing"
)

// Unchanged selected declaration bodies from tree-db/treedb
// 2981ed978647a4c197912596e2581eec663cd9fd, tree
// 71db458e2a0bdf346cfcc62423a7fa4d40a7d608. This is the complete
// public GetLeafKeyFlagsView dispatch and its selected original
// dependencies, not a complete original package translation.
// The same exact synthetic main ran natively against the full original
// package on Go 1.26.3 linux/amd64; its stdout was empty, stderr matches
// the pinned 72-row oracle below. The combined page is the immutable
// existing native Builder output; the other five format pages are
// explicitly authored known wire inputs, and invalid-type is authored.
// Original source blobs: leaf.go 913593ff4c8dfe486f62f51879f3d9b9e090bce6,
// node.go 19d2e66ed14bf807759a152419c17c4abf7fd0e1,
// leaf_prefix_v2.go abc7889f68a1d073edb4bfc43b17b18d78ce607b,
// leaf_columnar.go a523f782f73e4715041910175b6692c73cfed0c6,
// leaf_valueptr.go 09fd79cb9e1024274d6fda560099116be2b3b90e.

const typedIRTreeDBKeyFlagsNodeAdditional = `
func getUint16(b []byte) uint16 {
	return uint16(b[0]) | uint16(b[1])<<8
}

func (n *Node) Type() page.PageType {
	return n.ptype
}

func (n *Node) leafPrefixCompressed() bool {
	if n.ptype != page.PageTypeLeaf {
		return false
	}
	return n.rawFlags()&leafPrefixCompressedFlag != 0
}

func (n *Node) leafPrefixV2() bool {
	if n.ptype != page.PageTypeLeaf {
		return false
	}
	return n.rawFlags()&leafPrefixV2Flag != 0
}

func (n *Node) leafColumnar() bool {
	if n.ptype != page.PageTypeLeaf {
		return false
	}
	return n.rawFlags()&leafColumnarFlag != 0
}

func (n *Node) leafColumnarV2() bool {
	if n.ptype != page.PageTypeLeaf {
		return false
	}
	return n.rawFlags()&leafColumnarV2Flag != 0
}

func (n *Node) leafPackedValuePtr() bool {
	if n.ptype != page.PageTypeLeaf {
		return false
	}
	return n.rawFlags()&leafPackedValuePtrFlag != 0
}

func (n *Node) getOffset(index uint16) (uint16, error) {
	if index >= n.count {
		return 0, errors.New("index out of bounds")
	}
	// For columnar v2 and combined columnar+prefix v2 leaves this directory stores
	// key offsets (not heap entry starts). For all other page layouts it stores
	// entry starts.
	// Directory starts at NodeHeaderSize
	// Offset is at NodeHeaderSize + index*2
	dirOffset := NodeHeaderSize + int(index)*DirectoryEntrySize
	return getUint16(n.data[dirOffset : dirOffset+2]), nil
}
`

const typedIRTreeDBKeyFlagsLeafAdditional = `
const (
	FlagInline    = 0x00
	FlagPointer   = 0x01
	FlagTombstone = 0x02
)

func decodeEntryRevision(data []byte, off int, enabled bool) (page.EntryRevision, error) {
	if !enabled {
		return page.LegacyEntryRevision, nil
	}
	if off < 0 || off+page.EntryRevisionSize > len(data) {
		return page.LegacyEntryRevision, ErrCorruptedNode
	}
	return page.EntryRevision(binary.LittleEndian.Uint64(data[off : off+page.EntryRevisionSize])), nil
}

func (n *Node) leafEntryLayoutAt(offset int) (leafEntryLayout, error) {
	if offset < NodeHeaderSize || offset >= len(n.data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}

	if n.leafPrefixCompressed() {
		if n.leafPrefixV2() {
			if n.leafColumnar() {
				// Combined columnar+prefix v2 does not store per-entry headers at
				// key offsets; key/value metadata is stored in top-level columns.
				return leafEntryLayout{}, ErrCorruptedNode
			}
			return parseLeafPrefixV2Layout(n.data, offset, n.leafEntryRevisions())
		}
		if n.leafColumnar() {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		if offset+9 > len(n.data) {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		prefixLen := int(getUint16(n.data[offset : offset+2]))
		suffixLen := int(getUint16(n.data[offset+2 : offset+4]))
		valLen := int(binary.LittleEndian.Uint32(n.data[offset+4 : offset+8]))
		flags := n.data[offset+8]
		keyStart := offset + 9
		if keyStart+suffixLen > len(n.data) {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		valSize := valLen
		if flags&FlagPointer != 0 {
			if n.leafPackedValuePtr() {
				valSize = page.PackedValuePtrSize
			} else {
				valSize = page.ValuePtrSize
			}
		} else if flags&FlagTombstone != 0 {
			valSize = 0
		}
		keyOff := 9
		revision, err := decodeEntryRevision(n.data, offset+keyOff+suffixLen+valSize, n.leafEntryRevisions())
		if err != nil {
			return leafEntryLayout{}, err
		}
		return leafEntryLayout{
			headerSize: 9,
			prefixLen:  prefixLen,
			suffixLen:  suffixLen,
			keyLen:     prefixLen + suffixLen,
			valLen:     valLen,
			flags:      flags,
			revision:   revision,
			keyOff:     keyOff,
			valOff:     keyOff + suffixLen,
		}, nil
	}

	if n.leafColumnar() {
		if n.leafColumnarV2() {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		valPtrSize := page.ValuePtrSize
		if n.leafPackedValuePtr() {
			valPtrSize = page.PackedValuePtrSize
		}
		return parseLeafColumnarLayout(n.data, offset, valPtrSize, n.leafEntryRevisions())
	}

	if offset+7 > len(n.data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}
	keyLen := int(getUint16(n.data[offset : offset+2]))
	valLen := int(binary.LittleEndian.Uint32(n.data[offset+2 : offset+6]))
	flags := n.data[offset+6]
	keyStart := offset + 7
	if keyStart+keyLen > len(n.data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}
	valSize := valLen
	if flags&FlagPointer != 0 {
		if n.leafPackedValuePtr() {
			valSize = page.PackedValuePtrSize
		} else {
			valSize = page.ValuePtrSize
		}
	} else if flags&FlagTombstone != 0 {
		valSize = 0
	}
	keyOff := 7
	revision, err := decodeEntryRevision(n.data, offset+keyOff+keyLen+valSize, n.leafEntryRevisions())
	if err != nil {
		return leafEntryLayout{}, err
	}
	return leafEntryLayout{
		headerSize: 7,
		suffixLen:  keyLen,
		keyLen:     keyLen,
		valLen:     valLen,
		flags:      flags,
		revision:   revision,
		keyOff:     keyOff,
		valOff:     keyOff + keyLen,
	}, nil
}

func (n *Node) leafEntryKeyAt(index uint16) (key []byte, layout leafEntryLayout, entryStart int, err error) {
	offset, err := n.getOffset(index)
	if err != nil {
		return nil, leafEntryLayout{}, 0, err
	}
	if int(offset) >= len(n.data) {
		return nil, leafEntryLayout{}, 0, ErrCorruptedNode
	}
	entryStart = int(offset)

	if n.leafColumnar() && !n.leafPrefixCompressed() {
		if n.leafColumnarV2() {
			k, err := n.leafColumnarKeyViewAtIndex(int(index))
			if err != nil {
				return nil, leafEntryLayout{}, 0, err
			}
			n.leafValid = false
			return k, leafEntryLayout{
				suffixLen: len(k),
				keyLen:    len(k),
			}, entryStart, nil
		}
		layout, err = n.leafEntryLayoutAt(entryStart)
		if err != nil {
			return nil, leafEntryLayout{}, 0, err
		}
		keyStart := entryStart + layout.keyOff
		keyEnd := keyStart + layout.keyLen
		if keyEnd > len(n.data) {
			return nil, leafEntryLayout{}, 0, ErrCorruptedNode
		}
		key = n.data[keyStart:keyEnd]
		n.leafValid = false
		return key, layout, entryStart, nil
	}

	if !n.leafPrefixCompressed() {
		layout, err = n.leafEntryLayoutAt(entryStart)
		if err != nil {
			return nil, leafEntryLayout{}, 0, err
		}
		keyStart := entryStart + layout.keyOff
		if keyStart+layout.keyLen > len(n.data) {
			return nil, leafEntryLayout{}, 0, ErrCorruptedNode
		}
		key = n.data[keyStart : keyStart+layout.keyLen]
		n.leafValid = false
		return key, layout, entryStart, nil
	}

	count := n.Count()
	if index >= count {
		return nil, leafEntryLayout{}, 0, ErrCorruptedNode
	}
	if n.leafValid && n.leafIndex+1 == index {
		layout, err = n.leafEntryLayoutAt(entryStart)
		if err != nil {
			return nil, leafEntryLayout{}, 0, err
		}
		if index%leafPrefixRestartInterval == 0 && layout.prefixLen != 0 {
			return nil, leafEntryLayout{}, 0, ErrCorruptedNode
		}
		keyStart := entryStart + layout.keyOff
		keyEnd := keyStart + layout.suffixLen
		if keyEnd > len(n.data) {
			return nil, leafEntryLayout{}, 0, ErrCorruptedNode
		}
		if layout.prefixLen == 0 {
			key = n.data[keyStart:keyEnd]
			n.leafKey = key
			n.leafLayout = layout
			n.leafEntry = entryStart
			n.leafIndex = index
			n.leafValid = true
			return key, layout, entryStart, nil
		}
		if layout.prefixLen > len(n.leafKey) {
			n.leafValid = false
		} else {
			keyLen := layout.prefixLen + layout.suffixLen
			key = n.ensureKeyScratch(keyLen)
			if len(key) != keyLen {
				return nil, leafEntryLayout{}, 0, ErrCorruptedNode
			}
			sameBacking := len(n.leafKey) > 0 && len(key) > 0 && &n.leafKey[0] == &key[0]
			if !sameBacking && layout.prefixLen > 0 {
				copy(key, n.leafKey[:layout.prefixLen])
			}
			copy(key[layout.prefixLen:], n.data[keyStart:keyEnd])
			n.leafKey = key
			n.leafLayout = layout
			n.leafEntry = entryStart
			n.leafIndex = index
			n.leafValid = true
			return key, layout, entryStart, nil
		}
	}
	restart := index - (index % leafPrefixRestartInterval)
	var prevKey []byte
	for i := restart; i <= index; i++ {
		off, err := n.getOffset(i)
		if err != nil {
			return nil, leafEntryLayout{}, 0, err
		}
		if int(off) >= len(n.data) {
			return nil, leafEntryLayout{}, 0, ErrCorruptedNode
		}
		ptr := int(off)
		layout, err = n.leafEntryLayoutAt(ptr)
		if err != nil {
			return nil, leafEntryLayout{}, 0, err
		}
		keyStart := ptr + layout.keyOff
		keyEnd := keyStart + layout.suffixLen
		if keyEnd > len(n.data) {
			return nil, leafEntryLayout{}, 0, ErrCorruptedNode
		}

		if i == restart {
			if layout.prefixLen != 0 {
				return nil, leafEntryLayout{}, 0, ErrCorruptedNode
			}
			key = n.data[keyStart:keyEnd]
		} else {
			if layout.prefixLen > len(prevKey) {
				return nil, leafEntryLayout{}, 0, ErrCorruptedNode
			}
			keyLen := layout.prefixLen + layout.suffixLen
			key = n.ensureKeyScratch(keyLen)
			if len(key) != keyLen {
				return nil, leafEntryLayout{}, 0, ErrCorruptedNode
			}
			sameBacking := len(prevKey) > 0 && len(key) > 0 && &prevKey[0] == &key[0]
			if !sameBacking && layout.prefixLen > 0 {
				copy(key, prevKey[:layout.prefixLen])
			}
			copy(key[layout.prefixLen:], n.data[keyStart:keyEnd])
		}

		prevKey = key
		if i == index {
			entryStart = ptr
			n.leafKey = key
			n.leafLayout = layout
			n.leafEntry = entryStart
			n.leafIndex = index
			n.leafValid = true
			return key, layout, entryStart, nil
		}
	}

	return nil, leafEntryLayout{}, 0, ErrCorruptedNode
}

func (n *Node) GetLeafKeyFlagsView(index uint16) (key []byte, flags byte, err error) {
	if n.Type() != page.PageTypeLeaf {
		return nil, 0, ErrInvalidType
	}
	if n.leafColumnar() && n.leafPrefixCompressed() && n.leafPrefixV2() {
		return n.getLeafKeyFlagsViewColumnarPrefixV2(index)
	}
	if !n.leafPrefixCompressed() && !n.leafColumnar() {
		offset, err := n.getOffset(index)
		if err != nil {
			return nil, 0, err
		}
		ptr := int(offset)
		if ptr < NodeHeaderSize || ptr+7 > len(n.data) {
			return nil, 0, ErrCorruptedNode
		}
		keyLen := int(getUint16(n.data[ptr : ptr+2]))
		flags = n.data[ptr+6]
		keyStart := ptr + 7
		keyEnd := keyStart + keyLen
		if keyEnd > len(n.data) {
			return nil, 0, ErrCorruptedNode
		}
		if n.leafEntryRevisions() {
			var valSize uint64
			if flags&FlagPointer != 0 {
				if n.leafPackedValuePtr() {
					valSize = uint64(page.PackedValuePtrSize)
				} else {
					valSize = uint64(page.ValuePtrSize)
				}
			} else if flags&FlagTombstone == 0 {
				valSize = uint64(binary.LittleEndian.Uint32(n.data[ptr+2 : ptr+6]))
			}
			rem := uint64(len(n.data) - keyEnd)
			if valSize > rem || rem-valSize < uint64(page.EntryRevisionSize) {
				return nil, 0, ErrCorruptedNode
			}
		}
		return n.data[keyStart:keyEnd], flags, nil
	}
	if n.leafColumnar() && n.leafColumnarV2() && !n.leafPrefixCompressed() {
		count := n.Count()
		if index >= count {
			return nil, 0, ErrCorruptedNode
		}
		key, err = n.leafColumnarKeyViewAtIndex(int(index))
		if err != nil {
			return nil, 0, err
		}
		flagsStart := NodeHeaderSize + int(count)*DirectoryEntrySize + int(count)*DirectoryEntrySize
		flagsOff := flagsStart + int(index)
		if flagsOff >= len(n.data) {
			return nil, 0, ErrCorruptedNode
		}
		return key, n.data[flagsOff], nil
	}

	key, layout, _, err := n.leafEntryKeyAt(index)
	if err != nil {
		return nil, 0, err
	}
	return key, layout.flags, nil
}

func (n *Node) leafColumnarV2MetaOffsets(count uint16) (keyDirStart, valDirStart, flagsStart, revisionsStart, headerEnd int) {
	c := int(count)
	keyDirStart = NodeHeaderSize
	valDirStart = keyDirStart + c*DirectoryEntrySize
	flagsStart = valDirStart + c*DirectoryEntrySize
	revisionsStart = flagsStart + c
	headerEnd = revisionsStart
	if n.leafEntryRevisions() {
		headerEnd += c * page.EntryRevisionSize
	}
	return keyDirStart, valDirStart, flagsStart, revisionsStart, headerEnd
}

func (n *Node) leafColumnarKeyViewAtIndex(idx int) ([]byte, error) {
	data := n.data
	if n.leafColumnarV2() {
		count := n.Count()
		if idx < 0 || idx >= int(count) {
			return nil, ErrCorruptedNode
		}
		keyDirStart, _, _, _, headerEnd := n.leafColumnarV2MetaOffsets(count)
		keyDirOff := NodeHeaderSize + idx*2
		nextDirOff := keyDirOff + 2
		if headerEnd > len(data) || nextDirOff > len(data) {
			return nil, ErrCorruptedNode
		}
		keyDirOff = keyDirStart + idx*DirectoryEntrySize
		nextDirOff = keyDirOff + DirectoryEntrySize

		keyStart := int(getUint16(data[keyDirOff : keyDirOff+2]))
		keyEnd := len(data)
		if idx+1 < int(count) {
			if nextDirOff+2 > len(data) {
				return nil, ErrCorruptedNode
			}
			keyEnd = int(getUint16(data[nextDirOff : nextDirOff+2]))
		}
		if keyStart < headerEnd || keyEnd < keyStart || keyEnd > len(data) {
			return nil, ErrCorruptedNode
		}
		return data[keyStart:keyEnd], nil
	}

	dirOff := NodeHeaderSize + idx*2
	if dirOff+2 > len(data) {
		return nil, ErrCorruptedNode
	}
	offset := getUint16(data[dirOff : dirOff+2])
	ptr := int(offset)
	if ptr < NodeHeaderSize || ptr+leafColumnarHeaderSize > len(data) {
		return nil, ErrCorruptedNode
	}

	keyLen := int(getUint16(data[ptr : ptr+2]))
	valLen := int(binary.LittleEndian.Uint32(data[ptr+2 : ptr+6]))
	flags := data[ptr+6]
	valSize := 0
	if flags&FlagPointer != 0 {
		if n.leafPackedValuePtr() {
			valSize = page.PackedValuePtrSize
		} else {
			valSize = page.ValuePtrSize
		}
	} else if flags&FlagTombstone == 0 {
		valSize = valLen
	}

	keyStart := ptr + leafColumnarHeaderSize + valSize
	if keyStart+keyLen > len(data) {
		return nil, ErrCorruptedNode
	}
	return data[keyStart : keyStart+keyLen], nil
}

func (n *Node) getLeafKeyFlagsViewColumnarPrefixV2(index uint16) (key []byte, flags byte, err error) {
	return n.leafColumnarPrefixV2FullKeyFlagsAt(index)
}
`

const typedIRTreeDBKeyFlagsPrefixV2Source = `package node

import (
	"encoding/binary"
	"math"
)

const (
	leafPrefixV2HeaderBaseSize = 3 // shared8 + suffix8 + flags
	leafPrefixV2HeaderExtSize  = 4 // shared16 + suffix16 (little endian)
)

func parseLeafPrefixV2Layout(data []byte, offset int, entryRevisions bool) (leafEntryLayout, error) {
	if offset+leafPrefixV2HeaderBaseSize > len(data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}
	shared8 := data[offset]
	suffix8 := data[offset+1]
	flags := data[offset+2]
	headerSize := leafPrefixV2HeaderBaseSize

	prefixLen := 0
	suffixLen := 0
	if shared8 == 0xFF || suffix8 == 0xFF {
		if shared8 != 0xFF || suffix8 != 0xFF {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		if offset+leafPrefixV2HeaderBaseSize+leafPrefixV2HeaderExtSize > len(data) {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		prefixLen = int(getUint16(data[offset+3 : offset+5]))
		suffixLen = int(getUint16(data[offset+5 : offset+7]))
		headerSize += leafPrefixV2HeaderExtSize
	} else {
		prefixLen = int(shared8)
		suffixLen = int(suffix8)
	}
	if prefixLen < 0 || suffixLen < 0 {
		return leafEntryLayout{}, ErrCorruptedNode
	}
	if prefixLen > math.MaxInt-suffixLen {
		return leafEntryLayout{}, ErrCorruptedNode
	}

	valLen := 0
	if flags&FlagPointer == 0 && flags&FlagTombstone == 0 {
		v, n := binary.Uvarint(data[offset+headerSize:])
		if n <= 0 {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		if v > uint64(math.MaxInt) {
			return leafEntryLayout{}, ErrCorruptedNode
		}
		valLen = int(v)
		headerSize += n
	}

	keyStart := offset + headerSize
	if keyStart+suffixLen > len(data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}

	valSize := valLen
	if flags&FlagPointer != 0 {
		valSize = leafValuePtrSizeFromData(data)
	}
	valStart := offset + headerSize + suffixLen
	if valStart+valSize > len(data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}
	revision, err := decodeEntryRevision(data, valStart+valSize, entryRevisions)
	if err != nil {
		return leafEntryLayout{}, err
	}

	return leafEntryLayout{
		headerSize: headerSize,
		prefixLen:  prefixLen,
		suffixLen:  suffixLen,
		keyLen:     prefixLen + suffixLen,
		valLen:     valLen,
		flags:      flags,
		revision:   revision,
		keyOff:     headerSize,
		valOff:     headerSize + suffixLen,
	}, nil
}
`

const typedIRTreeDBKeyFlagsColumnarSource = `package node

import "encoding/binary"

const leafColumnarHeaderSize = 7

func parseLeafColumnarLayout(data []byte, offset int, valPtrSize int, entryRevisions bool) (leafEntryLayout, error) {
	if offset+leafColumnarHeaderSize > len(data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}

	keyLen := int(getUint16(data[offset : offset+2]))
	valLen := int(binary.LittleEndian.Uint32(data[offset+2 : offset+6]))
	flags := data[offset+6]

	valSize := 0
	if flags&FlagPointer != 0 {
		valSize = valPtrSize
	} else if flags&FlagTombstone == 0 {
		valSize = valLen
	}
	valOff := leafColumnarHeaderSize
	keyOff := valOff + valSize

	keyStart := offset + keyOff
	if keyStart+keyLen > len(data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}

	valStart := offset + valOff
	if valStart+valSize > len(data) {
		return leafEntryLayout{}, ErrCorruptedNode
	}
	revision, err := decodeEntryRevision(data, keyStart+keyLen, entryRevisions)
	if err != nil {
		return leafEntryLayout{}, err
	}

	return leafEntryLayout{
		headerSize: leafColumnarHeaderSize,
		suffixLen:  keyLen,
		keyLen:     keyLen,
		valLen:     valLen,
		flags:      flags,
		revision:   revision,
		keyOff:     keyOff,
		valOff:     valOff,
	}, nil
}
`

const typedIRTreeDBKeyFlagsValuePtrSizeSource = `package node

import "treedb.dev/engine/page"

func leafValuePtrSizeFromData(data []byte) int {
	if len(data) < NodeHeaderSize {
		return page.ValuePtrSize
	}
	flags := getUint16(data[12:14])
	if flags&leafPackedValuePtrFlag != 0 {
		return page.PackedValuePtrSize
	}
	return page.ValuePtrSize
}
`

const typedIRTreeDBKeyFlagsMain = `package main
import "treedb.dev/internal/node"
func combined(){
 data:=[]byte("\x88\x03\x00\x00\x00\x00\x00\x00\x5b\x01\x22\x85\x04\xe0\x12\x00\xd7\x0f\xe3\x0f\xe4\x0f\xe5\x0f\xe6\x0f\xe7\x0f\xe8\x0f\xe9\x0f\xea\x0f\xeb\x0f\xec\x0f\xee\x0f\xef\x0f\xf0\x0f\xf1\x0f\xf2\x0f\xf3\x0f\xff\x0f\x6d\x0f\x6d\x0f\x7d\x0f\x7d\x0f\x80\x0f\x90\x0f\x90\x0f\x91\x0f\xa1\x0f\xa1\x0f\xa5\x0f\xb5\x0f\xb5\x0f\xb7\x0f\xc7\x0f\xc7\x0f\xc7\x0f\xd7\x0f\x00\x01\x02\x00\x01\x02\x00\x01\x02\x00\x01\x02\x00\x01\x02\x00\x01\x02\x00\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0a\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x0b\x00\x00\x00\x0b\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x83\x10\x00\x00\x00\x00\x00\x00\x11\x00\x00\x00\x04\x00\x00\x00\x14\x14\x14\x0c\x12\x00\x00\x00\x00\x00\x00\x14\x00\x00\x00\x07\x00\x00\x00\x17\x95\x13\x00\x00\x00\x00\x00\x00\x17\x00\x00\x00\x0a\x00\x00\x00\x1a\x1a\x1a\x1a\x1e\x15\x00\x00\x00\x00\x00\x00\x1a\x00\x00\x00\x0d\x00\x00\x00\x1d\x1d\xa7\x16\x00\x00\x00\x00\x00\x00\x1d\x00\x00\x00\x10\x00\x00\x00\x30\x18\x00\x00\x00\x00\x00\x00\x20\x00\x00\x00\x13\x00\x00\x00\x6d\x65\x74\x61\x2d\x6b\x65\x79\x2d\x30\x30\x30\x31\x32\x33\x34\x35\x36\x37\x38\x39\x31\x30\x31\x32\x33\x34\x35\x6d\x65\x74\x61\x2d\x6b\x65\x79\x2d\x30\x31\x36\x37")
 n:=node.NewNode(data)
 for _,i:=range []uint16{0,1,1,15,16,17,2,18}{
  k,f,err:=n.GetLeafKeyFlagsView(i)
  println("combined",i,string(k),f,err==nil,err==node.ErrCorruptedNode,err==node.ErrInvalidType)
  if i==0 {println("direct-alias","combined",i,aliasAt(k,data,4055),aliasAt(k,data,4056))}
  if i==16 {println("direct-alias","combined",i,aliasAt(k,data,4083),aliasAt(k,data,4084))}
 }
}

func aliasAt(k,data []byte,off int)bool{
 return len(k)>0&&off>=0&&off<len(data)&& &k[0]==&data[off]
}
func observe(label string,data []byte,first,second,scratchSuffix int){
 n:=node.NewNode(data)
 for _,i:=range []uint16{0,1,1,0,1,2}{
  k,f,err:=n.GetLeafKeyFlagsView(i)
  println(label,i,string(k),f,err==nil,err==node.ErrCorruptedNode,err==node.ErrInvalidType)
  off:=-1
  if i==0 {off=first}
  if i==1 {off=second}
  if off>=0 {println("direct-alias",label,i,aliasAt(k,data,off),aliasAt(k,data,off+1))}
  if i==1&&scratchSuffix>=0 {println("scratch-control",label,i,aliasAt(k,data,scratchSuffix))}
 }
}
func known0(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{68,0,2,0,100,0,140,0})
 copy(data[100:],[]byte{5,0,3,0,0,0,0,97,108,112,104,97,11,12,13,7,0,0,0,0,0,0,0})
 copy(data[140:],[]byte{6,0,0,0,0,0,2,97,108,112,105,110,101,7,0,0,0,0,0,0,0})
 observe("plain-revision",data,107,147,-1)
}
func known1(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{4,64,2,0,100,0,140,0})
 copy(data[100:],[]byte{5,0,3,0,0,0,0,11,12,13,97,108,112,104,97})
 copy(data[140:],[]byte{6,0,0,0,0,0,2,97,108,112,105,110,101})
 observe("columnar-v1",data,110,147,-1)
}
func known2(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{4,128,2,0,100,0,140,0})
 copy(data[100:],[]byte{0,0,5,0,3,0,0,0,0,97,108,112,104,97,11,12,13})
 copy(data[140:],[]byte{3,0,3,0,0,0,0,0,2,105,110,101})
 observe("prefix-v1",data,109,-1,149)
}
func known3(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{4,160,2,0,100,0,140,0})
 copy(data[100:],[]byte{0,5,0,3,97,108,112,104,97,11,12,13})
 copy(data[140:],[]byte{3,3,2,105,110,101})
 observe("prefix-v2",data,104,-1,143)
}
func known4(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{4,68,2,0,245,15,250,15,0,1,3,1,0,2})
 copy(data[256:],[]byte{11,12,13})
 copy(data[4085:],[]byte("alphaalpine"))
 observe("columnar-v2",data,4085,4090,-1)
}
func known5(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{3,0,0,0})
 observe("invalid-type",data,-1,-1,-1)
}
func plainTruncatedRevision(){
 data:=make([]byte,4096)
 copy(data[12:],[]byte{68,0,1,0,234,15})
 copy(data[4074:],[]byte{5,0,3,0,0,0,0,97,108,112,104,97,11,12,13,7,0,0,0,0,0,0})
 n:=node.NewNode(data)
 k,f,err:=n.GetLeafKeyFlagsView(0)
 println("plain-truncated-revision",k==nil,f,err==node.ErrCorruptedNode)
}
func main(){combined();known0();known1();known2();known3();known4();known5();plainTruncatedRevision()}
`

const typedIRTreeDBKeyFlagsNativeOracle = `combined 0 meta-key-000 0 true false false
direct-alias combined 0 true false
combined 1 meta-key-001 1 true false false
combined 1 meta-key-001 1 true false false
combined 15 meta-key-015 0 true false false
combined 16 meta-key-016 1 true false false
direct-alias combined 16 true false
combined 17 meta-key-017 2 true false false
combined 2 meta-key-002 2 true false false
combined 18  0 false true false
plain-revision 0 alpha 0 true false false
direct-alias plain-revision 0 true false
plain-revision 1 alpine 2 true false false
direct-alias plain-revision 1 true false
plain-revision 1 alpine 2 true false false
direct-alias plain-revision 1 true false
plain-revision 0 alpha 0 true false false
direct-alias plain-revision 0 true false
plain-revision 1 alpine 2 true false false
direct-alias plain-revision 1 true false
plain-revision 2  0 false false false
columnar-v1 0 alpha 0 true false false
direct-alias columnar-v1 0 true false
columnar-v1 1 alpine 2 true false false
direct-alias columnar-v1 1 true false
columnar-v1 1 alpine 2 true false false
direct-alias columnar-v1 1 true false
columnar-v1 0 alpha 0 true false false
direct-alias columnar-v1 0 true false
columnar-v1 1 alpine 2 true false false
direct-alias columnar-v1 1 true false
columnar-v1 2  0 false false false
prefix-v1 0 alpha 0 true false false
direct-alias prefix-v1 0 true false
prefix-v1 1 alpine 2 true false false
scratch-control prefix-v1 1 false
prefix-v1 1 alpine 2 true false false
scratch-control prefix-v1 1 false
prefix-v1 0 alpha 0 true false false
direct-alias prefix-v1 0 true false
prefix-v1 1 alpine 2 true false false
scratch-control prefix-v1 1 false
prefix-v1 2  0 false false false
prefix-v2 0 alpha 0 true false false
direct-alias prefix-v2 0 true false
prefix-v2 1 alpine 2 true false false
scratch-control prefix-v2 1 false
prefix-v2 1 alpine 2 true false false
scratch-control prefix-v2 1 false
prefix-v2 0 alpha 0 true false false
direct-alias prefix-v2 0 true false
prefix-v2 1 alpine 2 true false false
scratch-control prefix-v2 1 false
prefix-v2 2  0 false false false
columnar-v2 0 alpha 0 true false false
direct-alias columnar-v2 0 true false
columnar-v2 1 alpine 2 true false false
direct-alias columnar-v2 1 true false
columnar-v2 1 alpine 2 true false false
direct-alias columnar-v2 1 true false
columnar-v2 0 alpha 0 true false false
direct-alias columnar-v2 0 true false
columnar-v2 1 alpine 2 true false false
direct-alias columnar-v2 1 true false
columnar-v2 2  0 false true false
invalid-type 0  0 false false true
invalid-type 1  0 false false true
invalid-type 1  0 false false true
invalid-type 0  0 false false true
invalid-type 1  0 false false true
invalid-type 2  0 false false true
plain-truncated-revision true 0 true
`

func TestTypedIROriginalTreeDBKeyFlagsWholeDispatch(t *testing.T) {
    if strings.Count(typedIRTreeDBValueMetaLeafSource,`import "treedb.dev/engine/page"`)!=1{
        t.Fatal("different exact original base leaf capsule")
    }
    source:=map[string]string{
        "engine/page/page.go":typedIRTreeDBValueMetaPageSource,
        "internal/node/node.go":typedIRTreeDBValueMetaNodeSource+typedIRTreeDBKeyFlagsNodeAdditional,
        "internal/node/internal.go":typedIRTreeDBValueMetaInternalSource,
        "internal/node/leaf.go":strings.Replace(typedIRTreeDBValueMetaLeafSource,`import "treedb.dev/engine/page"`,"import (\n \"encoding/binary\"\n \"math\"\n \"treedb.dev/engine/page\"\n)",1)+typedIRTreeDBFullKeyLeafAdditions+typedIRTreeDBKeyFlagsLeafAdditional,
        "internal/node/leaf_prefix_v2.go":typedIRTreeDBKeyFlagsPrefixV2Source,
        "internal/node/leaf_columnar.go":typedIRTreeDBKeyFlagsColumnarSource,
        "internal/node/leaf_valueptr.go":typedIRTreeDBKeyFlagsValuePtrSizeSource,
        "main.go":typedIRTreeDBKeyFlagsMain,
    }
    const module="module treedb.dev\n\ngo 1.23\n"
    pins:=map[string]string{
        "engine/page/page.go":"47b864feb90599f6dc567384d04efbe02a56b5b52a1b77decb071701d2b8a802",
        "internal/node/node.go":"359569707b62724e59e3b5a9cac9472c70f447f4e1cb3f379bc538c46b20bee6",
        "internal/node/internal.go":"d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
        "internal/node/leaf.go":"012cc67779554fb77a2407f0cdd266345e80ea86ad92626db07d0572b5415d36",
        "main.go":"ffd16ea03e9ac8eabc3792ed3e32c61db8fa80b95d364a77b9845c835b032517",
        "internal/node/leaf_prefix_v2.go":"c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
        "internal/node/leaf_columnar.go":"fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
        "internal/node/leaf_valueptr.go":"98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f",
    }
    if len(source)!=len(pins)||fmt.Sprintf("%x",sha256.Sum256([]byte(module)))!="9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2"{t.Fatal("different exact original KeyFlags source roster")}
    for name,body:=range source{
        if fmt.Sprintf("%x",sha256.Sum256([]byte(body)))!=pins[name]{t.Fatal("different exact original KeyFlags source",name)}
    }
    // The combined input is independently linked to the existing
    // authentic Builder artifact, not just to a copied Go literal.
    artifact,err:=os.ReadFile(filepath.Join("..","..","testdata","typed_ir","treedb_original_builder_valuemeta","native-fixtures.json"))
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(artifact))!="5567d9f056aedbd9e73f2d2515514b670524748c1a31e5d60ffe88b891aed506"{t.Fatal("different exact original Builder artifact",err)}
    var pages []struct{ Name,DataHex,SHA256 string }
    if err=json.Unmarshal(artifact,&pages);err!=nil||len(pages)!=6{t.Fatal("different original Builder artifact roster",err)}
    var actualPage []byte
    for _,page:=range pages{
        if page.Name!="mixed-even-restart"{continue}
        if actualPage!=nil{t.Fatal("duplicate actual mixed native Builder page")}
        actualPage,err=hex.DecodeString(page.DataHex)
        if err!=nil||len(actualPage)!=4096||page.SHA256!="a0bf7cc21daa6ede129361191ff095fde7d14b354d2596a0909dd7e371570d54"||fmt.Sprintf("%x",sha256.Sum256(actualPage))!=page.SHA256{t.Fatal("different actual mixed native Builder page",err)}
    }
    _,literal,ok:=strings.Cut(typedIRTreeDBKeyFlagsMain,`data:=[]byte("`)
    literal,_,closed:=strings.Cut(literal,`")`)
    decoded,err:=strconv.Unquote("\""+literal+"\"")
    if !ok||!closed||err!=nil||actualPage==nil||decoded!=string(actualPage){t.Fatal("different actual Builder page in pinned unchanged source main",err)}
    const rows=72
    expectedStream:=typedIRTreeDBKeyFlagsNativeOracle
    if strings.Count(expectedStream,"\n")!=rows||fmt.Sprintf("%x",sha256.Sum256([]byte(expectedStream)))!="b3878913aad06d067466ab2a24fc6692ede9c8e85e9bffe66d8f9090f990d3db"{t.Fatal("different pinned full native KeyFlags oracle")}
    wantCounts:=map[string]int{"combined":8,"plain-revision":6,"columnar-v1":6,"prefix-v1":6,"prefix-v2":6,"columnar-v2":6,"invalid-type":6,"direct-alias":21,"scratch-control":6,"plain-truncated-revision":1}
    gotCounts:=map[string]int{}
    for _,line:=range strings.Split(strings.TrimSuffix(expectedStream,"\n"),"\n"){
        label,_,ok:=strings.Cut(line," ")
        if !ok||wantCounts[label]==0{t.Fatal("different KeyFlags observation",line)}
        if label=="direct-alias"&&!strings.HasSuffix(line," true false"){t.Fatal("different actually measured direct backing identity",line)}
        if label=="scratch-control"&&!strings.HasSuffix(line," false"){t.Fatal("different actually measured scratch view control",line)}
        if label=="plain-truncated-revision"&&line!="plain-truncated-revision true 0 true"{t.Fatal("different actually measured truncated revision",line)}
        gotCounts[label]++
    }
    for label,count:=range wantCounts{
        if gotCounts[label]!=count{t.Fatal("different KeyFlags observation count",label,gotCounts[label],count)}
    }
    factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
        root,err:=filepath.EvalSymlinks(t.TempDir())
        if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical original KeyFlags capsule",root,err)}
        inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte(module)}
        linked:=make([]string,0,len(source))
        paths:=map[string]string{}
        owners:=map[string]string{}
        for name,data:=range source{
            if !filepath.IsLocal(name)||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go")||data==""{t.Fatal("different original KeyFlags source",name)}
            inputs[filepath.Join(root,name)]=[]byte(data)
            rust:="src/go/"+strings.TrimSuffix(name,".go")+".rs"
            paths[name]=rust;linked=append(linked,rust)
            if dir:=filepath.ToSlash(filepath.Dir(name));dir=="."{owners[name]="treedb.dev"}else{owners[name]="treedb.dev/"+dir}
        }
        for path,data:=range inputs{
            if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
            if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
        }
        return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:paths["main.go"],linkedRust:linked,
            verifyEmission:func(t *testing.T,generated string){
                raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
                var m struct{Schema,Backend string;Files []Entry}
                if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(paths){t.Fatal("different actual original KeyFlags manifest",err)}
                seen:=map[string]bool{}
                for _,row:=range m.Files{
                    want,ok:=paths[row.Go]
                    if !ok||seen[row.Go]||row.Rust!=want||row.Package!=owners[row.Go]||row.Role!="production"||row.SHA256!=pins[row.Go]{t.Fatal("different exact original KeyFlags source counterpart",row)}
                    seen[row.Go]=true
                    if info,err:=os.Lstat(filepath.Join(generated,want));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual original KeyFlags counterpart",want,err)}
                }
                signatures:=map[string][]string{
                    "internal/node/leaf.go":{"GetLeafKeyFlagsView","leafEntryKeyAt","leafEntryLayoutAt","leafColumnarKeyViewAtIndex","getLeafKeyFlagsViewColumnarPrefixV2","leafColumnarPrefixV2FullKeyFlagsAt"},
                    "internal/node/leaf_columnar.go":{"parseLeafColumnarLayout"},
                    "internal/node/leaf_prefix_v2.go":{"parseLeafPrefixV2Layout"},
                }
                for file,names:=range signatures{
                    body,err:=os.ReadFile(filepath.Join(generated,paths[file]))
                    if err!=nil{t.Fatal(err)}
                    for _,name:=range names{
                        if !strings.Contains(string(body),"_g_"+name+"("){t.Fatal("missing actual original KeyFlags function",file,name)}
                    }
                }
            }}
    }
    t.Run("default",func(t *testing.T){
        typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&expectedStream,true,factory)
    })
    t.Run("readable",func(t *testing.T){
        typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&expectedStream,factory)
    })
}
