package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrdinaryByteWindowSignatureAdmission(t *testing.T) {
	const code = `package windows
type PublicByteSlice = []uint8
type DefinedByteSlice []byte
type DefinedByte byte
type DefinedResult uint32
type Exact func([]byte) uint32
type Alias func(PublicByteSlice) uint32
type SliceNamed func(DefinedByteSlice) uint32
type ElementNamed func([]DefinedByte) uint32
type ResultNamed func([]byte) DefinedResult
type OtherWidth func([]byte) uint64
type Variadic func(...byte) uint32
type TwoArguments func([]byte, bool) uint32
type PriorScalar func(string) uint32
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "scope.go", code, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("example.invalid/byte-window-shapes", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	cases := []struct {
		name string
		handle, window bool
	}{
		{"Exact", true, true}, {"Alias", true, true},
		{"SliceNamed", false, false}, {"ElementNamed", false, false}, {"ResultNamed", false, false},
		{"OtherWidth", false, false}, {"Variadic", false, false}, {"TwoArguments", false, false},
		{"PriorScalar", true, false},
	}
	for _, tc := range cases {
		_, sig := e.functionHandle(pkg.Scope().Lookup(tc.name).Type())
		if (sig != nil) != tc.handle || ordinaryByteWindowSignature(sig) != tc.window {
			t.Errorf("%s: handle %v, byte window %v, want %v/%v", tc.name,
				sig != nil, ordinaryByteWindowSignature(sig), tc.handle, tc.window)
		}
	}
}
