package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// The ordinary snippets are only type-checked, not executed.
func TestStockSortFindTypedAdmission(t *testing.T) {
	const input = `package proof
import order "sort"

func run() {
	rows := []int{1,3,5}
	order.Find(len(rows), func(i int) int { return 3 - rows[i] })
	compare := func(i int) int { return 1 - i }
	order.Find(3, compare)
	order.Search(len(rows), func(i int) bool { return rows[i] >= 3 })
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "find_test.go", input, parser.SkipObjectResolution)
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
	typed, err := cfg.Check("example.invalid/sort-find-admission", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatalf("all controls must be legal Go: %v", err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: typed.Path()}, Type: typed, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{typed.Path(): p}}
	fn := f.Decls[1].(*ast.FuncDecl)
	direct := fn.Body.List[1].(*ast.ExprStmt).X.(*ast.CallExpr)
	variable := fn.Body.List[3].(*ast.ExprStmt).X.(*ast.CallExpr)
	booleanSearch := fn.Body.List[4].(*ast.ExprStmt).X.(*ast.CallExpr)
	if c.stockSortFindComparator(p, direct) != nil {
		t.Fatal("stock Go package provenance must be enabled before matching")
	}
	c.standardSortFind = true
	c.collectSortFindCalls()
	if len(c.sortFindCalls) != 1 || c.sortFindCalls[direct] == nil ||
		c.sortFindCalls[variable] != nil || c.sortFindCalls[booleanSearch] != nil {
		t.Fatal("only the exact stock sort.Find call with an inline integer comparator should be admitted")
	}
	if !c.orderedSliceReadOrder {
		t.Fatal("ordered callback graph must be enabled before emission")
	}
}
