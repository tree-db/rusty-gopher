package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestScalarPointerHelperZeroLocalAdmission(t *testing.T) {
	const zero = "var local Element; return local"
	for _, tc := range []struct {
		name   string
		nilArm string
		rebind bool
		want   scalarPointerHelper
	}{
		{name: "fresh uninitialized local", nilArm: zero, want: scalarPointerZero},
		{name: "initialized local", nilArm: "var local Element = *new(Element); return local"},
		{name: "different binding with the same name and type", nilArm: zero, rebind: true},
		{name: "extra nil-branch statement", nilArm: "var local Element; _ = local; return local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			source := "package sample; func ReadOrZero[Element any](owner *Element) Element {" +
				"if owner == nil {" + tc.nilArm + "}; return *owner }"
			f, err := parser.ParseFile(fs, "pointer_zero.go", source, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: make(map[ast.Expr]types.TypeAndValue),
				Defs:  make(map[*ast.Ident]types.Object),
				Uses:  make(map[*ast.Ident]types.Object),
			}
			pkg, err := new(types.Config).Check("sample", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			fn := f.Decls[0].(*ast.FuncDecl)
			sig := info.Defs[fn.Name].Type().(*types.Signature)
			nilArm := fn.Body.List[0].(*ast.IfStmt).Body.List
			elem := sig.TypeParams().At(0)

			if tc.rebind {
				// Keep the valid checked syntax and exact type. Alter only the
				// return identifier's object identity to exercise the binding check.
				id := nilArm[1].(*ast.ReturnStmt).Results[0].(*ast.Ident)
				local := nilArm[0].(*ast.DeclStmt).Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Names[0]
				binding := info.Defs[local].(*types.Var)
				if info.Uses[id] != binding || binding.Type() != elem {
					t.Fatal("fixture does not return its exact typed local")
				}
				info.Uses[id] = types.NewVar(binding.Pos(), pkg, binding.Name(), binding.Type())
			}
			if got := pointerHelperZeroLocal(p, nilArm, elem); got != (tc.want == scalarPointerZero) {
				t.Errorf("zero-local matcher = %v; want %v", got, tc.want == scalarPointerZero)
			}
			if got := scalarPointerHelperDecl(p, fn, sig); got != tc.want {
				t.Errorf("pointer helper admission = %v; want %v", got, tc.want)
			}
		})
	}
}
