package main

import (
	"fmt"
	stdmaps "maps"
)

func has(s map[uint64]struct{}, k uint64) bool {
	_, ok := s[k]
	return ok
}

func bump(trace []byte, digit byte) { trace[0] = 10*trace[0] + digit }

func hint(trace []byte) int {
	bump(trace, 1)
	return 3
}

func host(trace []byte, s map[uint64]struct{}) map[uint64]struct{} {
	bump(trace, 1)
	return s
}

func key(trace []byte, n uint64) uint64 {
	bump(trace, 2)
	return n
}

func value(trace []byte) struct{} {
	bump(trace, 3)
	return struct{}{}
}

func insertKey(s map[uint64]struct{}, k uint64) uint64 {
	s[k] = struct{}{}
	return k
}

func observe(k uint64) (int, int, bool, bool, bool) {
	s := map[uint64]struct{}{0: {}, ^uint64(0): struct{}{}}
	alias := s
	existed := has(alias, k)
	alias[k] = struct{}{}
	copy := stdmaps.Clone(s)
	delete(copy, k)
	remaining := has(s, k)
	removed := has(copy, k)
	return len(s), len(copy), existed, remaining, removed
}

type smallKey uint16

// Exercise the shallow record copy followed by an independent set copy.
type transaction struct{ replacedMetadata map[uint64]struct{} }

func snapshot(t *transaction, id uint64) transaction {
	planned := *t
	planned.replacedMetadata = stdmaps.Clone(t.replacedMetadata)
	planned.replacedMetadata[id] = struct{}{}
	return planned
}

func recordCopy() {
	root := &transaction{replacedMetadata: map[uint64]struct{}{4: {}}}
	next := snapshot(root, 9)
	delete(next.replacedMetadata, 4)
	root.replacedMetadata[10] = struct{}{}
	oldNine := has(root.replacedMetadata, 9)
	newNine := has(next.replacedMetadata, 9)
	oldFour := has(root.replacedMetadata, 4)
	newFour := has(next.replacedMetadata, 4)
	newTen := has(next.replacedMetadata, 10)
	fmt.Println("record", oldNine, newNine, oldFour, newFour, newTen, len(root.replacedMetadata), len(next.replacedMetadata))
}

func main() {
	var nilMap map[uint64]struct{}
	delete(nilMap, 3)
	clear(nilMap)
	nilCopy := stdmaps.Clone(nilMap)
	empty := map[uint64]struct{}{}
	emptyCopy := stdmaps.Clone(empty)
	trace := []byte{0}
	hinted := make(map[uint64]struct{}, hint(trace))
	zero, present := nilMap[17]
	zeroValue := zero == (struct{}{})
	fmt.Println("nil", nilMap == nil, nilCopy == nil, empty == nil, emptyCopy == nil, hinted == nil, present, zeroValue, len(nilMap), trace[0])

	trace[0] = 0
	host(trace, hinted)[key(trace, 7)] = value(trace)
	traceValue := trace[0]
	trace[0] = 0
	cloned := stdmaps.Clone[map[uint64]struct{}](host(trace, hinted))
	alias := hinted
	alias[8] = struct{}{}
	delete(cloned, 7)
	cloned[9] = struct{}{}
	stillSeven := has(hinted, 7)
	notNine := has(hinted, 9)
	notEight := has(cloned, 8)
	nowNine := has(cloned, 9)
	fmt.Println("independence", traceValue, trace[0], stillSeven, notNine, notEight, nowNine, len(alias), len(cloned))

	val, saw := hinted[insertKey(hinted, 15)]
	sameVal := val == (struct{}{})
	delete(cloned, insertKey(cloned, 21))
	afterDelete := has(cloned, 21)
	fmt.Println("alias key", saw, sameVal, afterDelete)
	clear(hinted)
	emptyAlias := alias == nil
	oldCount := len(alias)
	copyCount := len(cloned)
	fmt.Println("clear", emptyAlias, oldCount, copyCount)

	signed := map[int64]struct{}{-9223372036854775808: {}, 9223372036854775807: {}}
	_, lo := signed[-9223372036854775808]
	_, hi := signed[9223372036854775807]
	raw := map[string]struct{}{"a\x00\xff": {}, "a": {}, "é": {}}
	_, rawFull := raw["a\x00\xff"]
	delete(raw, "a")
	_, rawShort := raw["a"]
	_, rawKept := raw["a\x00\xff"]
	booleans := map[bool]struct{}{false: {}, true: {}}
	_, falseKey := booleans[false]
	sized := map[smallKey]struct{}{65535: {}}
	_, namedKey := sized[65535]
	fmt.Println("keys", lo, hi, rawFull, rawShort, rawKept, falseKey, namedKey, len(raw))

	recordCopy()

	for i := 0; i < 257; i++ {
		k := uint64(i) * 0x9e3779b97f4a7c15
		if i == 256 {
			k = ^uint64(0)
		}
		n, c, before, after, gone := observe(k)
		fmt.Println(i, k, n, c, before, after, gone)
	}
}
