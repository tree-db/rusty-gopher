package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrderedSliceCompareTypedAdmission(t *testing.T) {
	fset := token.NewFileSet()
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, tc := range []struct {
		name, call string
		admit      bool
	}{
		{"exact_int", "stock.Compare(xs, ys)", true},
		{"exact_bytestring", "stock.Compare(ss, []string{\"z\"})", true},
		{"exact_explicit_nil", "stock.Compare[[]int, int](nil, ys)", true},
		{"slice_alias", "stock.Compare(alias(xs), ys)", true},
		{"named_actual", "stock.Compare[[]int, int](named(xs), ys)", false},
		{"named_element", "stock.Compare([]element{1}, []element{2})", false},
		{"other_width", "stock.Compare([]int64{1}, []int64{2})", false},
		{"float", "stock.Compare([]float64{1}, []float64{2})", false},
		{"same_spelling_method", "local{}.Compare(xs, ys)", false},
		{"function_value_use", "compare(xs, ys)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The preceding ordered read must not mask Compare's separate
			// preflight, and the following valid Go is only type-checked.
			const prefix = `package proof
import stock "slices"

type named []int
type alias = []int
type element int
type local struct{}
func (local) Compare(a, b []int) int { return len(a) - len(b) }

func run(xs, ys []int, ss []string, compare func([]int, []int) int) {
	stock.IsSorted(xs)
	`
			f, err := parser.ParseFile(fset, tc.name+".go", prefix+tc.call+"\n}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Types:     map[ast.Expr]types.TypeAndValue{},
				Instances: map[*ast.Ident]types.Instance{},
			}
			typed, err := cfg.Check("example.invalid/compare-admission", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			stmt := f.Decls[len(f.Decls)-1].(*ast.FuncDecl).Body.List[1].(*ast.ExprStmt)
			call := stmt.X.(*ast.CallExpr)
			p := &Package{Type: typed, Files: []*ast.File{f}, Info: info}
			c := &Compiler{fs: fset, pkgs: map[string]*Package{typed.Path(): p}, standardOrderedSlices: true}
			if got := c.standardOrderedSliceRead(p, call) != nil; got != tc.admit {
				t.Fatalf("Compare direct admission = %v, want %v", got, tc.admit)
			}
			c.collectOrderedSliceReadOrder()
			if !c.orderedSliceReadOrder || c.orderedSliceCompareOrder != tc.admit {
				t.Fatalf("ordered slice preflight: known %v, Compare %v, want Compare %v",
					c.orderedSliceReadOrder, c.orderedSliceCompareOrder, tc.admit)
			}
		})
	}
}
