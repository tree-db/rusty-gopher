package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalSliceLenMapHint(t *testing.T) {
	const pre = "package p;var Global []string;type Slice []string;func number(s []string)int{return len(s)};func f(xs []string, n int, st string, arr [2]string, named Slice, obj struct{xs []string}){_="
	for _, tc := range []struct {
		expr string
		want bool
	}{
		{"make(map[string]int,len(xs))", true}, {"make(map[string]bool,len(xs))", false}, {"make(map[int]int,len(xs))", false},
		{"make(map[string]int,n)", false}, {"make(map[string]int,len(xs)+1)", false}, {"make(map[string]int,len(st))", false},
		{"make(map[string]int,len(arr))", false}, {"make(map[string]int,len(named))", false}, {"make(map[string]int,len(obj.xs))", false},
		{"make(map[string]int,len(Global))", false}, {"make(map[string]int,number(xs))", false}, {"make(map[string]int,len(xs[:]))", false},
	} {
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, "p.go", pre+tc.expr+"}", 0)
		if err != nil {
			t.Fatal(err)
		}
		inf := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
		cfg := types.Config{}
		if _, err = cfg.Check("x.test/p", fs, []*ast.File{f}, inf); err != nil {
			t.Fatal(err)
		}
		body := f.Decls[len(f.Decls)-1].(*ast.FuncDecl).Body
		mk := body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		mt := inf.TypeOf(mk).(*types.Map)
		ee := Emitter{p: &Package{Info: inf}}
		if got := ee.canReserveStringMap(mt, mk.Args[1]); got != tc.want {
			t.Errorf("%s: got %v, expected %v", tc.expr, got, tc.want)
		}
		for _, mode := range []Emitter{{p: ee.p, test: true}, {p: ee.p, genericName: "T"}} {
			if mode.canReserveStringMap(mt, mk.Args[1]) {
				t.Errorf("unexpected hint in excluded mode: %s", tc.expr)
			}
		}
	}
}
