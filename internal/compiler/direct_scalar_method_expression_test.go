package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func checkedMethodFixture(t *testing.T, source string) (*Package, *token.FileSet) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "main.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("selected", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{
		GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{f},
	}, fs
}

func TestDirectScalarMethodExpressionTypedSelection(t *testing.T) {
	const source = `package sample
type C interface { answer() int }
type A struct { x int }
type B struct {}
func (A) answer() int { return 5 }
func (B) answer() int { return 8 }
func use() (int, int) { return C.answer(A{1}), B.answer(B{}) }
`
	p, _ := checkedMethodFixture(t, source)
	var selected []string
	ast.Inspect(p.Files[0], func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		got := resolveDirectScalarMethodExpression(p, call)
		if got == nil {
			t.Fatal("ordinary unbound value call was not resolved")
		}
		sig := got.method.Type().(*types.Signature)
		if !types.Identical(sig.Recv().Type(), got.receiver) {
			t.Fatal("resolution selected a different value receiver")
		}
		selected = append(selected, got.receiver.Obj().Name())
		return true
	})
	if len(selected) != 2 || selected[0] != "A" || selected[1] != "B" {
		t.Fatalf("resolved receiver types = %v", selected)
	}
}
