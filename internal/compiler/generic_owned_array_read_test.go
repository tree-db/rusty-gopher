package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestClosedGenericOwnedArrayRead(t *testing.T) {
	// Type-check every whole shape. Only the admitted cases are
	// passed to the actual scalar specialization preflight.
	const src = `package example
func nested[G any]() int {
	var a [3]int
	_ = func() int { return func() int { return 0 }() }()
	return a[func() int { return func() int { return 2 }() }()]
}
func constantIndex[G any]() int {
	var a [2]int
	return a[1]
}
func aliased[G any]() int {
	var a [2]int
	alias := &a
	_ = alias
	return a[1]
}
func dynamicIndex[G any]() int {
	var a [2]int
	loc := 1
	return a[func() int { return loc }()]
}
func written[G any]() int {
	var a [2]int
	a[0] = 1
	return a[1]
}
func copied[G any]() int {
	var a [2]int
	_ = a
	return a[1]
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "production.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
		Types: make(map[ast.Expr]types.TypeAndValue),
	}
	typed, err := (&types.Config{}).Check("example.invalid/genericarray", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: typed.Path(), Name: typed.Name()}, Type: typed, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	if len(file.Decls) != 6 {
		t.Fatalf("expected six typed cases, got %d", len(file.Decls))
	}
	for _, item := range file.Decls {
		f := item.(*ast.FuncDecl)
		sig := info.Defs[f.Name].Type().(*types.Signature)
		plan := planClosedGenericArrayRead(p, f, sig)
		want := f.Name.Name == "nested" || f.Name.Name == "constantIndex"
		if (plan != nil) != want {
			t.Errorf("%s: admitted=%t, want %t", f.Name.Name, plan != nil, want)
			continue
		}
		if want {
			last := f.Body.List[len(f.Body.List)-1].(*ast.ReturnStmt)
			if plan.declaration != f.Body.List[0] || plan.read != ast.Unparen(last.Results[0]) {
				t.Errorf("%s: plan detached from the exact declaration/load", f.Name.Name)
			}
			if accepted := c.initGenericDecl(p, f); accepted == nil || accepted.node != f {
				t.Fatalf("%s: ordinary scalar specialization preflight did not retain the admitted body", f.Name.Name)
			}
		}
	}
}
