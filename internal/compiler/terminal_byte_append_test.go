package compiler

import (
	"go/types"
	"os"
	"testing"
)

func TestTerminalByteAppendTypedScope(t *testing.T) {
	p, funcs := typeLocalRuneMoveProbe(t, "terminal.go", []byte(`package test
type Named []byte
type Word uint32
type Addresser struct { x int }
var Value uint32
func One(p []byte, u uint16) []byte { return append(p, byte(u>>8), byte(u)) }
func Mixed(p []byte, u uint32, b byte) []byte { return append(p, b, byte(u>>24), 12, uint8(u)) }
func ConstOnly(p []byte) []byte { return append(p, 1, 2) }
func BytesOnly(p []byte, b byte) []byte { return append(p, b, b) }
func ZeroShift(p []byte, u uint16) []byte { return append(p, byte(u>>0), byte(u)) }
func Alias(p []byte, u uint16) []byte { other:=p; return append(other, byte(u>>8), byte(u)) }
func Capture(p []byte, u uint16) []byte { defer func(){ _=p }(); return append(p, byte(u>>8), byte(u)) }
func Combined(p []byte, u uint16) []byte { return append(p, byte(u>>8), p[0]) }
func Next() uint16 { return 7 }
func Call(p []byte, u uint16) []byte { return append(p, byte(u>>8), byte(Next())) }
func Signed(p []byte, u int16) []byte { return append(p, byte(u>>8), byte(u)) }
func Global(p []byte) []byte { return append(p, byte(Value>>8), byte(Value)) }
func WideShift(p []byte, u uint16) []byte { return append(p, byte(u>>16), byte(u)) }
func DynamicShift(p []byte, u uint16, n uint8) []byte { return append(p, byte(u>>n), byte(u)) }
func NamedSlice(p Named, u uint16) Named { return append(p, byte(u>>8), byte(u)) }
func NamedScalar(p []byte, u Word) []byte { return append(p, byte(u>>16), byte(u)) }
func Spread(p,r []byte) []byte { return append(p,r...) }
func Shadow(p []byte, u uint16, append func([]byte,byte,byte) []byte) []byte { return append(p,byte(u>>8),byte(u)) }
func (Addresser) Method(p []byte, u uint16) []byte { return append(p,byte(u>>8),byte(u)) }
`))
	for name, f := range funcs {
		sig := p.Info.Defs[f.Name].Type().(*types.Signature)
		want := name == "One" || name == "Mixed"
		if got := planTerminalByteAppend(p, f, sig, nil); (got != nil) != want {
			t.Errorf("%s: terminal plan = %v, want activation %v", name, got, want)
		}
	}
}

func TestTerminalByteAppendPinnedPGIO(t *testing.T) {
	const file = "../../upstream/jackc-pgx-pgio-e2af963/internal/pgio/write.go"
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	p, funcs := typeLocalRuneMoveProbe(t, file, b)
	if len(funcs) != 7 {
		t.Fatal("untouched pgio function roster changed")
	}
	for name, f := range funcs {
		sig := p.Info.Defs[f.Name].Type().(*types.Signature)
		want := name == "AppendUint16" || name == "AppendUint32" || name == "AppendUint64"
		if got := planTerminalByteAppend(p, f, sig, nil); (got != nil) != want {
			t.Errorf("%s: terminal plan = %v, want activation %v", name, got, want)
		}
	}
}
