package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockSearchIntsLocalBinding(t *testing.T) {
	const input = `package proof
import order "sort"
func identity(i int) int { return i }
func direct(s []int, x int) int { n := order.SearchInts(s,x); return n }
func reassign(s []int, x int) int { n := 0; n = order.SearchInts(s,x); return n }
func nested(s []int, x int) int { n := identity(order.SearchInts(s,x)); return n }
func parallel(s []int, x int) int { n,k := order.SearchInts(s,x),0; return n+k }
func unbound(s []int, x int) int { return order.SearchInts(s,x) }
var n int
func shared(s []int, x int) { n = order.SearchInts(s,x) }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "searchints_control.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := conf.Check("example.invalid/sort-search-ints-binding", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	seen := 0
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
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
			seen++
			if want := fn.Name.Name == "direct" || fn.Name.Name == "reassign"; stockSearchIntsBinding(p, call) != want {
				t.Errorf("%s: direct SearchInts binding want %v", fn.Name.Name, want)
			}
			return true
		})
	}
	if seen != 6 {
		t.Fatalf("expected six typed calls, got %d", seen)
	}
}
