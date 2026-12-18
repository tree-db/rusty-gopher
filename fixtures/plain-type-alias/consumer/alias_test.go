package consumer

import (
	"testing"

	"example.invalid/plain-type-alias/shape"
)

func TestAliasTransport(t *testing.T) {
	ref, packed, same := Position(7, 0x8899aabbccddeeff, 0xccddee, 0x7788)
	want := shape.Record{File: 8, Off: 0x8899aabbccddeeff, Hint: 0xccddee, Sub: 0x7788}
	if ref != want || !same || packed != 0x8899aa7011339977 {
		t.Fatal("record alias changed type, copying, equality or method dispatch")
	}
	if Zero() != (View{}) {
		t.Fatal("record alias changed the typed zero value")
	}
}

func TestAliasedPointerChangesOnlyTheOriginal(t *testing.T) {
	before, after := Pointer(89, 172, 1234, 65535)
	if before.Sub != 65535 || after.Sub != 0 || after.File != 89 || before.Off != 172 {
		t.Fatal("aliased pointer lost identity or changed previous copies")
	}
}
