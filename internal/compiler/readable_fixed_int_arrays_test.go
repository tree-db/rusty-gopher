package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestReadableRankOneArraysUseFixedArrayOrder(t *testing.T) {
	// No array print or higher rank exercises the older fence triggers.
	// This ordinary source is only parsed and type-checked by this test.
	const source = `package probe
func read() int {
	first := [2]int{3, 7}
	return first[0] + len(first)
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "array.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	files := []*ast.File{f}
	pkg, err := new(types.Config).Check("probe", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: files}
	legacy := &Compiler{fs: fs, pkgs: map[string]*Package{"probe": p}}
	legacy.collectFixedIntArrayOrder()
	if legacy.fixedIntArrayOrder {
		t.Fatal("ordinary legacy rank-one-only graph unexpectedly changed planning")
	}
	readable := &Compiler{fs: fs, pkgs: legacy.pkgs, rustLayout: &rustLayout{}}
	readable.checkReadableSurface()
	readable.collectFixedIntArrayOrder()
	if !readable.fixedIntArrayOrder {
		t.Fatal("admitted readable rank-one graph is missing the fixed-array order checks")
	}
}
