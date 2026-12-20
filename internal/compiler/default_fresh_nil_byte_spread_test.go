package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestDefaultFreshNilByteSpreadProof(t *testing.T) {
	const source = `package p
type Named []byte
var global []byte

func cases(s []byte, n int, makeSrc func() []byte, bound func() int) {
	first := append([]byte(nil), s...)
	second := append([]byte(nil), s[:n]...)
	third := append([]byte(nil), s[:7]...)
	_ = append([]byte(nil), s...) // not a local declaration
	fourth := append([]byte(nil), s[1:n]...)
	fifth := append([]byte(nil), s[:n:n]...)
	sixth := append([]byte(nil), makeSrc()...)
	seventh := append([]byte(nil), s[:bound()]...)
	eighth := append([]byte(nil), global...)
	ninth := append([]byte{}, s...)
	tenth := append(Named(nil), s...)
	one := append([]byte(nil), byte(1))
	_ = first; _ = second; _ = third; _ = fourth; _ = fifth
	_ = sixth; _ = seventh; _ = eighth; _ = ninth; _ = tenth; _ = one
}
func shadowed(s []byte, append func([]byte, ...byte) []byte) []byte {
	out := append([]byte(nil), s...)
	return out
}
func old(s []byte, n int) []byte {
	var dst []byte
	dst = append(dst, s[:n]...)
	return dst
}
func rejectsCaptured(s []byte) []byte {
	f := func() int { return len(s) }
	_ = f
	out := append([]byte(nil), s...)
	return out
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "input.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{}
	pkg, err := conf.Check("p", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info}
	want := map[string][]int{"cases": {6, 7, 8}, "old": {27}}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		calls := collectDefaultByteSpreadBody(p, fn.Body)
		got := map[int]int{}
		for _, call := range calls {
			got[fs.Position(call.Pos()).Line]++
		}
		expected := want[fn.Name.Name]
		if len(calls) != len(expected) {
			t.Errorf("%s: got %v, want %v", fn.Name.Name, got, expected)
		}
		for _, line := range expected {
			if got[line] != 1 {
				t.Errorf("%s: call at line %d not admitted exactly once: %v", fn.Name.Name, line, got)
			}
		}
	}
}
