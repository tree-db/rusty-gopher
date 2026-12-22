package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockSearchIntsExampleBinding(t *testing.T) {
	// The ordinary helper is actually called by the selected Example, but
	// only sites in the Example's own top-level body may use the adapter.
	const input = `package proof_test

import order "sort"

func identity(i int) int { return i }
func ordinary(s []int, x int) int { n := order.SearchInts(s, x); return n }

var shared int

func Example_scope() {
	s := []int{2, 4}
	first := order.SearchInts(s, 4)
	first = (order.SearchInts(s, 2))
	_ = first
	nested := identity(order.SearchInts(s, 4))
	_ = nested
	parallel, k := order.SearchInts(s, 4), 0
	_, _ = parallel, k
	shared = order.SearchInts(s, 4)
	if len(s) != 0 {
		n := order.SearchInts(s, 2)
		_ = n
	}
	func() {
		n := order.SearchInts(s, 2)
		_ = n
	}()
	_ = ordinary(s, 4) + 1
	// Output:
}

func Example_withoutOutput() {
	n := order.SearchInts(nil, 0)
	_ = n
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "searchints_control_test.go", input, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	const owner = "example.invalid/sort-search-ints-binding"
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := conf.Check(owner+"_test", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), ForTest: owner}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stdoutExampleSelection: true}
	c.collectTestExamples()
	root, _ := pkg.Scope().Lookup("Example_scope").(*types.Func)
	if _, ok := c.testExamples[root]; !ok || len(c.testExamples) != 1 {
		t.Fatal("expected one registered stdout Example")
	}
	withoutMode := &Compiler{testExamples: c.testExamples}
	withoutExternal := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: p.Files}
	want := map[string][]bool{
		"ordinary":              {false},
		"Example_scope":         {true, true, false, false, false, false, false},
		"Example_withoutOutput": {false},
	}
	for _, d := range file.Decls {
		decl, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		expected := want[decl.Name.Name]
		seen := 0
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			f, _ := info.ObjectOf(sel.Sel).(*types.Func)
			if f == nil || f.Pkg().Path() != "sort" || f.Name() != "SearchInts" {
				return true
			}
			if seen >= len(expected) {
				t.Fatalf("%s: unexpected typed SearchInts call", decl.Name.Name)
			}
			if got := stockSearchIntsBinding(c, p, call); got != expected[seen] {
				t.Errorf("%s call %d: Example binding got %v want %v", decl.Name.Name, seen, got, expected[seen])
			}
			if stockSearchIntsBinding(withoutMode, p, call) || stockSearchIntsBinding(c, withoutExternal, call) {
				t.Errorf("%s call %d: admitted without required external stdout mode", decl.Name.Name, seen)
			}
			seen++
			return true
		})
		if seen != len(expected) {
			t.Fatalf("%s: expected %d typed calls, got %d", decl.Name.Name, len(expected), seen)
		}
	}
}
