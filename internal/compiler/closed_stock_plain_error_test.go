package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestClosedStockPlainError(t *testing.T) {
	fs := token.NewFileSet()
	mock, err := parser.ParseFile(fs, "testing.go", `package testing
type common struct{}
type T struct{ common }
func (*common) Error(args ...any) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	testingPkg, err := (&types.Config{}).Check("testing", fs, []*ast.File{mock}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"plain", `t.Error("expected error")`, true},
		{"integer", `t.Error(1)`, false},
		{"opaque stringer", `t.Error(message("expected error"))`, false},
		{"multi argument", `t.Error("expected", "error")`, false},
		{"spread", `t.Error([]any{"expected error"}...)`, false},
		{"not the current handle", `new(testing.T).Error("expected error")`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(fs, "sample_test.go", `package sample
import "testing"
type message string
func (message) String() string { return "not the plain string" }
func TestSample(t *testing.T) { `+tc.body+"}", 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			cfg := types.Config{Importer: closedStockWitnessImporter{testingPkg}}
			obj, err := cfg.Check("example.invalid/sample", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: obj, Info: info}
			c := &Compiler{}
			fn := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			call := fn.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
			if got := c.closedStockPlainTestError(p, fn, call); got != tc.want {
				t.Fatalf("plain diagnostic admission = %v, want %v", got, tc.want)
			}
		})
	}
}
