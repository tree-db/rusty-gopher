package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestDirectPointerValueRecordSelection(t *testing.T) {
	const program = `package proof
type row struct { a, b int }
func (r row) value(x int) int { return r.a+x }
func (r *row) pointer(x int) int { return r.b+x }
func (r row) variadic(x ...int) int { return len(x) }
type embed struct { row }
type iface interface { value(int) int }
type genericRow[T any] struct { v T }
func (r genericRow[T]) read() T { return r.v }
type intAlias int
func (i intAlias) read() int { return int(i) }
func local(p *row) int { return p.value(1) }
func grouped(p *row) int { return (p.value)(1) }
func direct(p row) int { return p.value(1) }
func indirectPointer(p *row) int { return p.pointer(1) }
func implicitPointer(p row) int { return p.pointer(1) }
func promoted(p *embed) int { return p.value(1) }
func dynamic(p iface) int { return p.value(1) }
func methodExpr(p *row) int { return (*row).value(p,1) }
func variadic(p *row) int { return p.variadic(1) }
func inst(p *genericRow[int]) int { return p.read() }
func scalar(p *intAlias) int { return p.read() }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "control.go", program, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{}
	if _, err := cfg.Check("proof", fs, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"local": true, "grouped": true}
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv != nil {
			continue
		}
		t.Run(f.Name.Name, func(t *testing.T) {
			r := f.Body.List[0].(*ast.ReturnStmt)
			call := r.Results[0].(*ast.CallExpr)
			sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			got := directPointerValueRecordSelection(info.Selections[sel])
			if (got != nil) != want[f.Name.Name] {
				t.Fatalf("pointer value plan %v; want accepted=%v", got, want[f.Name.Name])
			}
			if got != nil && got.Obj().Name() != "row" {
				t.Fatalf("unexpected nominal receiver %v", got)
			}
		})
	}
}
