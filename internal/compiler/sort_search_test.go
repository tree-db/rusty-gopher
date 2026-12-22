package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockSortSearchTypedAdmission(t *testing.T) {
	const input = `package proof
import order "sort"

func run() {
	rows := []int{1,3,5}
	order.Search(len(rows), func(i int) bool { return rows[i] >= 3 })
	order.Search(len(rows), func(i int) bool { return rows[i] <= 3 })
	predicate := func(i int) bool { return i >= 3 }
	order.Search(3, predicate)
	order.Find(len(rows), func(i int) int { return rows[i] - 3 })
}
`
	c, p, f := typedSortSearchTest(t, input)
	body := f.Decls[1].(*ast.FuncDecl).Body.List
	expr := func(i int) *ast.CallExpr { return body[i].(*ast.ExprStmt).X.(*ast.CallExpr) }
	if c.stockSortSearchPredicate(p, expr(1)) != nil {
		t.Fatal("stock package provenance must be enabled before matching")
	}
	c.standardSortFind = true
	c.collectSortSearchCallsWhen(func() bool { return false })
	if len(c.sortSearchCalls) != 0 || c.orderedSliceReadOrder || c.usesSortSearch {
		t.Fatal("nonmatching profile must leave the existing Search path untouched")
	}
	c.collectSortSearchCallsWhen(func() bool { return true })
	if len(c.sortSearchCalls) != 2 || c.sortSearchCalls[expr(1)] == nil || c.sortSearchCalls[expr(2)] == nil ||
		c.sortSearchCalls[expr(4)] != nil || c.sortSearchCalls[expr(5)] != nil {
		t.Fatal("only direct stock bool predicate calls belong to Search")
	}
	if !c.orderedSliceReadOrder || c.usesSortSearch {
		t.Fatal("admission must enable the ordered graph, not claim emission")
	}
}

func typedSortSearchTest(t *testing.T, input string) (*Compiler, *Package, *ast.File) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "search_test.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	typed, err := cfg.Check("example.invalid/sort-search-admission", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatalf("admission controls must be legal Go: %v", err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: typed.Path()}, Type: typed, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{typed.Path(): p}}
	return c, p, f
}

func TestStockSortSearchPinnedOrderFallback(t *testing.T) {
	const input = `package proof
import order "sort"

func size() int { return 5 }

func run(divisor int) int {
	if divisor < 1 {
		return 0
	}
	order.Search(5, func(i int) bool { return i >= 3 })
	return order.Search(size()+10/divisor, func(i int) bool { return i >= 3 })
}
`
	c, p, f := typedSortSearchTest(t, input)
	c.standardSortFind = true
	body := f.Decls[2].(*ast.FuncDecl).Body.List
	plain := body[1].(*ast.ExprStmt).X.(*ast.CallExpr)
	mixed := body[2].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	e := Emitter{c: c, p: p}
	if c.stockSortSearchPredicate(p, plain) == nil || c.stockSortSearchPredicate(p, mixed) == nil {
		t.Fatal("both controls must pass stock typed matching")
	}
	if !e.sortSearchOperandsFit(plain) || e.sortSearchOperandsFit(mixed) {
		t.Fatal("only the first Search has a proven length order")
	}
	c.collectSortSearchCallsWhen(func() bool { return true })
	if len(c.sortSearchCalls) != 0 || c.orderedSliceReadOrder || c.usesSortSearch {
		t.Fatal("do not replace either legacy Search or activate the graph for a mixed source")
	}
}
