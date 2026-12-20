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
		sites, fits := valueArrayNewFrame(f.Body, info, info.Defs[f.Name].Type().(*types.Signature), 24)
		if len(sites) != want.sites || fits != want.fits {
			t.Fatalf("%s: sites=%d fits=%t; want sites=%d fits=%t", f.Name, len(sites), fits, want.sites, want.fits)
		}
	}
}

func TestValueArrayNewFrameCountsSignatureBindings(t *testing.T) {
	// Only small source trees and lowered test budgets, with no generated
	// code execution. Body-only counting fits in both fixtures.
	const source = `package test
func parameter(a [2]int) int {
	p := new(a)
	return p[0]
}
func namedResult() (out [2]int) {
	p := new([1]int{1})
	_ = p
	return
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "signature.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{GoVersion: "go1.26"}
	if _, err := conf.Check("test", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	for i, limit := range []int64{9, 5} {
		d := f.Decls[i].(*ast.FuncDecl)
		sig := info.Defs[d.Name].Type().(*types.Signature)
		sites, bodyFits := valueArrayNewFrame(d.Body, info, nil, limit)
		_, fullFits := valueArrayNewFrame(d.Body, info, sig, limit)
		_, relaxedFits := valueArrayNewFrame(d.Body, info, sig, limit+2)
		if len(sites) != 1 || !bodyFits || fullFits || !relaxedFits {
			t.Fatalf("%s: sites=%d body=%t full=%t relaxed=%t", d.Name, len(sites), bodyFits, fullFits, relaxedFits)
		}
	}
}

func TestValueArrayNewBoundedWords(t *testing.T) {
	matrix := types.NewArray(types.NewArray(types.Typ[types.Int], 2), 2)
	_, fitsThree := valueArrayNewBoundedWords(matrix, 3)
	four, fitsFour := valueArrayNewBoundedWords(matrix, 4)
	flags := types.NewArray(types.NewArray(types.Typ[types.Bool], 2), 2)
	boolWords, flagsFit := valueArrayNewBoundedWords(flags, 4)
	unknown := types.NewArray(types.Typ[types.String], 2)
	_, unknownFits := valueArrayNewBoundedWords(unknown, 4)
	if fitsThree || !fitsFour || four != 4 || !flagsFit || boolWords != 4 || unknownFits {
		t.Fatalf("matrix fits3=%t fits4=%t cells=%d; bool=%d/%t; unknown=%t",
			fitsThree, fitsFour, four, boolWords, flagsFit, unknownFits)
	}
}

func TestValueArrayNewFrameCountsNestedRow(t *testing.T) {
	// Small typed AST only; no native or generated frame executes.
	const source = `package test
func row() int {
	var matrix [2][2]int
	p := new(matrix[0])
	return p[0]
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "row.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{GoVersion: "go1.26"}
	if _, err := conf.Check("test", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	d := f.Decls[0].(*ast.FuncDecl)
	sig := info.Defs[d.Name].Type().(*types.Signature)
	sites, tooSmall := valueArrayNewFrame(d.Body, info, sig, 12)
	_, fits := valueArrayNewFrame(d.Body, info, sig, 24)
	if len(sites) != 1 || tooSmall || !fits {
		t.Fatalf("row: sites=%d fits12=%t fits24=%t", len(sites), tooSmall, fits)
	}
}

func TestValueArrayNewFrameCountsArrayTupleTemporaries(t *testing.T) {
	// A multi-result call used directly as the complete argument list
	// still produces a typed tuple. Tiny arrays and abstract budgets only.
	const source = `package test
func pair() ([2]int, [1]int) { return [2]int{1, 2}, [1]int{3} }
func consume([2]int, [1]int) {}
func f() {
	seed := [1]int{7}
	p := new(seed)
	consume(pair())
	_ = p
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "tuple.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{GoVersion: "go1.26"}
	if _, err := conf.Check("test", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	d := f.Decls[2].(*ast.FuncDecl)
	sig := info.Defs[d.Name].Type().(*types.Signature)
	call := d.Body.List[2].(*ast.ExprStmt).X.(*ast.CallExpr).Args[0]
	tv := info.Types[call]
	tuple, ok := tv.Type.(*types.Tuple)
	if !ok || !tv.IsValue() || tuple.Len() != 2 {
		t.Fatal("expected an evaluated two-result argument tuple")
	}
	sites, tooSmall := valueArrayNewFrame(d.Body, info, sig, 7)
	_, fits := valueArrayNewFrame(d.Body, info, sig, 12)
	if len(sites) != 1 || tooSmall || !fits {
		t.Fatalf("tuple: sites=%d fits7=%t fits12=%t", len(sites), tooSmall, fits)
	}
}
