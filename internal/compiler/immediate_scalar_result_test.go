package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestImmediateScalarValueAdmission(t *testing.T) {
	fs := token.NewFileSet()
	const source = `package sample
var g = 3

func fn() int { return 1 }

func allowed(n int) int {
	return func() int { return func() int { return n+1 }() * 2 }()
}

func mutableLocal(n int) bool {
	n = n + 1
	return func() bool { return n < 8 }()
}

func namedResult(n int) int {
	return func() (r int) { return n }()
}

func withArgument(n int) int {
	return func(x int) int { return x }(n)
}

func invokesOrdinary() int {
	return func() int { return fn() }()
}

func readsGlobal() int {
	return func() int { return g }()
}
`
	f, err := parser.ParseFile(fs, "ordinary.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	typed, err := (&types.Config{}).Check("example.invalid/sample", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: typed, Info: info}
	checks := 0
	for _, raw := range f.Decls {
		d, ok := raw.(*ast.FuncDecl)
		if !ok || d.Name.Name == "fn" {
			continue
		}
		r := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
		call := ast.Unparen(r.Results[0]).(*ast.CallExpr)
		value, result := immediateScalarValue(p, call, nil, immediateScalarResultDepth)
		want := d.Name.Name == "allowed" || d.Name.Name == "mutableLocal"
		if (value != nil) != want || (result != nil) != want {
			t.Errorf("%s: admitted = %t, want %t", d.Name.Name, value != nil, want)
		}
		checks++
	}
	if checks != 6 {
		t.Fatalf("checked %d distinct ordinary declarations, want 6", checks)
	}
}
