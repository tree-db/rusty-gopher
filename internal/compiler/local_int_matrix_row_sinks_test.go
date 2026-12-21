package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalMatrixRowSinksPlan(t *testing.T) {
	// Parse and type-check the test shapes; no unplanned code is executed.
	const source = `package probe
import (
	"reflect"
	"testing"
)
func TestPaired(t *testing.T) {
	cases := []struct{ want [][]int }{{want: [][]int{{7}}}}
	for _, row := range cases {
		t.Run("kept", func(child *testing.T) {
			if got := [][]int{{7}}; !reflect.DeepEqual(got, row.want) {
				child.Errorf("got %v; want %v", got, row.want)
			}
		})
	}
}
func TestFlaggedDiagnostic(t *testing.T) {
	cases := []struct{ want [][]int }{{want: [][]int{{7}}}}
	for _, row := range cases {
		t.Run("not admitted", func(child *testing.T) {
			if got := [][]int{{7}}; !reflect.DeepEqual(got, row.want) {
				child.Errorf("got %+v; want %v", got, row.want)
			}
		})
	}
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "matrix_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check("probe", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{"probe": p}, testRoots: map[*types.Func]bool{
		pkg.Scope().Lookup("TestPaired").(*types.Func):            true,
		pkg.Scope().Lookup("TestFlaggedDiagnostic").(*types.Func): true,
	}}
	c.collectLocalIntMatrixTestTables()
	if len(c.localIntMatrixTestRows) != 1 || len(c.localIntMatrixRowSinks) != 2 {
		t.Fatalf("rows %d, comparison/error sinks %d; want one complete row proof and two sinks",
			len(c.localIntMatrixTestRows), len(c.localIntMatrixRowSinks))
	}
	var diagnostics int
	for call, sink := range c.localIntMatrixRowSinks {
		line := fs.Position(call.Pos()).Line
		// The flagged-format row must not leave a partial equality proof.
		if line != 10 && line != 11 || !c.localIntMatrixTestRows[sink.row] || sink.handle.Name() != "child" {
			t.Fatalf("sink outside the complete first root at line %d", line)
		}
		if sink.diagnostic {
			diagnostics++
		}
	}
	if diagnostics != 1 {
		t.Fatalf("got %d diagnostic sinks, want one", diagnostics)
	}
}
