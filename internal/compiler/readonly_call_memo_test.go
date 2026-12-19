package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestReadOnlyCallMemoSeparatesIndirectSelection(t *testing.T) {
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "probe.go", `package probe
type mode int
func (m mode) code() int {
	switch m { case 1: return 2 }
	return 0
}
func observe(v mode, ptr *mode) {
	_, _ = v.code(), ptr.code()
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("probe", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Files: []*ast.File{file}, Info: info}
	var fn *types.Func
	var calls [2]*ast.CallExpr
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		f := info.Selections[call.Fun.(*ast.SelectorExpr)]
		obj := f.Obj().(*types.Func)
		if fn != nil && obj != fn {
			t.Fatal("the two selections must identify the same method")
		}
		fn = obj
		if f.Indirect() {
			calls[1] = call
		} else {
			calls[0] = call
		}
		return true
	})
	if calls[0] == nil || calls[1] == nil {
		t.Fatal("need both the direct selection and the implicit dereference")
	}
	for _, order := range [][2]int{{0, 1}, {1, 0}} {
		e := Emitter{p: p, c: &Compiler{pkgs: map[string]*Package{"probe": p}}}
		for pass := 0; pass < 2; pass++ {
			for _, i := range order {
				if got, want := e.readOnlyCallEffect(calls[i]) != unknownReadEffect, i == 0; got != want {
					t.Fatalf("order %v pass %d, selection %d: got %t, want %t", order, pass, i, got, want)
				}
			}
		}
		if len(e.c.readOnlyCallMemo) != 2 {
			t.Fatal("direct and indirect proofs must occupy separate memo slots")
		}
	}
}
