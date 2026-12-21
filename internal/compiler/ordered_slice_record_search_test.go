package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// The snippets are only type-checked. None of their call bodies runs.
func TestRecordBinarySearchTypedAdmission(t *testing.T) {
	const inline = `func(a, b row) int { return a.rank - b.rank }`
	fset := token.NewFileSet()
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, tc := range []struct {
		name, setup, call string
		admitted          bool
	}{
		{"inline_record", "", "stock.BinarySearchFunc(rows, row{2}, " + inline + ")", true},
		{"defined_slice", "type named []row;", "stock.BinarySearchFunc(named(rows), row{2}, " + inline + ")", false},
		{"defined_actual_with_unnamed_formal", "type named []row;", "stock.BinarySearchFunc[[]row, row, row](named(rows), row{2}, " + inline + ")", false},
		{"different_target", "", "stock.BinarySearchFunc(rows, 2, func(a row, b int) int { return a.rank - b })", false},
		{"noncapturing_function_value", "compare := " + inline + ";", "stock.BinarySearchFunc(rows, row{2}, compare)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := `package proof
import stock "slices"

func run() {
	type row struct{ rank int }
	rows := []row{{1}, {2}, {2}}
	` + tc.setup + "\n_, _ = " + tc.call + "\n}"
			file, err := parser.ParseFile(fset, tc.name+"_test.go", input, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Types:     map[ast.Expr]types.TypeAndValue{},
				Instances: map[*ast.Ident]types.Instance{},
			}
			typed, err := cfg.Check("example.invalid/record-search-admission", fset, []*ast.File{file}, info)
			if err != nil {
				t.Fatalf("every control must first type-check as legal Go: %v", err)
			}
			fn := file.Decls[1].(*ast.FuncDecl)
			assign := fn.Body.List[len(fn.Body.List)-1].(*ast.AssignStmt)
			call := assign.Rhs[0].(*ast.CallExpr)
			p := &Package{Type: typed, Info: info}
			c := &Compiler{fs: fset, standardOrderedSlices: true}

			if id := c.standardOrderedSliceRead(p, call); (id != nil) != tc.admitted {
				t.Fatalf("typed BinarySearchFunc admission = %t, want %t", id != nil, tc.admitted)
			}
		})
	}
}
