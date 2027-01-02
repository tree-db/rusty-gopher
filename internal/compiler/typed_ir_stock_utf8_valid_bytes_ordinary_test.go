package compiler

import "testing"

// Independent valid UTF-8 byte examples: nil/empty, ASCII, NUL, two-,
// three- and four-byte scalar values, encoded U+FFFD, and aliased views.
// This does not qualify malformed inputs or any JSON package.
const typedIRUTF8ValidBytesOrdinaryProductionProgram = `package main
import "unicode/utf8"
func report(b []byte){println(utf8.Valid(b),len(b))}
func main(){
    var empty []byte
    report(empty)
    report([]byte{})
    backing:=[]byte{70,65,0xc3,0xa9,0xe7,0x8c,0xab,0xef,0xbf,0xbd,0xf0,0x9f,0x99,0x82,90,0}
    report(backing)
    report(backing[1:14])
    report(backing[2:4])
    report(backing[4:7])
    report(backing[7:10])
    report(backing[10:14])
    report(backing[15:])
    alias:=backing[1:2]
    alias[0]=66
    report(backing[:2])
    println(utf8.Valid(alias),len(alias))
    println(utf8.ValidString("é猫�🙂"),len("é猫�🙂"))
}
`
const typedIRUTF8ValidBytesOrdinaryExpectedStderr = `true 0
true 0
true 16
true 13
true 2
true 3
true 3
true 4
true 1
true 2
true 1
true 12
`

func TestTypedIRStockUTF8ValidBytesOrdinaryProductionParity(t *testing.T) {
    typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-utf8-valid-bytes", func(*testing.T) string {
        return typedIRUTF8ValidBytesOrdinaryProductionProgram
    }, "", typedIRUTF8ValidBytesOrdinaryExpectedStderr)
}

// A tiny standalone validity boundary: the continuation byte in spare
// capacity does not make a truncated visible slice valid. This is not a
// JSON, parser or whole-package malformed-input qualification.
const typedIRUTF8ValidBytesVisibleBoundaryProductionProgram = `package main
import "unicode/utf8"
func main(){
    bad:=[]byte{0xff}
    println(utf8.Valid(bad),len(bad),cap(bad))
    backing:=[]byte{0xe7,0x8c,0xab}
    cut:=backing[:2]
    println(utf8.Valid(cut),len(cut),cap(cut))
    println(utf8.Valid(backing),len(backing),cap(backing))
}
`
const typedIRUTF8ValidBytesVisibleBoundaryExpectedStderr = `false 1 1
false 2 3
true 3 3
`

func TestTypedIRStockUTF8ValidBytesVisibleBoundaryProductionParity(t *testing.T) {
    typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-utf8-valid-byte-boundary", func(*testing.T) string {
        return typedIRUTF8ValidBytesVisibleBoundaryProductionProgram
    }, "", typedIRUTF8ValidBytesVisibleBoundaryExpectedStderr)
}
