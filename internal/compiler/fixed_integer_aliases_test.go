package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestDirectFixedIntegerAliasBoundary(t *testing.T) {
	const src = `package values
type I8 = int8; type I16 = int16; type I32 = int32; type I64 = int64
type U8 = uint8; type U16 = uint16; type U32 = uint32; type U64 = uint64
type Defined int16
type OfDefined = Defined
type Chain = I16
type Ptr = *int16; type List = []int16; type ScalarFloat = float32
type Word = int; type Address = uintptr
type Gen[T any] = int16
func f() { type Local = int16 }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "alias.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
	cfg := types.Config{}
	pkg, err := cfg.Check("values", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	e := Emitter{c: &Compiler{pkgs: map[string]*Package{"values": {Type: pkg}}}}
	want := map[string]types.BasicKind{"I8": types.Int8, "I16": types.Int16, "I32": types.Int32, "I64": types.Int64,
		"U8": types.Uint8, "U16": types.Uint16, "U32": types.Uint32, "U64": types.Uint64}
	ast.Inspect(f, func(n ast.Node) bool {
		d, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		target := info.Defs[d.Name].Type()
		got := e.directFixedIntegerAlias(target)
		k, accept := want[d.Name.Name]
		if (got != nil) != accept || got != nil && got.Kind() != k {
			t.Errorf("%s: got %v; want fixed-width alias=%v (%v)", d.Name.Name, got, accept, k)
		}
		return true
	})
	ordinary := pkg.Scope().Lookup("I16").Type()
	if !types.Identical(ordinary, types.Typ[types.Int16]) || types.Identical(ordinary, pkg.Scope().Lookup("Defined").Type()) {
		t.Fatal("alias and nominal controls do not distinguish Go type identity")
	}
	e.c.pkgs["values"] = &Package{Type: types.NewPackage("values", "values")}
	if e.directFixedIntegerAlias(ordinary) != nil {
		t.Fatal("unselected package object with matching path was admitted")
	}
}
