package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestClosedExampleFixtureTypedShapes(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "fixture_test.go", `package fixture
import "unsafe"
var scalar = 2
var ordinal = uintptr(unsafe.Pointer(&scalar))
var nilOrdinal = uintptr(unsafe.Pointer(nil))
var data = []struct{x any; y int}{{1,2},{ordinal,3}}
var oversized = [4097]byte{}
var oversizedSlice = [][4097]byte{{}}
var keyed = []int{5: 1}
var effect = sideEffect()
var allocatingAddress = uintptr(unsafe.Pointer(new(int)))
func sideEffect() int { panic("must not execute during translation") }
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	typed, err := (&types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}).Check("example.invalid/fixture", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"scalar": true, "ordinal": true, "nilOrdinal": true, "data": true,
		"oversized": false, "oversizedSlice": false, "keyed": false, "effect": false, "allocatingAddress": false,
	}
	p := &Package{Type: typed, Info: info}
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
			v := g.Specs[0].(*ast.ValueSpec)
			name, budget := v.Names[0].Name, 512
			expect, ok := want[name]
			if !ok || deadExampleValue(p, v.Values[0], &budget) != expect {
				t.Errorf("%s: closed fixture shape wanted %v", name, expect)
			}
			delete(want, name)
		}
	}
	if len(want) != 0 {
		t.Fatal(want)
	}
}
