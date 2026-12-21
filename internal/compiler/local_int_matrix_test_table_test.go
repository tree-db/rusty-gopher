package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalIntMatrixTestTablePlan(t *testing.T) {
	const inputs = "tests := []struct { values [][]int; want int }{{values: [][]int{{2, 3}, {4}}, want: 9}};"
	const setup = `package sample
func total(matrix [][]int) int {
	sum := 0
	for _, row := range matrix {
		for _, n := range row {
			sum += n
		}
	}
	return sum
}
func first(matrix [][]int) int { return matrix[0][0] }
func replace(matrix [][]int) int { matrix[0][0] = 7; return 7 }
func forward(matrix [][]int) int { return total(matrix) }
func alias(matrix [][]int) int { row := matrix[0]; return len(row) }
func run() {`
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"readonly range formal", "for _, row := range tests { _ = total(row.values) + row.want }", true},
		{"readonly direct index formal", "for _, row := range tests { _ = first(row.values) }", true},
		{"direct int reads", "for _, row := range tests { _ = row.values[0][0] }", true},
		{"direct fresh range", "for _, row := range tests { for _, raw := range row.values { _ = len(raw) } }", true},
		{"readonly length", "for _, row := range tests { _ = len(row.values) }", true},
		{"row escapes", "for _, row := range tests { _ = row }", false},
		{"matrix escapes", "for _, row := range tests { _ = row.values }", false},
		{"call writes cells", "for _, row := range tests { _ = replace(row.values) }", false},
		{"call forwards beyond proof", "for _, row := range tests { _ = forward(row.values) }", false},
		{"call takes a row alias", "for _, row := range tests { _ = alias(row.values) }", false},
		{"writes by ranged header", "for _, row := range tests { for _, raw := range row.values { raw[0] = 9 } }", false},
		{"address of cell", "for _, row := range tests { _ = &row.values[0][0] }", false},
		{"deferred capture", "for _, row := range tests { defer total(row.values) }", false},
		{"unexpected closure", "for _, row := range tests { _ = func() int { return total(row.values) } }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "orig_test.go", setup+inputs+tc.body+"}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			pkg, err := new(types.Config).Check("sample", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			e := Emitter{c: &Compiler{fs: fs}, p: p, test: true}
			roots := e.localIntMatrixTestTables(file.Decls[len(file.Decls)-1].(*ast.FuncDecl))
			if (len(roots) == 1) != tc.want || len(roots) > 1 {
				t.Fatalf("planned %d tables, want one = %t", len(roots), tc.want)
			}
		})
	}
}
