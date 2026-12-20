package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestValueArrayNewFrameCountsAggregateTemporaries(t *testing.T) {
	// Tiny typed inputs only: exercise budget arithmetic without compiling
	// or running a generated Rust frame.
	const source = `package test
func one() {
	p := new([2]int{1, 2})
	a := *p
	_ = a
}
func two() {
	p := new([2]int{1, 2})
	a := *p
	_ = a
	q := new([2]int{3, 4})
	b := *q
	_ = b
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "small.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{GoVersion: "go1.26"}
	if _, err := conf.Check("test", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		sites int
		fits  bool
	}{{1, true}, {2, false}} {
		f := file.Decls[i].(*ast.FuncDecl)
		sites, fits := valueArrayNewFrame(f.Body, info, 24)
		if len(sites) != want.sites || fits != want.fits {
			t.Fatalf("%s: sites=%d fits=%t; want sites=%d fits=%t", f.Name, len(sites), fits, want.sites, want.fits)
		}
	}
}
