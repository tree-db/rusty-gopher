package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestEffectfulByteCaseIIFEAdmission(t *testing.T) {
	// Exercise the typed proof without executing cases that it excludes.
	const src = `package sample
func afterConstant() {
	bytes := []byte{'a', 'b'}
	switch string(bytes) {
	case "ab":
	case func() string { bytes[1] = 'c'; return "bc" }():
	default:
	}
}
func priorMayRebindHeader() {
	bytes := []byte{'a', 'b'}
	switch string(bytes) {
	case func() string { bytes = []byte{'u', 'v'}; return "uv" }():
	case func() string { bytes[1] = 'c'; return "bc" }():
	}
}
func differentBacking() {
	other := []byte{'u', 'v'}
	bytes := []byte{'a', 'b'}
	switch string(bytes) {
	case func() string { other[1] = 'c'; return "bc" }():
	}
}
func reassignedHeader() {
	bytes := []byte{'a', 'b'}
	bytes = []byte{'c', 'd'}
	switch string(bytes) {
	case func() string { bytes[1] = 'c'; return "bc" }():
	}
}
func dynamicIndex(i int) {
	bytes := []byte{'a', 'b'}
	switch string(bytes) {
	case func() string { bytes[i] = 'c'; return "bc" }():
	}
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "production.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
		Types: make(map[ast.Expr]types.TypeAndValue),
	}
	checked, err := (&types.Config{}).Check("example.invalid/bytecase", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: checked.Path(), Name: checked.Name()}, Type: checked, Files: []*ast.File{f}, Info: info}
	e := Emitter{c: &Compiler{fs: fs}, p: p}
	if len(f.Decls) != 5 {
		t.Fatalf("typed case count = %d, want 5", len(f.Decls))
	}
	for _, d := range f.Decls {
		fn := d.(*ast.FuncDecl)
		body := fn.Body.List
		branch := body[len(body)-1].(*ast.SwitchStmt)
		got := e.planEffectfulByteCase(body[len(body)-2], branch)
		want := fn.Name.Name == "afterConstant"
		if (got != nil) != want {
			t.Errorf("%s: admitted=%t, want %t", fn.Name.Name, got != nil, want)
			continue
		}
		if got != nil {
			arm := branch.Body.List[1].(*ast.CaseClause)
			if got.clause != arm || got.call != ast.Unparen(arm.List[0]) {
				t.Errorf("%s: plan escaped its exact case expression", fn.Name.Name)
			}
		}
	}
}
