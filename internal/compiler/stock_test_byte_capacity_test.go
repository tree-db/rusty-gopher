package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockTestByteHeapMode(t *testing.T) {
	for _, in := range []testByteCapFact{
		{}, {local: 1}, {heap: 2}, {heap: 1, local: 1}, {heap: 1, zero: 1}, {heap: 1, conflicting: 1},
	} {
		if mode := stockTestByteHeapMode(in); mode != "" {
			t.Fatalf("ambiguous native fact %#v admitted as %s", in, mode)
		}
	}
	if got := stockTestByteHeapMode(testByteCapFact{heap: 1}); got != testByteHeapCopy {
		t.Fatalf("native heap fact classified as %q", got)
	}
	if got := (testByteCapFact{heap: 1}).capMode(); got != "" {
		t.Fatalf("prior local-module scope unexpectedly admitted heap fact as %q", got)
	}
}

func TestDirectStockByteCapUse(t *testing.T) {
	cases := []struct {
		suffix string
		yes    bool
	}{
		{"_ = b[0:cap(b)]", true},
		{"_ = b[:cap(b)]", true},
		{"_ = b[:len(b)]", false},
		{"_ = b[1:cap(b)]", false},
		{"_ = b[:cap(b):cap(b)]", false},
		{"other := make([]byte, len(b)); _ = b[:cap(other)]", false},
		{"cap := func([]byte) int { return 0 }; _ = b[:cap(b)]", false},
		{"b = nil; _ = b[:cap(b)]", false},
		{"_ = &b; _ = b[:cap(b)]", false},
		{"_ = func() []byte { return b[:cap(b)] }", false},
	}
	for _, tc := range cases {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "sample_test.go", "package sample; func test(s string) { b := []byte(s); "+tc.suffix+" }", 0)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
		conf := types.Config{}
		if _, err = conf.Check("sample", fset, []*ast.File{f}, info); err != nil {
			t.Fatal(err)
		}
		fn := f.Decls[0].(*ast.FuncDecl)
		call := fn.Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		if got := directStockByteCapUse(&Package{Info: info}, fn, call); got != tc.yes {
			t.Errorf("%s: got %t, want %t", tc.suffix, got, tc.yes)
		}
	}
}
