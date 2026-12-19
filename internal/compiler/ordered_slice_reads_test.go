package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrderedSliceReachabilityKeepsDynamicCallsConservative(t *testing.T) {
	const source = `
package scope
type Valuer interface { Value() int }
type Scalar int
func (n Scalar) Value() int { return int(n) }
func ordinary() int { return 1 }
func plainMethod(x Scalar) int { return x.Value() }
func recursive(x int) int { if x > 0 { return hop(x-1) }; return 0 }
func hop(x int) int { return recursive(x) }
func callback(f func() int) int { return f() }
func dynamic(v Valuer) int { return v.Value() }
func indirect(f func() int) int { return callback(f) }
func closure(f func() int) int { return func() int { return indirect(f) }() }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "source.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{}
	pkg, err := cfg.Check("example.org/ordered-scope", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Files: []*ast.File{file}, Info: info}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectOrderedSliceCallees()
	for _, tt := range []struct {
		name  string
		maybe bool
	}{
		{"ordinary", false}, {"plainMethod", false}, {"recursive", false}, {"hop", false},
		{"callback", true}, {"dynamic", true}, {"indirect", true}, {"closure", true},
	} {
		f := pkg.Scope().Lookup(tt.name).(*types.Func)
		if got, checked := c.orderedSliceCallees[f]; !checked || got != tt.maybe {
			t.Errorf("%s: maybe %v, checked %v; want %v", tt.name, got, checked, tt.maybe)
		}
	}
	if (Emitter{c: c, p: p}).orderedSliceOrderOperands([]ast.Expr{nil}) {
		t.Fatal("absent sibling operand is not an invocation")
	}
}
