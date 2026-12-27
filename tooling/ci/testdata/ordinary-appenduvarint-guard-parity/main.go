package main

import "encoding/binary"

func guardedAppend(dst []byte, value uint64) []byte {
	if cap(dst)-len(dst) >= 10 {
		return binary.AppendUvarint(dst, value)
	}
	return dst
}

func main() {
	var nilDst []byte
	nilOut := guardedAppend(nilDst, 300)
	println("nil", nilDst == nil, nilOut == nil, len(nilDst), cap(nilDst), len(nilOut), cap(nilOut))

	emptyDst := make([]byte, 0)
	emptyOut := guardedAppend(emptyDst, 300)
	println("empty", emptyDst == nil, emptyOut == nil, len(emptyDst), cap(emptyDst), len(emptyOut), cap(emptyOut))

	tight := []byte{11, 22, 33, 44}
	tightOut := guardedAppend(tight, 300)
	println("tight", len(tight), cap(tight), len(tightOut), cap(tightOut), tight[0], tight[1], tight[2], tight[3])

	nearBacking := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	near := nearBacking[:4]
	nearOut := guardedAppend(near, 300)
	println("spare9", len(near), cap(near), len(nearOut), cap(nearOut), nearBacking[0], nearBacking[1], nearBacking[2], nearBacking[3], nearBacking[4], nearBacking[5], nearBacking[6], nearBacking[7], nearBacking[8], nearBacking[9], nearBacking[10], nearBacking[11], nearBacking[12])

	exactBacking := []byte{11, 22, 33, 44, 55, 66, 77, 88, 99, 100, 111, 122}
	exact := exactBacking[:2]
	exactOut := guardedAppend(exact, ^uint64(0))
	println("exact10", len(exact), cap(exact), len(exactOut), cap(exactOut), exactBacking[0], exactBacking[1], exactBacking[2], exactBacking[3], exactBacking[4], exactBacking[5], exactBacking[6], exactBacking[7], exactBacking[8], exactBacking[9], exactBacking[10], exactBacking[11])
	exact[0] = 77
	exactOut[1] = 88
	println("shared-after", exactOut[0], exact[1], exactBacking[0], exactBacking[1], exactBacking[2], exactBacking[3], exactBacking[4], exactBacking[5], exactBacking[6], exactBacking[7], exactBacking[8], exactBacking[9], exactBacking[10], exactBacking[11])

	wideBacking := []byte{15, 25, 35, 45, 55, 65, 75, 85, 95, 105, 115, 125, 135, 145, 155}
	wide := wideBacking[1:3]
	wideOut := guardedAppend(wide, 16385)
	println("wide", len(wide), cap(wide), len(wideOut), cap(wideOut), wideBacking[0], wideBacking[1], wideBacking[2], wideBacking[3], wideBacking[4], wideBacking[5], wideBacking[6], wideBacking[7], wideBacking[8], wideBacking[9], wideBacking[10], wideBacking[11], wideBacking[12], wideBacking[13], wideBacking[14])
}
