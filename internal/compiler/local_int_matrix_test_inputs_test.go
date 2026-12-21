package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalIntMatrixInputPlan(t *testing.T) {
	// These are typed admission controls, not executed fixture programs.
	const source = `package probe
import ("reflect"; "testing")
func Read(mat [][]int) [][]int { return [][]int{{len(mat), mat[0][0]}} }
func readRange(mat [][]int) [][]int {
	for _, row := range mat {
		for _, cell := range row {
			return [][]int{{len(row), cell}}
		}
	}
	return nil
}
func mutate(mat [][]int) [][]int { mat[0][0] = 3; return [][]int{{3}} }
func TestClosed(t *testing.T) {
	type input struct { cells [][]int }
	rows := []struct{ in input; want [][]int }{{input{[][]int{{7}}}, [][]int{{1,7}}}}
	for _, row := range rows {
		t.Run("closed", func(child *testing.T) {
			if got := Read(row.in.cells); !reflect.DeepEqual(got, row.want) {
				child.Errorf("got %v want %v", got, row.want)
			}
			if got := readRange(row.in.cells); !reflect.DeepEqual(got, row.want) {
				child.Errorf("got %v want %v", got, row.want)
			}
		})
	}
}
func TestMutation(t *testing.T) {
	type input struct { cells [][]int }
	rows := []struct{ in input; want [][]int }{{input{[][]int{{1}}}, [][]int{{3}}}}
	for _, row := range rows {
		t.Run("mutation", func(child *testing.T) {
			if got := mutate(row.in.cells); !reflect.DeepEqual(got, row.want) {
				child.Errorf("got %v want %v", got, row.want)
			}
		})
	}
}
func TestUnclosedType(t *testing.T) {
	type input struct { cells [][]int }
	_ = input{[][]int{{2}}}
	rows := []struct{ in input; want [][]int }{{input{[][]int{{7}}}, [][]int{{1,7}}}}
	for _, row := range rows {
		t.Run("unclosed", func(child *testing.T) {
			if got := Read(row.in.cells); !reflect.DeepEqual(got, row.want) {
				child.Errorf("got %v want %v", got, row.want)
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
	c := &Compiler{fs: fs, pkgs: map[string]*Package{"probe": p}, testRoots: map[*types.Func]bool{}}
	for _, name := range []string{"TestClosed", "TestMutation", "TestUnclosedType"} {
		c.testRoots[pkg.Scope().Lookup(name).(*types.Func)] = true
	}
	c.collectLocalIntMatrixTestTables()
	if len(c.localIntMatrixInputRecords) != 1 || len(c.localIntMatrixTestRows) != 1 || len(c.localIntMatrixRowSinks) != 4 {
		t.Fatalf("records %d, rows %d, sinks %d; want 1, 1, 4",
			len(c.localIntMatrixInputRecords), len(c.localIntMatrixTestRows), len(c.localIntMatrixRowSinks))
	}
	closed := f.Decls[4].(*ast.FuncDecl)
	if closed.Name.Name != "TestClosed" {
		t.Fatal("unexpected authored test layout")
	}
	for typ := range c.localIntMatrixInputRecords {
		if typ.Obj().Pos() <= closed.Pos() || typ.Obj().Pos() >= closed.End() {
			t.Fatal("admitted wrapper outside the closed root")
		}
	}
	for call := range c.localIntMatrixRowSinks {
		if call.Pos() <= closed.Pos() || call.Pos() >= closed.End() {
			t.Fatal("unclosed root left a partial sink plan")
		}
	}
}
