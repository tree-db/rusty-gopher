package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrdinaryRetainedCallbackKeepsPreviousMapValue(t *testing.T) {
	const source = `package local
type entry struct {
	mask int
	stream bool
	run func(any, []any) any
}
type owner struct{ entries map[string]entry }
func install(key string, mask int, stream bool, apply func(any, []any) any) func(*owner) {
	return func(o *owner) {
		if prior, exists := o.entries[key]; exists {
			if prior.stream != stream {
				return
			}
			o.entries[key] = entry{mask | prior.mask, stream, func(x any, xs []any) any {
				if mask & (1 << len(xs)) != 0 {
					return apply(x, xs)
				}
				return prior.run(x, xs)
			}}
		} else {
			o.entries[key] = entry{mask, stream, apply}
		}
	}
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "callbacks.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("local", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info}
	fn := f.Decls[2].(*ast.FuncDecl)
	owner := pkg.Scope().Lookup("owner").Type().Underlying().(*types.Struct)
	entry := pkg.Scope().Lookup("entry").Type().Underlying().(*types.Struct)
	literal := fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.FuncLit)
	branch := literal.Body.List[0].(*ast.IfStmt)
	proof := planOrdinaryRetainedCallbackTable(p, fn, literal, branch, owner.Field(0), entry.Field(2))
	if proof == nil {
		t.Fatal("exact owned callback and prior immutable record should keep separate captures")
	}
	if proof.merge.previous != info.Defs[branch.Init.(*ast.AssignStmt).Lhs[0].(*ast.Ident)] ||
		proof.merge.newBinding != info.Defs[fn.Type.Params.List[3].Names[0]] || len(proof.merge.dispatch.captures) != 3 || len(proof.setup.captures) != 4 {
		t.Fatal("callback merge must retain the old map value and one distinct newly supplied handle")
	}
	// Vary typed metadata only. No fabricated rejected callback is emitted or run.
	sel := proof.merge.oldCall.Fun.(*ast.SelectorExpr)
	prior := sel.X.(*ast.Ident)
	original := info.Uses[prior]
	info.Uses[prior] = proof.merge.newBinding
	if planOrdinaryRetainedCallbackTable(p, fn, literal, branch, owner.Field(0), entry.Field(2)) != nil {
		t.Fatal("altered predecessor binding must not borrow the previous callback role")
	}
	info.Uses[prior] = original
	if planOrdinaryRetainedCallbackTable(p, fn, literal, branch, owner.Field(0), entry.Field(2)) == nil {
		t.Fatal("restored object identity should admit the original table branch")
	}
}
